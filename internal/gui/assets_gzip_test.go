package gui

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The dashboard's app.js is ~533 KB of text; served raw, a fresh page load
// pulls that over the wire every time the browser cache is cold. The asset
// handlers must honour Accept-Encoding: gzip, advertise Vary, and decode back
// to the exact original bytes.
func TestDashboardAssetsServeGzipWhenAccepted(t *testing.T) {
	h, err := buildHashedAssets()
	if err != nil {
		t.Fatal(err)
	}
	var appName string
	for name := range h.files {
		if strings.HasPrefix(name, "app.") && strings.HasSuffix(name, ".js") && isHashedName(name) {
			appName = name
		}
	}
	if appName == "" {
		t.Fatal("no hashed app asset found")
	}

	// With gzip accepted: encoded, smaller, decodes to the original.
	req := httptest.NewRequest(http.MethodGet, "/"+appName, nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	rr := httptest.NewRecorder()
	h.serveHashed(appName, h.files[appName])(rr, req)
	if got := rr.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if !strings.Contains(rr.Header().Get("Vary"), "Accept-Encoding") {
		t.Fatalf("Vary = %q, want Accept-Encoding", rr.Header().Get("Vary"))
	}
	if rr.Body.Len() >= len(h.files[appName]) {
		t.Fatalf("gzip body %d bytes not smaller than raw %d", rr.Body.Len(), len(h.files[appName]))
	}
	zr, err := gzip.NewReader(rr.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	decoded, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip: %v", err)
	}
	if string(decoded) != string(h.files[appName]) {
		t.Fatal("gzip body does not decode to the original asset")
	}

	// Without Accept-Encoding: raw bytes, no Content-Encoding header.
	req2 := httptest.NewRequest(http.MethodGet, "/"+appName, nil)
	rr2 := httptest.NewRecorder()
	h.serveHashed(appName, h.files[appName])(rr2, req2)
	if got := rr2.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("Content-Encoding = %q without Accept-Encoding", got)
	}
	if rr2.Body.Len() != len(h.files[appName]) {
		t.Fatalf("raw body = %d bytes, want %d", rr2.Body.Len(), len(h.files[appName]))
	}

	// index.html is gzipped too.
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.Header.Set("Accept-Encoding", "gzip")
	rr3 := httptest.NewRecorder()
	h.serveIndex(rr3, req3)
	if got := rr3.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("index Content-Encoding = %q, want gzip", got)
	}
	if rr3.Body.Len() >= len(h.index) {
		t.Fatalf("index gzip %d not smaller than raw %d", rr3.Body.Len(), len(h.index))
	}
}
