package debug

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/config"
)

func TestCaptureLoggerCreation(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DebugCapture{
		Enabled:   true,
		Directory: dir,
		MaxFiles:  10,
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()

	logger := NewCaptureLogger(storage, true)
	if logger == nil {
		t.Fatal("expected logger to be created")
	}
	defer func() { _ = logger.Close() }()

	if !logger.enabled {
		t.Error("expected logger to be enabled")
	}
}

func TestCaptureLoggerDisabled(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DebugCapture{
		Enabled:   true,
		Directory: dir,
		MaxFiles:  10,
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()

	logger := NewCaptureLogger(storage, false)
	if logger != nil {
		t.Error("expected nil logger when disabled")
		_ = logger.Close()
	}
}

func TestCaptureMethodsAsync(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DebugCapture{
		Enabled:   true,
		Directory: dir,
		MaxFiles:  10,
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()

	logger := NewCaptureLogger(storage, true)
	if logger == nil {
		t.Fatal("expected logger to be created")
	}
	defer func() { _ = logger.Close() }()

	// Test CaptureOriginal
	requestData := []byte(`{"model": "test-model", "messages": [{"role": "user", "content": "hello"}]}`)
	logger.CaptureOriginal("req-123", requestData)

	// Test CaptureNormalized
	logger.CaptureNormalized("req-123", "opencode-go", requestData)

	// Test CaptureUpstreamRequest
	logger.CaptureUpstreamRequest("req-123", "opencode-go", requestData)

	// Test CaptureUpstreamResponse
	responseData := []byte(`{"choices": [{"message": {"content": "hi"}}]}`)
	logger.CaptureUpstreamResponse("req-123", "opencode-go", responseData)

	// Give async operations time to complete
	time.Sleep(100 * time.Millisecond)

	// Close to ensure writes are complete
	_ = logger.Close()

	// Verify files were created
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read directory: %v", err)
	}

	if len(files) == 0 {
		t.Error("expected capture files to be created")
	}
}

func TestProviderTagging(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DebugCapture{
		Enabled:   true,
		Directory: dir,
		MaxFiles:  10,
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()

	logger := NewCaptureLogger(storage, true)
	if logger == nil {
		t.Fatal("expected logger to be created")
	}
	defer func() { _ = logger.Close() }()

	// Capture with different providers
	providers := []string{"opencode-go", "opencode-zen", "aws-bedrock"}
	for _, provider := range providers {
		data := []byte(`{"test": "data"}`)
		logger.CaptureNormalized("req-"+provider, provider, data)
	}

	// Give async operations time to complete
	time.Sleep(100 * time.Millisecond)
	_ = logger.Close()

	// Verify files were created
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read directory: %v", err)
	}

	if len(files) == 0 {
		t.Fatal("expected capture files to be created")
	}

	// Read the first file and verify provider field
	content, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	var entry CaptureEntry
	if err := json.Unmarshal(content, &entry); err != nil {
		t.Fatalf("failed to unmarshal entry: %v", err)
	}

	if entry.Provider == "" {
		t.Error("expected provider to be tagged")
	}
}

func TestCaptureWithNilLogger(t *testing.T) {
	var logger *CaptureLogger

	// These should not panic when logger is nil
	logger.CaptureOriginal("req-123", []byte(`{"test": "data"}`))
	logger.CaptureNormalized("req-123", "test-provider", []byte(`{"test": "data"}`))
	logger.CaptureUpstreamRequest("req-123", "test-provider", []byte(`{"test": "data"}`))
	logger.CaptureUpstreamResponse("req-123", "test-provider", []byte(`{"test": "data"}`))

	// Close should not panic when logger is nil
	err := logger.Close()
	if err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestCloseFlushesPending(t *testing.T) {
	dir := t.TempDir()
	cfg := config.DebugCapture{
		Enabled:   true,
		Directory: dir,
		MaxFiles:  10,
	}

	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()

	logger := NewCaptureLogger(storage, true)
	if logger == nil {
		t.Fatal("expected logger to be created")
	}

	// Capture multiple entries
	for i := 0; i < 5; i++ {
		data := []byte(`{"test": "data"}`)
		logger.CaptureNormalized("req-"+string(rune('0'+i)), "test-provider", data)
	}

	// Close should flush pending entries
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Verify files were created
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read directory: %v", err)
	}

	if len(files) == 0 {
		t.Error("expected capture files to be created after close")
	}

	// Verify entries are valid JSONL
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil {
			t.Fatalf("failed to read file: %v", err)
		}

		var entry CaptureEntry
		if err := json.Unmarshal(content, &entry); err != nil {
			t.Errorf("expected valid JSONL entry in %s: %v", file.Name(), err)
		}
	}
}

func TestRedactIfNeeded(t *testing.T) {
	tests := []struct {
		name          string
		data          []byte
		redactEnabled bool
		wantRedacted  bool
	}{
		{
			name:          "redaction disabled returns original",
			data:          []byte(`{"api_key": "secret123"}`),
			redactEnabled: false,
			wantRedacted:  false,
		},
		{
			name:          "redaction enabled redacts api_key",
			data:          []byte(`{"api_key": "secret123"}`),
			redactEnabled: true,
			wantRedacted:  true,
		},
		{
			name:          "redaction enabled redacts authorization",
			data:          []byte(`{"authorization": "Bearer token123"}`),
			redactEnabled: true,
			wantRedacted:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := redactIfNeeded(tt.data, tt.redactEnabled)

			if tt.wantRedacted {
				if string(result) == string(tt.data) {
					t.Error("expected data to be redacted but it was unchanged")
				}
				if string(result) == string(tt.data) {
					t.Logf("result: %s", string(result))
				}
			} else {
				if string(result) != string(tt.data) {
					t.Errorf("expected data to be unchanged, got %s", string(result))
				}
			}
		})
	}
}

