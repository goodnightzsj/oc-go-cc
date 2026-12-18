package fingerprint

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestParseNumbersTakesLongestValidRun(t *testing.T) {
	// Out-of-range numbers are skipped, not treated as separators (upstream
	// behaviour: only a letter ends a run).
	text := "hello 42 99 then the list: 1, 2, 3, 355, 0, 400, 7 8\nAnd more words"
	got := ParseNumbers(text)
	want := []int{1, 2, 3, 355, 7, 8}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestParseNumbersLetterSeparatesRuns(t *testing.T) {
	// "12a34" is two runs; the longer one wins (34 alone is length 1 vs 1).
	got := ParseNumbers("12a34 56 78")
	if len(got) != 3 || got[0] != 34 || got[1] != 56 || got[2] != 78 {
		t.Fatalf("got %v", got)
	}
}

func TestChallengeGeneration(t *testing.T) {
	challenges := GenerateChallenges(3)
	if len(challenges) != 3 {
		t.Fatalf("len = %d", len(challenges))
	}
	seen := map[int]bool{}
	for _, c := range challenges {
		if c.ExpectedCount < 292 || c.ExpectedCount > 332 {
			t.Errorf("expected count %d out of 292..332", c.ExpectedCount)
		}
		if seen[c.ExpectedCount] {
			t.Errorf("duplicate expected count %d", c.ExpectedCount)
		}
		seen[c.ExpectedCount] = true
		if c.Prompt == "" || c.ID == "" {
			t.Errorf("empty prompt or id: %+v", c)
		}
	}
	if GenerateChallenges(41)[40].ExpectedCount == 0 {
		t.Error("short generation for 41 challenges")
	}
}

func TestHellingerFeatureProperties(t *testing.T) {
	counts := countNumbers([]int{1, 1, 1, 355})
	f := hellingerFeature(counts)
	if len(f) != 355 {
		t.Fatalf("len = %d", len(f))
	}
	sum := 0.0
	for _, v := range f {
		if v <= 0 {
			t.Fatalf("non-positive feature %v", v)
		}
		sum += v * v
	}
	if sum < 0.99 || sum > 1.01 {
		t.Fatalf("squares sum = %v, want ~1", sum)
	}
}

func TestOrderedBlockFeatureDimension(t *testing.T) {
	nums := make([]int, 300)
	for i := range nums {
		nums[i] = (i*37)%355 + 1
	}
	f := orderedBlockFeature(nums)
	if len(f) != 4*16+10 {
		t.Fatalf("len = %d want 74", len(f))
	}
}

func TestAnalyzeUnscorableWithTooFewSamples(t *testing.T) {
	bank := &Bank{BuiltAt: "b", Models: []BankModel{
		{ID: "a", DisplayName: "A", ResponseCount: 1},
		{ID: "b", DisplayName: "B", ResponseCount: 1},
	}}
	det := &Detector{Schema: "shared-detector-v2", BankBuiltAt: "b", ModelIDs: []string{"a", "b"}, ResponseCounts: []int{1, 1}}
	outs := []Output{{Text: "", ExpectedCount: 300}, {Text: "", ExpectedCount: 300}}
	a, err := Analyze(outs, bank, det)
	if err != nil {
		t.Fatal(err)
	}
	if a.Decision != "unscorable" {
		t.Fatalf("decision = %q, want unscorable", a.Decision)
	}
	if len(a.Results) != 0 {
		t.Fatalf("results = %v, want empty", a.Results)
	}
}

func TestSupportsDetectorRejectsMismatch(t *testing.T) {
	bank := &Bank{BuiltAt: "b", Models: []BankModel{{ID: "a", ResponseCount: 1}}}
	det := &Detector{Schema: "shared-detector-v2", BankBuiltAt: "different", ModelIDs: []string{"a"}, ResponseCounts: []int{1}}
	if SupportsDetector(bank, det) {
		t.Fatal("mismatched bank/detector accepted")
	}
	det.BankBuiltAt = "b"
	if !SupportsDetector(bank, det) {
		t.Fatal("matching bank/detector rejected")
	}
}

func TestCalibrateSoftmaxSumsToOne(t *testing.T) {
	det := &Detector{
		Schema: "shared-detector-v2", ModelIDs: []string{"a", "b", "c"}, Rerank: [][]int{{1}},
		Calibration: DetectorCalibration{Schema: "shared-confidence-v2", Method: "ranking-temperature", RerankTau: 4},
	}
	p := Calibrate([]float64{3, 1, 0}, det)
	if p == nil {
		t.Fatal("calibration unavailable")
	}
	sum := 0.0
	for _, v := range p {
		sum += v
	}
	if sum < 0.9999 || sum > 1.0001 {
		t.Fatalf("sum = %v", sum)
	}
	if p[0] <= p[1] || p[1] <= p[2] {
		t.Fatalf("order not preserved: %v", p)
	}
}

func TestCalibrateRejectsBadTau(t *testing.T) {
	det := &Detector{
		Schema: "shared-detector-v2", ModelIDs: []string{"a", "b"},
		Calibration: DetectorCalibration{Schema: "shared-confidence-v2", Method: "ranking-temperature", Tau: 0},
	}
	if Calibrate([]float64{1, 2}, det) != nil {
		t.Fatal("tau 0 accepted")
	}
}

func TestWriteFileAtomicAndLoadMeta(t *testing.T) {
	dir := t.TempDir()
	meta := Meta{Version: "1.2.3", Models: 83, BuiltAt: "b"}
	raw, _ := json.Marshal(meta)
	if err := writeFileAtomic(filepath.Join(dir, metaFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != "1.2.3" || got.Models != 83 {
		t.Fatalf("meta = %+v", got)
	}
}

// TestDownloadBankWithFakeRegistry exercises the tarball path end to end
// without the network: a fake registry serves a tarball whose bank/detector
// pair is tiny but structurally valid.
func TestDownloadBankWithFakeRegistry(t *testing.T) {
	bank := map[string]any{
		"schema": "robust-number-fingerprint-bank", "built_at": "2026-01-01T00:00:00Z",
		"reference_sha256": "x",
		"models":           []map[string]any{{"id": "m1", "display_name": "M1", "response_count": 36}},
	}
	bankRaw, _ := json.Marshal(bank)
	det := map[string]any{
		"schema": "shared-detector-v2", "bank_built_at": "2026-01-01T00:00:00Z",
		"model_ids": []string{"m1"}, "response_counts": []int{36},
		"base_sha256": "b",
	}
	detRaw := encodeTestDetector(t, det)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string][]byte{
		"package/data/unified_bank.json":   bankRaw,
		"package/data/shared_detector.bin": detRaw,
		"package/data/tokenizer_bank.json": []byte("{}"),
	} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	tarball := buf.Bytes()

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/lmfpd/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version": "9.9.9",
				"dist":    map[string]string{"tarball": srv.URL + "/lmfpd-9.9.9.tgz"},
			})
		case "/lmfpd-9.9.9.tgz":
			_, _ = w.Write(tarball)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	meta, err := DownloadBank(context.Background(), srv.Client(), dir, srv.URL+"/lmfpd/latest")
	if err != nil {
		t.Fatal(err)
	}
	if meta.Version != "9.9.9" || meta.Models != 1 || meta.BuiltAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("meta = %+v", meta)
	}
	if !HasBank(dir) {
		t.Fatal("bank files not written")
	}
	b, err := LoadBank(dir)
	if err != nil || len(b.Models) != 1 {
		t.Fatalf("load bank: %v %+v", err, b)
	}
}

