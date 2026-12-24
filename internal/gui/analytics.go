package gui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/routatic/proxy/internal/config"
	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/storage"
)

// AnalyticsHandler serves analytics endpoints for the dashboard.
type AnalyticsHandler struct {
	store *storage.Analytics
	db    *storage.Database
}

// NewAnalyticsHandler creates a handler backed by the given database.
// It internally creates an Analytics store and a Latency store.
func NewAnalyticsHandler(db *storage.Database) *AnalyticsHandler {
	return &AnalyticsHandler{
		store: storage.NewAnalytics(db),
		db:    db,
	}
}

func (h *AnalyticsHandler) writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (h *AnalyticsHandler) getDays(r *http.Request) int {
	daysStr := r.URL.Query().Get("days")
	if daysStr == "" {
		return 30
	}
	d, err := strconv.Atoi(daysStr)
	if err != nil || d <= 0 {
		return 30
	}
	return d
}

func analyticsRange(r *http.Request) (time.Time, time.Time, bool, error) {
	fromValue := strings.TrimSpace(r.URL.Query().Get("from"))
	toValue := strings.TrimSpace(r.URL.Query().Get("to"))
	if fromValue == "" && toValue == "" {
		return time.Time{}, time.Time{}, false, nil
	}
	if fromValue == "" || toValue == "" {
		return time.Time{}, time.Time{}, false, errors.New("from and to are both required")
	}
	from, err := time.Parse(time.RFC3339, fromValue)
	if err != nil {
		return time.Time{}, time.Time{}, false, errors.New("invalid from time")
	}
	to, err := time.Parse(time.RFC3339, toValue)
	if err != nil {
		return time.Time{}, time.Time{}, false, errors.New("invalid to time")
	}
	if !from.Before(to) {
		return time.Time{}, time.Time{}, false, errors.New("from must be before to")
	}
	if to.Sub(from) > 92*24*time.Hour {
		return time.Time{}, time.Time{}, false, errors.New("analytics range cannot exceed 92 days")
	}
	return from, to, true, nil
}

// requestedProvider treats an absent filter as all platforms, unlike routing's
// legacy empty-provider default. Validate before any query can widen the scope.
func requestedProvider(r *http.Request) (string, error) {
	provider := strings.TrimSpace(r.URL.Query().Get("provider"))
	if provider == "" {
		return "", nil
	}
	provider = config.NormalizeProvider(provider)
	if !config.SupportedProvider(provider) {
		return "", errors.New("unsupported provider filter")
	}
	return provider, nil
}

// Summary returns high-level KPIs and breakdowns.
func (h *AnalyticsHandler) Summary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	provider, err := requestedProvider(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	days := h.getDays(r)
	from, to, explicitRange, rangeErr := analyticsRange(r)
	if rangeErr != nil {
		http.Error(w, rangeErr.Error(), http.StatusBadRequest)
		return
	}
	window, err := h.window(days, from, to, explicitRange)
	if err != nil {
		writeInternalError(w, "invalid analytics window", err)
		return
	}
	window = window.ForProvider(provider)

	// recent is answered before the windowed aggregate: it is a small
	// index-backed query (8 rows) that the overview page shows beside the KPIs,
	// and fetching it first lets the page draw the live feed before the wide
	// scan finishes. The dashboard already polls this response every few
	// seconds, so the feed rides on it instead of adding a fourth request.
	var recent []recentEntry
	if r.URL.Query().Get("compare") == "1" && !explicitRange && h.db != nil {
		records, _, err := storage.NewRequests(h.db).Query(r.Context(), storage.RequestQuery{
			Page: 1, PageSize: 8, Provider: provider, SortBy: "start_time", SortOrder: "desc",
		})
		if err != nil {
			writeInternalError(w, "analytics unavailable", err)
			return
		}
		recent = recentEntries(records)
	}

	// One scan answers all four; the store folds them from a single pass and
	// caches it until the request table changes.
	snapshot, err := h.store.Summary(r.Context(), window)
	if err != nil {
		writeInternalError(w, "analytics summary failed", err)
		return
	}
	resp := map[string]any{
		"provider":     provider,
		"summary":      snapshot.Summary,
		"models":       snapshot.Models,
		"providers":    snapshot.Providers,
		"scenarios":    snapshot.Scenarios,
		"generated_at": time.Now().Format(time.RFC3339),
	}
	if r.URL.Query().Get("compare") == "1" && !explicitRange {
		now := time.Now().UTC()
		// Trailing 60 seconds, deliberately not snapped: this figure is labelled
		// "last minute" and must keep meaning that. It is also the one range here
		// that never needs the cache - a one-minute window touches a handful of
		// rows through the start-time index.
		lastMinute, err := h.summaryBetween(r.Context(), now.Add(-time.Minute), now.Add(time.Second), provider)
		if err != nil {
			writeInternalError(w, "analytics unavailable", err)
			return
		}
		// Whole minutes, so this answer is cacheable across the three-second
		// poll. The extra margin reaches the end of the current minute, which
		// holds no rows yet and therefore changes nothing.
		now = now.Truncate(time.Minute)
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		today, err := h.summaryBetween(r.Context(), todayStart, now.Add(time.Minute), provider)
		if err != nil {
			writeInternalError(w, "analytics unavailable", err)
			return
		}
		// The storage baseline still governs this wide window, so retained means
		// every trustworthy row rather than an arbitrary client-side date limit.
		retained, err := h.store.TokenSummary(r.Context(), h.store.Window(36500).ForProvider(provider))
		if err != nil {
			writeInternalError(w, "analytics unavailable", err)
			return
		}
		resp["last_minute"] = lastMinute
		resp["today"] = today
		resp["retained"] = retained
		// previous is the same-length window that ends where this one starts,
		// so the dashboard can show "vs. last period" deltas next to the KPIs.
		// It is anchored to the same UTC midnight the current window starts at
		// (Window(days) is calendar-aligned), so a 7-day comparison is the
		// seven whole days before this one rather than a rolling 7x24h slice.
		previousEnd := h.store.Window(days).Start()
		previousStart := previousEnd.AddDate(0, 0, -days)
		previousWindow, err := h.store.WindowBetween(previousStart, previousEnd)
		if err != nil {
			writeInternalError(w, "invalid analytics window", err)
			return
		}
		previous, err := h.store.TokenSummary(r.Context(), previousWindow.ForProvider(provider))
		if err != nil {
			writeInternalError(w, "analytics unavailable", err)
			return
		}
		resp["previous"] = previous
		// The overview's live pulse is a real per-minute histogram, not the
		// eight-row recent feed counted into buckets: a minute with more
		// arrivals than the feed holds would otherwise read as the feed's
		// length, and a quiet half hour as empty.
		activity, err := h.store.Activity(r.Context(), 30, provider)
		if err != nil {
			writeInternalError(w, "analytics activity failed", err)
			return
		}
		resp["activity"] = activity
		if recent != nil {
			resp["recent"] = recent
		}
	}
	h.writeJSON(w, resp)
}

