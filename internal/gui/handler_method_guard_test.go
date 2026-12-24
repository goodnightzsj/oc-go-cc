package gui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The read-only dashboard endpoints answer GET only. These three used to
// ignore the method entirely, so a POST or DELETE to a GET route returned a
// normal 200 body instead of the 405 the rest of the API gives - and a
// future side-effect added to one of them would have been reachable by any
// method.
func TestReadOnlyHandlersAnswerMethodsWith405(t *testing.T) {
	s := &Server{}
	ah := &AnalyticsHandler{}
	for name, handler := range map[string]http.HandlerFunc{
		"/api/analytics/summary":      ah.Summary,
		"/api/analytics/tokens/trend": ah.TokenTrend,
		"/api/metrics":                s.handleMetrics,
		"/api/perf/models":            s.handlePerformance,
		"/api/perf/aggregate":         s.handlePerformanceAggregate,
		"/api/prices":                 s.handlePrices,
		"/api/history":                s.handleHistory,
		"/api/history/summary":        s.handleHistorySummary,
		"/api/history/channels":       s.handleHistoryChannels,
		"/api/history/export":         s.handleHistoryExport,
	} {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
			rec := httptest.NewRecorder()
			handler(rec, httptest.NewRequest(method, name, nil))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s: status = %d, want 405", method, name, rec.Code)
			}
		}
	}
}