func TestDownloadBankRejectsMismatchedPair(t *testing.T) {
	// The fake tarball carries a bank whose built_at differs from the
	// detector: DownloadBank must refuse and leave the directory empty.
	bank := map[string]any{"schema": "x", "built_at": "A", "models": []map[string]any{{"id": "m1", "response_count": 1}}}
	bankRaw, _ := json.Marshal(bank)
	det := map[string]any{"schema": "shared-detector-v2", "bank_built_at": "B", "model_ids": []string{"m1"}, "response_counts": []int{1}}
	detRaw := encodeTestDetector(t, det)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string][]byte{"package/data/unified_bank.json": bankRaw, "package/data/shared_detector.bin": detRaw} {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))})
		_, _ = tw.Write(body)
	}
	_ = tw.Close()
	_ = gz.Close()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/lmfpd/latest" {
			_ = json.NewEncoder(w).Encode(map[string]any{"version": "1", "dist": map[string]string{"tarball": srv.URL + "/t.tgz"}})
			return
		}
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	dir := t.TempDir()
	if _, err := DownloadBank(context.Background(), srv.Client(), dir, srv.URL+"/lmfpd/latest"); err == nil {
		t.Fatal("mismatched pair accepted")
	}
	if HasBank(dir) {
		t.Fatal("files written despite mismatch")
	}
}

