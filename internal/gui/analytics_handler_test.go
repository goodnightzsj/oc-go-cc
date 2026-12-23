package gui

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/storage"
)

func TestAnalyticsSummaryUsesPrimaryRequestHistory(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "analytics.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := storage.NewRequests(db).Insert(history.RequestRecord{
		ID: "request-a", StartTime: time.Now().UTC(), Model: "model-a", Provider: "platform-a",
		InputTokens: 10, OutputTokens: 2, CacheReadTokens: 30,
		CostKnown: true, CostUSD: 0.00001234, CostSource: storage.CostSourceProvider, Success: true,
	}); err != nil {
		t.Fatalf("insert request: %v", err)
	}
	recorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(recorder, httptest.NewRequest("GET", "/api/analytics/summary?days=30", nil))
	if recorder.Code != 200 {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Summary    storage.TokenSummary  `json:"summary"`
		LastMinute *storage.TokenSummary `json:"last_minute"`
		Today      *storage.TokenSummary `json:"today"`
		Retained   *storage.TokenSummary `json:"retained"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Summary.TotalRequests != 1 || response.Summary.EstCostUSD != 0.00001234 {
		t.Fatalf("unexpected request summary: %+v", response.Summary)
	}
	compareRecorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(compareRecorder, httptest.NewRequest("GET", "/api/analytics/summary?days=30&compare=1", nil))
	if compareRecorder.Code != 200 {
		t.Fatalf("comparison status = %d, body = %s", compareRecorder.Code, compareRecorder.Body.String())
	}
	if err := json.Unmarshal(compareRecorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode comparison response: %v", err)
	}
	if response.LastMinute == nil || response.Today == nil || response.Retained == nil || response.LastMinute.TotalRequests != 1 || response.Today.TotalRequests != 1 || response.Retained.TotalRequests != 1 {
		t.Fatalf("unexpected comparison summaries: last_minute=%+v today=%+v retained=%+v", response.LastMinute, response.Today, response.Retained)
	}
	if _, err := db.DB().Exec(`UPDATE requests SET start_time = ? WHERE id = ?`, time.Now().UTC().Add(-2*time.Minute).Format(time.RFC3339Nano), "request-a"); err != nil {
		t.Fatalf("age request: %v", err)
	}
	idleRecorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(idleRecorder, httptest.NewRequest("GET", "/api/analytics/summary?days=30&compare=1", nil))
	if err := json.Unmarshal(idleRecorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode idle comparison: %v", err)
	}
	if response.LastMinute == nil || response.LastMinute.TotalRequests != 0 {
		t.Fatalf("idle last-minute requests = %+v, want zero", response.LastMinute)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode response fields: %v", err)
	}
	if _, ok := fields["account"]; ok {
		t.Fatal("analytics response still exposes a separate account data source")
	}
}

func TestAnalyticsExplicitRangeAndHourlyTrend(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "analytics.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()

	requests := storage.NewRequests(db)
	for _, record := range []history.RequestRecord{
		{
			ID: "inside", StartTime: time.Date(2026, 8, 9, 12, 30, 0, 0, time.UTC),
			Model: "model-a", Provider: "platform-a", InputTokens: 10, OutputTokens: 2,
			CostKnown: true, CostUSD: 0.25, Success: true,
		},
		{
			ID: "outside", StartTime: time.Date(2026, 8, 8, 23, 59, 0, 0, time.UTC),
			Model: "model-b", Provider: "platform-b", InputTokens: 90, OutputTokens: 8,
			CostKnown: true, CostUSD: 1.25, Success: true,
		},
	} {
		if err := requests.Insert(record); err != nil {
			t.Fatalf("insert %s: %v", record.ID, err)
		}
	}

	handler := NewAnalyticsHandler(db)
	rangeQuery := "from=2026-08-09T00:00:00Z&to=2026-08-10T00:00:00Z"
	summaryRecorder := httptest.NewRecorder()
	handler.Summary(summaryRecorder, httptest.NewRequest("GET", "/api/analytics/summary?"+rangeQuery, nil))
	if summaryRecorder.Code != 200 {
		t.Fatalf("summary status = %d, body = %s", summaryRecorder.Code, summaryRecorder.Body.String())
	}
	var summaryResponse struct {
		Summary storage.TokenSummary `json:"summary"`
	}
	if err := json.Unmarshal(summaryRecorder.Body.Bytes(), &summaryResponse); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summaryResponse.Summary.TotalRequests != 1 || summaryResponse.Summary.EstCostUSD != 0.25 {
		t.Fatalf("explicit range included the wrong rows: %+v", summaryResponse.Summary)
	}

	trendRecorder := httptest.NewRecorder()
	handler.TokenTrend(trendRecorder, httptest.NewRequest("GET", "/api/analytics/trend?"+rangeQuery+"&granularity=hour", nil))
	if trendRecorder.Code != 200 {
		t.Fatalf("trend status = %d, body = %s", trendRecorder.Code, trendRecorder.Body.String())
	}
	var trendResponse struct {
		Granularity string                    `json:"granularity"`
		Trend       []storage.DailyTokenPoint `json:"trend"`
	}
	if err := json.Unmarshal(trendRecorder.Body.Bytes(), &trendResponse); err != nil {
		t.Fatalf("decode trend: %v", err)
	}
	if trendResponse.Granularity != "hour" || len(trendResponse.Trend) != 1 || trendResponse.Trend[0].Requests != 1 {
		t.Fatalf("unexpected hourly trend: %+v", trendResponse)
	}
}

func TestAnalyticsRejectsInvalidRangeAndGranularity(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "analytics.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()
	handler := NewAnalyticsHandler(db)

	for _, target := range []string{
		"/api/analytics/summary?from=2026-08-09T00:00:00Z",
		"/api/analytics/summary?from=2026-08-10T00:00:00Z&to=2026-08-09T00:00:00Z",
		"/api/analytics/summary?from=2026-01-01T00:00:00Z&to=2026-08-10T00:00:00Z",
		"/api/analytics/trend?granularity=week",
	} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("GET", target, nil)
		if request.URL.Path == "/api/analytics/trend" {
			handler.TokenTrend(recorder, request)
		} else {
			handler.Summary(recorder, request)
		}
		if recorder.Code != 400 {
			t.Errorf("%s: status = %d, body = %s", target, recorder.Code, recorder.Body.String())
		}
	}
}

// A compare request also reports the window that ended when the current one
// started, so the dashboard can show period-over-period deltas.
func TestAnalyticsSummaryCompareReportsPreviousWindow(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "analytics.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()
	now := time.Now().UTC().Truncate(time.Minute)
	requests := storage.NewRequests(db)
	for _, record := range []history.RequestRecord{
		{ID: "current", StartTime: now.Add(-time.Hour), Model: "model-a", Provider: "platform-a",
			InputTokens: 10, OutputTokens: 2, CostKnown: true, CostUSD: 0.25, Success: true},
		{ID: "previous", StartTime: now.AddDate(0, 0, -8), Model: "model-a", Provider: "platform-a",
			InputTokens: 20, OutputTokens: 4, CostKnown: true, CostUSD: 0.75, Success: true},
	} {
		if err := requests.Insert(record); err != nil {
			t.Fatalf("insert %s: %v", record.ID, err)
		}
	}
	recorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(recorder, httptest.NewRequest("GET", "/api/analytics/summary?days=7&compare=1", nil))
	if recorder.Code != 200 {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Summary  storage.TokenSummary  `json:"summary"`
		Previous *storage.TokenSummary `json:"previous"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Summary.TotalRequests != 1 {
		t.Fatalf("current window requests = %d, want 1", response.Summary.TotalRequests)
	}
	if response.Previous == nil || response.Previous.TotalRequests != 1 || response.Previous.EstCostUSD != 0.75 {
		t.Fatalf("previous window = %+v, want the single 8-day-old request", response.Previous)
	}
	// Without compare the extra window is not computed.
	plainRecorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(plainRecorder, httptest.NewRequest("GET", "/api/analytics/summary?days=7", nil))
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(plainRecorder.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode plain response: %v", err)
	}
	if _, ok := fields["previous"]; ok {
		t.Fatal("previous is reported without compare=1")
	}
}

