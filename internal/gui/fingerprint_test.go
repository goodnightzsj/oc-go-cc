package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFingerprintStatusWithoutBank(t *testing.T) {
	s := &Server{}
	s.fingerprint().setDir(t.TempDir())
	rr := httptest.NewRecorder()
	s.handleFingerprintStatus(rr, httptest.NewRequest(http.MethodGet, "/api/fingerprint/status", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["installed"] != false {
		t.Fatalf("installed = %v, want false", body["installed"])
	}
}

func TestFingerprintDetectRejectsBadInput(t *testing.T) {
	s := &Server{}
	s.fingerprint().setDir(t.TempDir())
	rr := httptest.NewRecorder()
	s.handleFingerprintDetect(rr, httptest.NewRequest(http.MethodPost, "/api/fingerprint/detect", strings.NewReader(`{}`)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("empty model: status = %d, want 400", rr.Code)
	}
	rr = httptest.NewRecorder()
	s.handleFingerprintDetect(rr, httptest.NewRequest(http.MethodGet, "/api/fingerprint/detect", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET: status = %d, want 405", rr.Code)
	}
}

func TestFingerprintResultUnknownModel(t *testing.T) {
	s := &Server{}
	s.fingerprint().setDir(t.TempDir())
	rr := httptest.NewRecorder()
	s.handleFingerprintResult(rr, httptest.NewRequest(http.MethodGet, "/api/fingerprint/result?model=nope", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
}

func TestFingerprintRefreshRejectsCrossOrigin(t *testing.T) {
	s := &Server{}
	s.fingerprint().setDir(t.TempDir())
	req := httptest.NewRequest(http.MethodPost, "/api/fingerprint/refresh", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rr := httptest.NewRecorder()
	s.handleFingerprintRefresh(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("cross-origin refresh: status = %d, want 403", rr.Code)
	}
}

func TestFingerprintDetectRequiresBank(t *testing.T) {
	s := &Server{}
	s.fingerprint().setDir(t.TempDir())
	req := httptest.NewRequest(http.MethodPost, "/api/fingerprint/detect", strings.NewReader(`{"model":"x","rounds":1}`))
	rr := httptest.NewRecorder()
	s.handleFingerprintDetect(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing bank: status = %d, want 503 (%s)", rr.Code, rr.Body.String())
	}
}
