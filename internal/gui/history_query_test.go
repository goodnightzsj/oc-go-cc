package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Without SQLite there is no queryable history: the handler must say so rather
// than silently returning an empty page that looks like "no requests yet".
func TestHandleHistoryWithoutStorageIsUnavailable(t *testing.T) {
	s := &Server{}
	rec := httptest.NewRecorder()
	s.handleHistory(rec, httptest.NewRequest(http.MethodGet, "/api/history", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(rec.Body.String(), "history storage is unavailable") {
		t.Errorf("body = %q, want an explanation of why history is missing", rec.Body.String())
	}
}

func TestHistoryRequestQueryParsesServerSideFilters(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/history?search=quota&model=m&provider=p&scenario=s&cost_source=provider&start=2026-08-01&end=2026-08-08&success=false&streaming=true&sort=duration_ms&order=asc", nil)
	q, err := historyRequestQuery(req, 2, 25)
	if err != nil {
		t.Fatalf("historyRequestQuery: %v", err)
	}
	if q.Page != 2 || q.PageSize != 25 || q.Search != "quota" || q.Model != "m" || q.Provider != "p" || q.Scenario != "s" || q.CostSource != "provider" {
		t.Fatalf("query fields = %+v", q)
	}
	if q.Success == nil || *q.Success || q.Streaming == nil || !*q.Streaming {
		t.Fatalf("boolean filters = success %v, streaming %v", q.Success, q.Streaming)
	}
	if q.Start == nil || q.End == nil || q.End.Sub(*q.Start) != 8*24*time.Hour {
		t.Fatalf("date range = %v .. %v, want inclusive Aug 1-8", q.Start, q.End)
	}
	if q.SortBy != "duration_ms" || q.SortOrder != "asc" {
		t.Fatalf("sort = %q %q", q.SortBy, q.SortOrder)
	}
}

func TestHistoryRequestQueryRejectsInvalidBoolean(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/history?success=maybe", nil)
	if _, err := historyRequestQuery(req, 1, 50); err == nil {
		t.Fatal("historyRequestQuery accepted invalid success filter")
	}
}

func TestHistoryRequestQueryRejectsInvalidCostSource(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/history?cost_source=guessed", nil)
	if _, err := historyRequestQuery(req, 1, 50); err == nil {
		t.Fatal("historyRequestQuery accepted invalid cost source")
	}
}

func TestHistoryRequestQueryAcceptsMinTokensOnlyAsANonNegativeInteger(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/history?min_tokens=131072", nil)
	q, err := historyRequestQuery(req, 1, 50)
	if err != nil || q.MinTokens != 131072 {
		t.Fatalf("min_tokens = %d err = %v, want 131072", q.MinTokens, err)
	}
	for _, bad := range []string{"abc", "-1", "1.5"} {
		req := httptest.NewRequest("GET", "/api/history?min_tokens="+bad, nil)
		if _, err := historyRequestQuery(req, 1, 50); err == nil {
			t.Errorf("min_tokens=%s accepted", bad)
		}
	}
}