// The compare response also carries a compact recent-activity feed so the
// overview page shows the newest requests without a fourth request.
func TestAnalyticsSummaryCompareReportsRecentRequests(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "analytics.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()
	now := time.Now().UTC().Truncate(time.Minute)
	requests := storage.NewRequests(db)
	for i, id := range []string{"older", "newer"} {
		record := history.RequestRecord{
			ID: id, StartTime: now.Add(-time.Duration(2-i) * time.Hour), Model: "model-a", Provider: "workbuddy",
			InputTokens: 10, OutputTokens: 2, CostKnown: true, CostUSD: 0.25, Success: true,
		}
		if err := requests.Insert(record); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	recorder := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(recorder, httptest.NewRequest("GET", "/api/analytics/summary?days=7&compare=1", nil))
	if recorder.Code != 200 {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Recent []recentEntry `json:"recent"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Recent) != 2 {
		t.Fatalf("recent = %d entries, want 2", len(response.Recent))
	}
	if response.Recent[0].ID != "newer" || response.Recent[1].ID != "older" {
		t.Fatalf("recent is not newest-first: %+v", response.Recent)
	}
	if response.Recent[0].TotalTokens != 12 || response.Recent[0].CostUSD == nil || *response.Recent[0].CostUSD != 0.25 {
		t.Fatalf("recent entry lost its figures: %+v", response.Recent[0])
	}
	// The overview's pulse and live rows bucket on a numeric epoch, not a
	// formatted timestamp, so the feed carries it alongside the ISO string.
	if got, want := response.Recent[0].StartUnixMs, now.Add(-time.Hour).UnixMilli(); got != want {
		t.Fatalf("recent start_unix_ms = %d, want %d", got, want)
	}
	// Scoped to a provider, the feed only carries that provider's rows.
	other := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(other, httptest.NewRequest("GET", "/api/analytics/summary?days=7&compare=1&provider=cline-pass", nil))
	var scoped struct {
		Recent []recentEntry `json:"recent"`
	}
	if err := json.Unmarshal(other.Body.Bytes(), &scoped); err != nil {
		t.Fatalf("decode scoped response: %v", err)
	}
	if len(scoped.Recent) != 0 {
		t.Fatalf("provider filter leaked into recent: %+v", scoped.Recent)
	}
}

// The overview's live pulse reads `activity` from the compare=1 response: a
// per-minute histogram of the trailing half hour. It must be present there and
// absent from a plain range summary, which never asked for the glance data.
func TestAnalyticsSummaryCompareCarriesTheActivityHistogram(t *testing.T) {
	db, err := storage.Open(storage.Config{DatabasePath: filepath.Join(t.TempDir(), "activity.db")})
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := storage.NewRequests(db).Insert(history.RequestRecord{
		ID: "recent", StartTime: time.Now().UTC(), Model: "m", Provider: "workbuddy", Success: true, OutcomeKnown: true,
	}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	var response struct {
		Activity []storage.MinuteActivity `json:"activity"`
	}
	rec := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(rec, httptest.NewRequest("GET", "/api/analytics/summary?days=7&compare=1", nil))
	if rec.Code != 200 {
		t.Fatalf("compare status = %d body = %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, item := range response.Activity {
		total += item.Count
	}
	if total != 1 {
		t.Fatalf("activity total = %d, want 1; activity=%+v", total, response.Activity)
	}

	plain := httptest.NewRecorder()
	NewAnalyticsHandler(db).Summary(plain, httptest.NewRequest("GET", "/api/analytics/summary?days=7", nil))
	var without map[string]any
	if err := json.Unmarshal(plain.Body.Bytes(), &without); err != nil {
		t.Fatal(err)
	}
	if _, ok := without["activity"]; ok {
		t.Fatalf("a plain summary must not carry activity: %v", without["activity"])
	}
}