// Redaction is the worker's job, not the request goroutine's: encoding a large
// body into a generic JSON tree measured ~16-25ms per captured phase on the
// production host. The queued entry therefore still carries the raw bytes,
// and the file written by the worker carries the redacted ones.
func TestCaptureDefersRedactionToTheWorker(t *testing.T) {
	const secret = "sk-live-should-not-be-written-0123456789"
	data := []byte(`{"api_key":"` + secret + `","model":"m"}`)

	// Queue without a worker: what capture() hands over is what the request
	// goroutine pays for.
	storage := &Storage{config: config.DebugCapture{Enabled: true, RedactAPIKeys: true}}
	probe := &CaptureLogger{storage: storage, enabled: true, entryChan: make(chan CaptureEntry, 1)}
	probe.CaptureOriginal("req-raw", data)
	queued := <-probe.entryChan
	// The queued entry holds the raw bytes in raw; Data is filled on the
	// worker. capture() must not have converted (or redacted) on the request
	// goroutine: queued.Data stays empty there.
	if queued.Data != "" || !strings.Contains(string(queued.raw), secret) {
		t.Fatalf("capture() converted or redacted before queueing; the request goroutine paid for it: Data=%q raw=%q", queued.Data, queued.raw)
	}

	// End to end: the worker writes the redacted form.
	dir := t.TempDir()
	cfg := config.DebugCapture{Enabled: true, Directory: dir, MaxFiles: 10, RedactAPIKeys: true}
	realStorage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = realStorage.Close() }()
	logger := NewCaptureLogger(realStorage, true)
	logger.CaptureOriginal("req-redacted", data)
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) == 0 {
		t.Fatalf("no capture file written: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), secret) {
		t.Fatalf("capture file kept the API key: %s", content)
	}
	if !strings.Contains(string(content), "[REDACTED]") {
		t.Fatalf("capture file lacks the redaction placeholder: %s", content)
	}
}

// The normalized phase's body is built on the worker, not the request
// goroutine, and the built bytes are what reaches the file.
func TestCaptureNormalizedDeferredBuildsOnWorker(t *testing.T) {
	// Called without a worker: the build function must not have run yet.
	probe := &CaptureLogger{storage: &Storage{config: config.DebugCapture{Enabled: true}}, enabled: true, entryChan: make(chan CaptureEntry, 1)}
	built := false
	probe.CaptureNormalizedDeferred("req-pending", "workbuddy", func() ([]byte, error) {
		built = true
		return []byte(`{"model":"m"}`), nil
	})
	if built {
		t.Fatal("build ran on the caller's goroutine; the request path paid for normalization")
	}
	queued := <-probe.entryChan
	if queued.deferred == nil {
		t.Fatal("deferred entry lost its build function")
	}

	dir := t.TempDir()
	cfg := config.DebugCapture{Enabled: true, Directory: dir, MaxFiles: 10}
	storage, err := NewStorage(cfg)
	if err != nil {
		t.Fatalf("NewStorage() error = %v", err)
	}
	defer func() { _ = storage.Close() }()
	logger := NewCaptureLogger(storage, true)
	logger.CaptureNormalizedDeferred("req-built", "workbuddy", func() ([]byte, error) {
		return []byte(`{"model":"built-on-worker"}`), nil
	})
	logger.CaptureNormalizedDeferred("req-broken", "workbuddy", func() ([]byte, error) {
		return nil, os.ErrInvalid
	})
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) == 0 {
		t.Fatalf("no capture file written: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "built-on-worker") {
		t.Fatalf("deferred body not written: %s", content)
	}
	if strings.Contains(string(content), "req-broken") {
		t.Fatalf("a failed build wrote an entry: %s", content)
	}
}
