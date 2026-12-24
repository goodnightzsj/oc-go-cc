package gui

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/storage"
)

func TestHandleHistoryExportWithoutStorageIsUnavailable(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestHandleHistoryExportRejectsNonGet(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{}).handleHistoryExport(rec, httptest.NewRequest(http.MethodPost, "/api/history/export", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestHandleHistoryExportRejectsBadFilterBeforeWriting(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export?success=maybe", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if strings.Contains(rec.Body.String(), "id,start_time") {
		t.Error("a rejected request must not emit a CSV header")
	}
}

func TestHandleHistoryExportStreamsFilteredCSV(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := time.Now().UTC()
	firstByte, firstEvent, firstContent, end := 250*time.Millisecond, int64(0), int64(400), int64(1400)
	for _, rec := range []history.RequestRecord{
		// A value Excel would run as a formula, plus a comma and a newline that
		// encoding/csv has to quote.
		{ID: "evil", Model: "=HYPERLINK(\"x,y\")", Provider: "opencode-go", StartTime: now, Duration: 2 * time.Second,
			FirstByte: firstByte, FirstEventMs: &firstEvent, FirstContentMs: &firstContent, MessageEndMs: &end,
			InputTokens: 10, OutputTokens: 20, CacheReadTokens: 3, CacheCreationTokens: 1, CostUSD: 0.5, CostKnown: true,
			CostSource: storage.CostSourceEstimated, DetailsKnown: true, OutcomeKnown: true, Streaming: true, Success: true, Attempt: 1,
			CandidatePosition: 2, ErrorMsg: "line1\nline2", ReasoningEffort: "high", RequestedModel: "asked", ResponseModel: "served"},
		// Observed outcome without usage: the outcome columns are real, the
		// usage columns and the cost stay honest about what was not measured.
		{ID: "truncated", Model: "m", Provider: "opencode-go", StartTime: now, Duration: 3 * time.Second,
			Streaming: true, Attempt: 1, ErrorMsg: "unexpected EOF", UsageUnobserved: true},
		{ID: "other-platform", Model: "m", Provider: "workbuddy", StartTime: now, Duration: time.Second},
	} {
		if err := storage.NewRequests(db).Insert(rec); err != nil {
			t.Fatal(err)
		}
	}
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export?provider=opencode-go&sort=start_time&order=asc", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="routatic-proxy-history-`) || !strings.HasSuffix(got, `.csv"`) {
		t.Errorf("Content-Disposition = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	// The declared length must be the exact body length: a browser treats a
	// short body under a declared length as an error, and a long one as a
	// framing failure.
	if got, want := rec.Header().Get("Content-Length"), strconv.Itoa(len(rec.Body.Bytes())); got != want {
		t.Errorf("Content-Length = %q, body is %s bytes", got, want)
	}
	body := rec.Body.Bytes()
	if !strings.HasPrefix(string(body), "\xef\xbb\xbf") {
		t.Fatal("CSV must start with a UTF-8 BOM for Excel")
	}
	rows, err := csv.NewReader(strings.NewReader(string(body[3:]))).ReadAll()
	if err != nil {
		t.Fatalf("export is not valid CSV: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want header + 2 filtered records", len(rows))
	}
	header := map[string]int{}
	for i, name := range rows[0] {
		header[name] = i
	}
	wantHeader := []string{
		"id", "start_time", "model", "provider", "scenario",
		"input_tokens", "prompt_tokens", "cache_read_tokens", "cache_creation_tokens", "output_tokens",
		"cost_usd", "cost_source", "details_known", "reasoning_effort", "key_hint",
		"first_byte_ms", "duration_ms", "streaming", "attempt", "success", "error_msg",
		"first_event_ms", "first_content_ms", "message_end_ms",
		"content_tokens_per_second", "event_tokens_per_second",
		"generation_first_output_ms", "generation_duration_ms", "generation_output_tokens",
		"generation_tokens_per_second", "outcome_known",
		"requested_model", "response_model", "upstream_model", "upstream_channel", "candidate_position",
	}
	if strings.Join(rows[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("header = %v\nwant   %v", rows[0], wantHeader)
	}
	cell := func(row []string, col string) string { return row[header[col]] }
	for _, row := range rows[1:] {
		if cell(row, "id") == "other-platform" {
			t.Fatal("provider filter was not applied to the export")
		}
	}
	evil := rows[1]
	if cell(evil, "id") != "evil" {
		t.Fatalf("first data row = %v", evil)
	}
	if got := cell(evil, "model"); got != `'=HYPERLINK("x,y")` {
		t.Errorf("formula injection guard: model cell = %q", got)
	}
	for col, want := range map[string]string{
		"provider": "opencode-go", "scenario": "override", "input_tokens": "10", "output_tokens": "20",
		"cost_usd": "0.5", "cost_source": "estimated", "details_known": "true", "reasoning_effort": "high",
		"first_byte_ms": "250", "duration_ms": "2000", "streaming": "true", "attempt": "1", "success": "true",
		"error_msg": "line1\nline2", "first_event_ms": "0", "first_content_ms": "400", "message_end_ms": "1400",
		"outcome_known": "true", "requested_model": "asked", "response_model": "served", "candidate_position": "2",
	} {
		if got := cell(evil, col); got != want {
			t.Errorf("%s = %q, want %q", col, got, want)
		}
	}
	truncated := rows[2]
	if cell(truncated, "id") != "truncated" {
		t.Fatalf("second data row = %v", truncated)
	}
	for col, want := range map[string]string{
		"duration_ms": "3000", "streaming": "true", "attempt": "1", "success": "false", "outcome_known": "true",
		"error_msg": "unexpected EOF", "details_known": "false", "cost_usd": "", "first_byte_ms": "",
	} {
		if got := cell(truncated, col); got != want {
			t.Errorf("truncated %s = %q, want %q", col, got, want)
		}
	}
}

// Unknown rows (imported history with NULL outcome) must not fabricate outcome
// fields: the export leaves them blank, matching the JSON the dashboard shows.
func TestHandleHistoryExportLeavesUnknownOutcomeBlank(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, success, streaming,
		input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, details_known)
		VALUES ('legacy', 'workbuddy', 'm', ?, 5000, 1, 0, 0, 0, 0, 0, 0)`, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows = %v, err = %v", rows, err)
	}
	header := map[string]int{}
	for i, name := range rows[0] {
		header[name] = i
	}
	for _, col := range []string{"duration_ms", "streaming", "attempt", "success"} {
		if got := rows[1][header[col]]; got != "" {
			t.Errorf("unknown outcome leaked %s = %q", col, got)
		}
	}
	if got := rows[1][header["outcome_known"]]; got != "false" {
		t.Errorf("outcome_known = %q, want false", got)
	}
}

func TestHandleHistoryExportPagesPastTheFirstThousand(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo := storage.NewRequests(db)
	now := time.Now().UTC()
	for i := 0; i < 1001; i++ {
		if err := repo.Insert(history.RequestRecord{ID: fmt.Sprintf("row-%05d", i), Model: "m", Provider: "p", StartTime: now, Success: true}); err != nil {
			t.Fatal(err)
		}
	}
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export?provider=p&sort=id&order=asc", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1002 {
		t.Fatalf("rows = %d, want header + 1001 (the export must keep paging past the first page)", len(rows))
	}
}

// A storage failure before any row arrives must be a plain 500, not a CSV
// with an error message in it. Dropping the requests table makes the export
// query fail at prepare/step time, before the first record is decoded.
func TestHandleHistoryExportStorageFailureIs500NotCSV(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.DB().Exec(`DROP TABLE requests`); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body %q)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Header().Get("Content-Type"), "text/csv") {
		t.Error("a failed export must not be labelled as a CSV")
	}
}

// An empty filtered result is a CSV with only its header row, not an error.
func TestHandleHistoryExportEmptyResultIsHeaderOnlyCSV(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "export.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rec := httptest.NewRecorder()
	(&Server{storage: db}).handleHistoryExport(rec, httptest.NewRequest(http.MethodGet, "/api/history/export?provider=nobody", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\xef\xbb\xbf"))).ReadAll()
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %v, err = %v; want only the header", rows, err)
	}
}