// recentEntry is the subset of a request row the overview feed needs. Full
// history rows are what /api/history returns; the feed is a glanceable list,
// so it stays small and carries no content.
type recentEntry struct {
	ID           string   `json:"id"`
	StartTime    string   `json:"start_time"`
	Model        string   `json:"model"`
	Provider     string   `json:"provider"`
	Success      bool     `json:"success"`
	OutcomeKnown bool     `json:"outcome_known"`
	Streaming    bool     `json:"streaming"`
	DurationMs   int64    `json:"duration_ms"`
	FirstByteMs  int64    `json:"first_byte_ms,omitempty"`
	StartUnixMs  int64    `json:"start_unix_ms,omitempty"`
	TotalTokens  int64    `json:"total_tokens"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	ErrorMsg     string   `json:"error_msg,omitempty"`
	// Attempt and CandidatePosition drive the same fallback marker the
	// History row shows: either above 1 means a later candidate served this.
	Attempt           int `json:"attempt,omitempty"`
	CandidatePosition int `json:"candidate_position,omitempty"`
}

func recentEntries(records []history.RequestRecord) []recentEntry {
	out := make([]recentEntry, 0, len(records))
	for _, rec := range records {
		entry := recentEntry{
			ID:           rec.ID,
			StartTime:    rec.StartTime.UTC().Format(time.RFC3339),
			Model:        rec.Model,
			Provider:     rec.Provider,
			Success:      rec.Success,
			OutcomeKnown: rec.OutcomeKnown,
			Streaming:    rec.Streaming,
			DurationMs:   rec.Duration.Milliseconds(),
			FirstByteMs:  rec.FirstByte.Milliseconds(),
			StartUnixMs:  rec.StartTime.UnixMilli(),
			TotalTokens:  int64(rec.InputTokens + rec.OutputTokens + rec.CacheReadTokens + rec.CacheCreationTokens),
			ErrorMsg:     rec.ErrorMsg,

			Attempt:           rec.Attempt,
			CandidatePosition: rec.CandidatePosition,
		}
		if rec.CostKnown {
			cost := rec.CostUSD
			entry.CostUSD = &cost
		}
		out = append(out, entry)
	}
	return out
}

// window resolves the request's analytics window once, so every panel in a
// response aggregates over exactly the same range. Range values have already
// been validated by analyticsRange; a leftover error here (a zero-valued but
// parseable timestamp) keeps its original 500 status.
func (h *AnalyticsHandler) window(days int, from, to time.Time, explicitRange bool) (storage.Window, error) {
	if explicitRange {
		return h.store.WindowBetween(from, to)
	}
	return h.store.Window(days), nil
}

func (h *AnalyticsHandler) summaryBetween(ctx context.Context, from, to time.Time, provider string) (*storage.TokenSummary, error) {
	window, err := h.store.WindowBetween(from, to)
	if err != nil {
		return nil, err
	}
	return h.store.TokenSummary(ctx, window.ForProvider(provider))
}

// TokenTrend returns daily token/request aggregates.
func (h *AnalyticsHandler) TokenTrend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	provider, err := requestedProvider(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	days := h.getDays(r)
	from, to, explicitRange, rangeErr := analyticsRange(r)
	if rangeErr != nil {
		http.Error(w, rangeErr.Error(), http.StatusBadRequest)
		return
	}
	granularity := strings.TrimSpace(r.URL.Query().Get("granularity"))
	if granularity == "" {
		granularity = "day"
	}
	if granularity != "day" && granularity != "hour" {
		http.Error(w, "granularity must be day or hour", http.StatusBadRequest)
		return
	}
	window, err := h.window(days, from, to, explicitRange)
	if err != nil {
		writeInternalError(w, "invalid analytics window", err)
		return
	}
	trend, err := h.store.TokenTrend(r.Context(), window.ForProvider(provider), granularity)
	if err != nil {
		writeInternalError(w, "analytics unavailable", err)
		return
	}
	h.writeJSON(w, map[string]any{
		"provider":    provider,
		"days":        days,
		"granularity": granularity,
		"trend":       trend,
	})
}