func TestDecodeDetectorRoundTrip(t *testing.T) {
	det := map[string]any{
		"schema": "shared-detector-v2", "bank_built_at": "b",
		"model_ids": []string{"a", "b"}, "response_counts": []int{2, 3},
		"calibration": map[string]any{"schema": "shared-confidence-v2", "method": "ranking-temperature", "tau": 2.5},
		"ranker": map[string]any{
			"blend":    map[string]any{"frequency": 0.5, "positional": 0.5},
			"lda_bias": []float64{1.5, -2.25},
		},
	}
	raw := encodeTestDetector(t, det)
	got, err := DecodeDetector(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ModelIDs) != 2 || got.ModelIDs[1] != "b" {
		t.Fatalf("model ids = %v", got.ModelIDs)
	}
	if got.Calibration.Tau != 2.5 {
		t.Fatalf("tau = %v", got.Calibration.Tau)
	}
	if got.Ranker.LDABias[0] != 1.5 || got.Ranker.LDABias[1] != -2.25 {
		t.Fatalf("bias = %v", got.Ranker.LDABias)
	}
}

// encodeTestDetector builds a shared_detector.bin from a JSON-able value that
// uses only plain numbers (no $f32 indirection): header length + JSON, padded
// to a 4-byte boundary.
func encodeTestDetector(t *testing.T, v any) []byte {
	t.Helper()
	header, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, 4+len(header))
	out[0] = byte(len(header))
	out[1] = byte(len(header) >> 8)
	out[2] = byte(len(header) >> 16)
	out[3] = byte(len(header) >> 24)
	copy(out[4:], header)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	return out
}

// TestSamplerAgainstFakeProxy runs the sampler against a fake Messages
// endpoint that streams numbers and checks the truncation/accept rule.
func TestSamplerAgainstFakeProxy(t *testing.T) {
	nums := make([]int, 40)
	for i := range nums {
		nums[i] = (i*13)%355 + 1
	}
	ch := Challenge{ID: "c", ExpectedCount: 30, Prompt: "go"}
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path = %q, want /v1/messages", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		start, _ := json.Marshal(map[string]any{"type": "message_start", "message": map[string]any{"id": "resp1", "model": "m"}})
		_, _ = w.Write([]byte("event: message_start\ndata: " + string(start) + "\n\n"))
		for i := 0; i < len(nums); i += 5 {
			end := i + 5
			if end > len(nums) {
				end = len(nums)
			}
			text := joinInts(nums[i:end]) + ", "
			payload, _ := json.Marshal(map[string]any{
				"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": text},
			})
			_, _ = w.Write([]byte("event: content_block_delta\ndata: " + string(payload) + "\n\n"))
			if fl != nil {
				fl.Flush()
			}
		}
		_, _ = w.Write([]byte("event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"))
	}))
	defer srv.Close()
	s := &Sampler{Endpoint: srv.URL + "/v1", Model: "m", APIKey: "k"}
	res := s.Sample(context.Background(), ch)
	if res.State != "truncated" {
		t.Fatalf("state = %q (%s), want truncated", res.State, res.Error)
	}
	if res.Count != 30 {
		t.Fatalf("count = %d, want 30", res.Count)
	}
	if gotBody["model"] != "m" {
		t.Fatalf("model in body = %v", gotBody["model"])
	}
	if gotBody["max_tokens"] == nil {
		t.Fatal("Messages request needs max_tokens")
	}
}

func TestSamplerRejectsTooFewNumbers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		payload, _ := json.Marshal(map[string]any{
			"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": "1 2 3"},
		})
		_, _ = w.Write([]byte("data: " + string(payload) + "\n\n"))
	}))
	defer srv.Close()
	s := &Sampler{Endpoint: srv.URL + "/v1", Model: "m"}
	res := s.Sample(context.Background(), Challenge{ExpectedCount: 300, Prompt: "go"})
	if res.State != "error" {
		t.Fatalf("state = %q, want error (%s)", res.State, res.Error)
	}
}

// Sanity: a shuffled sequence of 292..332 distinct numbers beats a periodic
// one in the reply-shape guard (the guard exists to reject programmatic
// output such as loops or sorted runs).
func TestSequenceShapeRejectsSortedOutput(t *testing.T) {
	sorted := make([]int, 300)
	for i := range sorted {
		sorted[i] = i + 1
	}
	shape := sequenceShape([][]int{sorted}, true)
	if shape.ModelLike {
		t.Fatalf("sorted output accepted: %+v", shape)
	}
	// A real model reply (first answer of a recorded deepseek run) passes the
	// guard: strong negative lag-1 autocorrelation from natural alternation.
	raw, err := os.ReadFile("testdata/real_answer.json")
	if err != nil {
		t.Fatal(err)
	}
	var real []int
	if err := json.Unmarshal(raw, &real); err != nil {
		t.Fatal(err)
	}
	if s := sequenceShape([][]int{real}, true); !s.ModelLike {
		t.Fatalf("real model answer rejected: %+v", s)
	}
}

func TestMain(m *testing.M) { os.Exit(m.Run()) }
