package storage

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Analytics provides aggregated metrics for the dashboard.
type Analytics struct {
	db *Database

	// baseline optionally excludes requests recorded before it. Rows written by
	// an earlier build can carry an unusable token split — most importantly a
	// prompt that was billed entirely as fresh input because the upstream cache
	// fields were never parsed. Such a row cannot be repaired after the fact
	// (the hit/miss breakdown is simply absent), so the only honest options are
	// to drop it or to exclude it from the window. Zero means "include all".
	baseline time.Time
}

// NewAnalytics creates a new Analytics store. It inherits the database's
// configured analytics baseline, so callers get the trustworthy window by
// default without having to know the cutoff exists.
func NewAnalytics(db *Database) *Analytics {
	return &Analytics{db: db, baseline: db.AnalyticsBaseline()}
}

// Window is a resolved analytics time range. Build one with Analytics.Window or
// Analytics.WindowBetween and hand the same value to every aggregate, so one
// dashboard request reports every panel over exactly the same range.
//
// requested is the range the caller asked for; trusted is that start pushed
// forward to the trust baseline. Both travel together because rows corrected in
// place carry usage_trusted=1 and stay in usage/cost analytics even when their
// timestamp predates trusted.
type Window struct {
	requested time.Time
	trusted   time.Time
	end       time.Time
	provider  string
}

// ForProvider returns a copy scoped to one canonical provider. Empty includes all
// providers, including legacy rows whose provider is unknown.
func (w Window) ForProvider(provider string) Window {
	w.provider = provider
	return w
}

// cacheKey identifies the aggregate this window produces. Every field the scan
// reads must appear here, or two different windows would share one entry.
func (w Window) cacheKey() string {
	return strings.Join([]string{
		w.requested.UTC().Format(time.RFC3339Nano),
		w.trusted.UTC().Format(time.RFC3339Nano),
		w.end.UTC().Format(time.RFC3339Nano),
		w.provider,
	}, "\x1f")
}

// endsBeforeToday reports whether the window closes before the current UTC
// day began. Such a window holds only rows from completed days, so a request
// landing today cannot change its totals - which is what lets its cache entry
// outlive a revision bump (see TokenSummary). Windows that reach into today,
// including the trailing "last minute" and the all-retained window, stay
// revision-checked.
func (w Window) endsBeforeToday() bool {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return !w.end.IsZero() && !w.end.After(today)
}

// Window returns the window covering the last N UTC calendar days, today
// included: days=7 spans from 00:00 UTC six days ago through now. Non-positive
// days means 30.
//
// The start is a UTC midnight rather than `now - N*24h` so the daily buckets a
// caller charts are exactly N dates. With a rolling start the 7-day trend
// produced eight date buckets - the two end dates only partially inside the
// window - and disagreed with the dashboard's own "Last 7 days" preset, which
// is calendar-aligned. It matches the "Today (UTC)" framing the overview uses.
//
// The end is snapped to whole minutes and the start is already a whole minute,
// which is what lets the snapshot cache engage: the overview polls every three
// seconds, and an unsnapped `now` produced a new window - and therefore a new
// cache key - on every poll, so the most frequently requested aggregate in the
// dashboard was also the only one that never reused an answer.
//
// Snapping is a property of the window rather than of the cache, so a cached
// answer and a fresh one describe exactly the same rows.
func (a *Analytics) Window(days int) Window {
	if days <= 0 {
		days = 30
	}
	now := time.Now().UTC().Truncate(time.Minute)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	// SQLite stores request timestamps at millisecond precision. Leave a small
	// inclusive tolerance so a request inserted immediately before aggregation
	// cannot round to the half-open window's upper boundary.
	return a.window(start, now.Add(time.Minute))
}

// Start returns the window's requested start instant (before any trust-baseline
// clamp). Callers use it to derive the adjacent window for a period-over-period
// comparison without repeating the calendar arithmetic Window does.
func (w Window) Start() time.Time { return w.requested }

// WindowBetween returns the window for an explicit half-open range.
func (a *Analytics) WindowBetween(start, end time.Time) (Window, error) {
	if start.IsZero() || end.IsZero() || !start.Before(end) {
		return Window{}, errors.New("analytics start must be before end")
	}
	return a.window(start, end), nil
}

// window applies the trust baseline to the requested start. The baseline only
// ever narrows the window: a cutoff older than the request is ignored.
func (a *Analytics) window(start, end time.Time) Window {
	trusted := start
	if !a.baseline.IsZero() && a.baseline.After(trusted) {
		trusted = a.baseline
	}
	return Window{requested: start.UTC(), trusted: trusted.UTC(), end: end.UTC()}
}

// TokenSummary holds high-level token and request metrics for a time window.
type TokenSummary struct {
	TotalRequests       int64     `json:"total_requests"`
	KnownRequests       int64     `json:"known_requests"`
	ErrorRequests       int64     `json:"error_requests"`
	InputTokens         int64     `json:"input_tokens"`
	OutputTokens        int64     `json:"output_tokens"`
	CacheReadTokens     int64     `json:"cache_read_tokens"`
	CacheCreationTokens int64     `json:"cache_creation_tokens"`
	SuccessRate         float64   `json:"success_rate"` // 0-1
	EstCostUSD          float64   `json:"est_cost_usd"`
	UnknownCostRequests int64     `json:"unknown_cost_requests"`
	PeriodStart         time.Time `json:"period_start"`
	PeriodEnd           time.Time `json:"period_end"`
}

// ModelBreakdown holds per-model usage and performance stats.
type ModelBreakdown struct {
	Model                     string   `json:"model"`
	Provider                  string   `json:"provider"`
	Requests                  int64    `json:"requests"`
	KnownRequests             int64    `json:"known_requests"`
	InputTokens               int64    `json:"input_tokens"`
	OutputTokens              int64    `json:"output_tokens"`
	CacheReadTokens           int64    `json:"cache_read_tokens"`
	CacheCreationTokens       int64    `json:"cache_creation_tokens"`
	AvgLatencyMs              float64  `json:"avg_latency_ms"`
	SuccessRate               float64  `json:"success_rate"`
	TokensPerSecond           float64  `json:"tokens_per_second"`
	ContentTokensPerSecond    *float64 `json:"content_tokens_per_second,omitempty"`
	ContentSamples            int64    `json:"content_samples"`
	GenerationTokensPerSecond *float64 `json:"generation_tokens_per_second,omitempty"`
	GenerationSamples         int64    `json:"generation_samples"`
	EstCostUSD                float64  `json:"est_cost_usd"` // sum of known stored request costs
	UnknownCostRequests       int64    `json:"unknown_cost_requests"`
}

// throughputCounters carries the two sums TokensPerSecond is derived from.
//
// The rate is SUM(output)/SUM(duration), not the mean of each request's own
// rate: averaging ratios weights a 200-token reply the same as a 20K-token one,
// so a run of short requests would drag the reported figure below what the
// platform actually sustained. Totals keep the long generations' weight.
type throughputCounters struct {
	OutputTokens int64
	DurationMs   int64
}

// rate converts the counters to tokens per second of wall time. Zero duration
// means nothing measurable was in the window, which is unknown rather than
// zero throughput, so the caller reports it as such.
//
// The caller supplies the measured interval; the original execution rate uses
// the whole request, including time-to-first-token.
func (c throughputCounters) rate() float64 {
	if c.DurationMs <= 0 {
		return 0
	}
	return float64(c.OutputTokens) / (float64(c.DurationMs) / 1000.0)
}

// ProviderBreakdown holds per-provider aggregates.
//
// SuccessRate and AvgLatencyMs mirror ModelBreakdown's definitions so a
// provider row and the model rows beneath it agree: success counts only
// requests whose outcome is known, and latency averages only requests with a
// measured duration. Both are zero when nothing qualifying is in the window,
// which the panel renders as unknown rather than as 0%.
type ProviderBreakdown struct {
	Provider                  string   `json:"provider"`
	Requests                  int64    `json:"requests"`
	KnownRequests             int64    `json:"known_requests"`
	InputTokens               int64    `json:"input_tokens"`
	OutputTokens              int64    `json:"output_tokens"`
	CacheReadTokens           int64    `json:"cache_read_tokens"`
	CacheCreationTokens       int64    `json:"cache_creation_tokens"`
	AvgLatencyMs              float64  `json:"avg_latency_ms"`
	SuccessRate               float64  `json:"success_rate"`
	TokensPerSecond           float64  `json:"tokens_per_second"`
	ContentTokensPerSecond    *float64 `json:"content_tokens_per_second,omitempty"`
	ContentSamples            int64    `json:"content_samples"`
	GenerationTokensPerSecond *float64 `json:"generation_tokens_per_second,omitempty"`
	GenerationSamples         int64    `json:"generation_samples"`
	FallbackRate              float64  `json:"fallback_rate"` // % of known requests that were fallbacks
	EstCostUSD                float64  `json:"est_cost_usd"`
	UnknownCostRequests       int64    `json:"unknown_cost_requests"`
}

// ScenarioBreakdown holds proxy-owned request aggregates. Scenarios are not
// available in the OpenCode account export, so this remains a local drill-down.
type ScenarioBreakdown struct {
	Scenario            string  `json:"scenario"`
	Requests            int64   `json:"requests"`
	KnownRequests       int64   `json:"known_requests"`
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CacheReadTokens     int64   `json:"cache_read_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	SuccessRate         float64 `json:"success_rate"`
	EstCostUSD          float64 `json:"est_cost_usd"`
	UnknownCostRequests int64   `json:"unknown_cost_requests"`
}

// DailyTokenPoint is a single day in the token trend.
type DailyTokenPoint struct {
	Date                string  `json:"date"` // UTC: YYYY-MM-DD, or RFC3339 for hourly buckets
	Requests            int64   `json:"requests"`
	KnownRequests       int64   `json:"known_requests"`
	ErrorRequests       int64   `json:"error_requests"`
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CacheReadTokens     int64   `json:"cache_read_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	CostUSD             float64 `json:"cost_usd"`
	UnknownCostRequests int64   `json:"unknown_cost_requests"`
}

// AnalyticsSnapshot is every aggregate for one window, produced by a single
// scan of the request table.
//
// The dashboard polls the summary and the trend in parallel every three
// seconds, and each used to be its own full scan - five passes over a table
// that only grows, on a pure-Go SQLite driver where the scan and not the
// aggregation is what costs. Grouping once by every dimension the panels need,
// then folding in Go, makes one pass serve all of them. Measured on a 32K-row
// window: five separate scans cost 212ms, the single grouped pass 60ms.
//
// The trend here is daily. An hourly trend is a different, narrower query
// (`HourlyTrend`), because grouping 32K rows into 689 hour buckets costs about
// 45ms on its own and most views never ask for it.
//
// The fields are shared between callers of one cached snapshot. Callers must
// treat them as read-only.
type AnalyticsSnapshot struct {
	Summary   *TokenSummary
	Models    []ModelBreakdown
	Providers []ProviderBreakdown
	Scenarios []ScenarioBreakdown
	Trend     []DailyTokenPoint
}

// Summary returns every aggregate for the window. It reuses the previous answer
// while the request table has not changed, which is the normal case for a poll
// that runs every three seconds against a table growing by a few rows a minute.
func (a *Analytics) Summary(ctx context.Context, window Window) (*AnalyticsSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := a.db.lockAggregate(ctx); err != nil {
		return nil, err
	}
	defer func() { <-a.db.aggregateLoad }()

	revision, err := a.db.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	key := window.cacheKey()
	if cached, ok := a.db.cachedAnalytics(key, revision); ok {
		return cached, nil
	}
	// The snapshot reads whole-day buckets from requests_summary_rollup when
	// its revision marker is current, and direct-scans only the partial days
	// at each end of the window. The rebuild shares the budget rule the
	// history summary uses: it gets its own time under the aggregate gate so
	// a loaded host does not kill it mid-way, and a failed rebuild falls back
	// to the direct scan rather than failing the poll.
	useRollup := false
	rebuildCtx, cancelRebuild := context.WithTimeout(context.WithoutCancel(ctx), rollupRebuildBudget)
	if err := (&Requests{db: a.db}).ensureRollup(rebuildCtx, revision); err == nil {
		useRollup = true
	}
	cancelRebuild()
	snapshot, err := a.snapshot(ctx, window, useRollup)
	if err != nil {
		return nil, err
	}
	a.db.storeAnalytics(key, revision, snapshot)
	return snapshot, nil
}

// analyticBucket accumulates one group's aggregates. It is a plain struct rather
// than the wire types so the same fold can feed all five views.
type analyticBucket struct {
	requests           int64
	known              int64
	errors             int64
	successes          int64
	input              int64
	output             int64
	cacheRead          int64
	cacheCreation      int64
	cost               float64
	costRows           int64
	fallbacks          int64
	latencySum         int64
	latencyCount       int64
	tpTokens           int64
	tpDuration         int64
	contentTokens      int64
	contentDuration    int64
	contentSamples     int64
	generationTokens   int64
	generationDuration int64
	generationSamples  int64
}

func (b *analyticBucket) add(o analyticBucket) {
	b.requests += o.requests
	b.known += o.known
	b.errors += o.errors
	b.successes += o.successes
	b.input += o.input
	b.output += o.output
	b.cacheRead += o.cacheRead
	b.cacheCreation += o.cacheCreation
	b.cost += o.cost
	b.costRows += o.costRows
	b.fallbacks += o.fallbacks
	b.latencySum += o.latencySum
	b.latencyCount += o.latencyCount
	b.tpTokens += o.tpTokens
	b.tpDuration += o.tpDuration
	b.contentTokens += o.contentTokens
	b.contentDuration += o.contentDuration
	b.contentSamples += o.contentSamples
	b.generationTokens += o.generationTokens
	b.generationDuration += o.generationDuration
	b.generationSamples += o.generationSamples
}

// successRate is zero when no request in the group reported an outcome, which
// every panel renders as unknown rather than as 0%.
func (b analyticBucket) successRate() float64 {
	if b.known <= 0 {
		return 0
	}
	return float64(b.successes) / float64(b.known)
}

func (b analyticBucket) avgLatencyMs() float64 {
	if b.latencyCount <= 0 {
		return 0
	}
	return float64(b.latencySum) / float64(b.latencyCount)
}

func (b analyticBucket) tokensPerSecond() float64 {
	return throughputCounters{OutputTokens: b.tpTokens, DurationMs: b.tpDuration}.rate()
}

func (b analyticBucket) contentTokensPerSecond() *float64 {
	if b.contentSamples == 0 {
		return nil
	}
	rate := throughputCounters{OutputTokens: b.contentTokens, DurationMs: b.contentDuration}.rate()
	return &rate
}

func (b analyticBucket) generationTokensPerSecond() *float64 {
	if b.generationSamples == 0 {
		return nil
	}
	rate := throughputCounters{OutputTokens: b.generationTokens, DurationMs: b.generationDuration}.rate()
	return &rate
}

// Two conditions are measured per row rather than per window. Both are spelled
// once here because the latency panel and the throughput column must not drift
// apart: a request whose duration was never observed contributes to neither.
const (
	// measuredLatencyRollup is the per-row latency population: an observed
	// outcome with a measured duration. The window bound is the query's own
	// WHERE, so the predicate carries no placeholder and the rollup write
	// path, the rebuild and the direct scans can all share it.
	measuredLatencyRollup = observedOutcome + ` AND duration_ms > 0`
	measuredThroughput    = `r.details_known = 1 AND r.success = 1 ` +
		`AND r.duration_ms > 0 AND r.output_tokens > 0`
	// Keep this population aligned with history.RequestRecord.ContentTokensPerSecond.
	measuredContentThroughput = measuredThroughput + ` AND r.streaming = 1 ` +
		`AND r.first_content_ms >= 0 AND r.message_end_ms > r.first_content_ms ` +
		`AND r.message_end_ms <= r.duration_ms`
	// Shared by history sorting and aggregation; matches GenerationTokensPerSecond.
	measuredGenerationThroughput = `details_known = 1 AND success = 1 AND streaming = 1 ` +
		`AND generation_first_output_ms >= 0 AND generation_duration_ms >= 100 ` +
		`AND generation_output_tokens >= 0 AND generation_output_tokens <= 9007199254740991 ` +
		`AND generation_duration_ms <= duration_ms AND generation_first_output_ms <= duration_ms - generation_duration_ms`
)

// snapshotColumns is the aggregate column list the snapshot folds: the same
// order the direct scan selects and the rollup table stores (with errors
// derived as known - successes, since the rollup keeps successes and
// success_rows). Used by the partial-day direct scans so they stay identical
// to the original full-window query.
const snapshotColumns = `COUNT(*),
	       COUNT(CASE WHEN ` + observedOutcome + ` AND r.success IN (0, 1) THEN 1 END),
	       COALESCE(SUM(CASE WHEN ` + observedOutcome + ` AND r.success = 0 THEN 1 ELSE 0 END), 0),
	       COALESCE(SUM(CASE WHEN ` + observedOutcome + ` AND r.success = 1 THEN 1 ELSE 0 END), 0),
	       COALESCE(SUM(r.input_tokens), 0),
	       COALESCE(SUM(r.output_tokens), 0),
	       COALESCE(SUM(r.cache_read_tokens), 0),
	       COALESCE(SUM(r.cache_creation_tokens), 0),
	       COALESCE(SUM(r.cost_usd), 0),
	       COUNT(r.cost_usd),
	       COALESCE(SUM(CASE WHEN ` + observedOutcome + ` AND r.success IN (0, 1)
	                         THEN COALESCE(r.candidate_position, r.attempt, 1) > 1 END), 0),
	       COALESCE(SUM(CASE WHEN ` + measuredLatencyRollup + ` THEN r.duration_ms ELSE 0 END), 0),
	       COUNT(CASE WHEN ` + measuredLatencyRollup + ` THEN 1 END),
	       COALESCE(SUM(CASE WHEN ` + measuredThroughput + ` THEN r.output_tokens ELSE 0 END), 0),
	       COALESCE(SUM(CASE WHEN ` + measuredThroughput + ` THEN r.duration_ms ELSE 0 END), 0),
	       COALESCE(SUM(CASE WHEN ` + measuredContentThroughput + ` THEN r.output_tokens ELSE 0 END), 0),
	       COALESCE(SUM(CASE WHEN ` + measuredContentThroughput + ` THEN r.message_end_ms - r.first_content_ms ELSE 0 END), 0),
	       COUNT(CASE WHEN ` + measuredContentThroughput + ` THEN 1 END),
	       COALESCE(SUM(CASE WHEN ` + measuredGenerationThroughput + ` THEN generation_output_tokens ELSE 0 END), 0),
	       COALESCE(SUM(CASE WHEN ` + measuredGenerationThroughput + ` THEN generation_duration_ms ELSE 0 END), 0),
	       COUNT(CASE WHEN ` + measuredGenerationThroughput + ` THEN 1 END)`

// snapshotDirectQuery is the full-window direct scan: one row per (model,
// provider label, scenario, day) bucket. The WHERE carries its own two time
// bounds and the provider filter; snapshotColumns has no placeholders.
func snapshotDirectQuery(where string) string {
	return `
		SELECT r.model,
		       COALESCE(r.provider, '') AS provider_label,
		       COALESCE(r.provider, 'unknown') AS provider_key,
		       ` + scenarioDimension + `,
		       DATE(r.start_time) AS day,
		       ` + snapshotColumns + `
		FROM requests r
		WHERE ` + where + `
		GROUP BY 1, 2, 4, 5
	`
}

// splitWindowByDay splits [from, to) into the inclusive range of whole UTC
// days the rollup can answer (day strings, empty when there are none) and the
// partial-day spans that still need a direct scan. A day is whole when its
// midnight is at or after from and its next midnight is at or before to; the
// remainder at each end is a partial span. A window inside a single day is
// one partial span and no whole days.
func splitWindowByDay(from, to time.Time) (firstDay, lastDay string, partials [][2]time.Time) {
	dayStart := func(t time.Time) time.Time {
		t = t.UTC()
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}
	from, to = from.UTC(), to.UTC()
	if !from.Before(to) {
		return "", "", nil
	}
	fromDay, toDay := dayStart(from), dayStart(to)
	if fromDay.Equal(toDay) {
		// The whole window lies inside one UTC day: nothing is a whole day.
		return "", "", [][2]time.Time{{from, to}}
	}
	if from.After(fromDay) {
		partials = append(partials, [2]time.Time{from, fromDay.AddDate(0, 0, 1)})
		fromDay = fromDay.AddDate(0, 0, 1)
	}
	if to.After(toDay) {
		partials = append(partials, [2]time.Time{toDay, to})
	}
	if fromDay.Before(toDay) {
		firstDay = fromDay.Format("2006-01-02")
		lastDay = toDay.AddDate(0, 0, -1).Format("2006-01-02")
	}
	return firstDay, lastDay, partials
}

// snapshot runs the scan every aggregate is folded from.
//
// With useRollup the window is split into whole UTC days (read from
// requests_summary_rollup, whose buckets are the same (model, provider,
// scenario, day) grouping) and the partial days at each end (direct-scanned
// with the same column list). The 7-day window is six whole days plus today;
// the 30- and 90-day windows are almost entirely rollup rows. Without it
// (rollup rebuild failed, or an old database) the whole window is scanned
// directly, which is what the snapshot always did.
func (a *Analytics) snapshot(ctx context.Context, window Window, useRollup bool) (*AnalyticsSnapshot, error) {
	models := map[modelGroup]*analyticBucket{}
	providers := map[string]*analyticBucket{}
	scenarios := map[string]*analyticBucket{}
	days := map[string]*analyticBucket{}
	var total analyticBucket

	bucketFor := func(m map[string]*analyticBucket, key string) *analyticBucket {
		if current, ok := m[key]; ok {
			return current
		}
		created := &analyticBucket{}
		m[key] = created
		return created
	}

	// fold adds one bucket row. errors is derived from known - successes in
	// the rollup path, where the table keeps successes and success_rows but
	// not the error count.
	fold := func(model, providerLabel, providerKey, scenario, day string, b analyticBucket) {
		group := modelGroup{model: model, provider: providerLabel}
		total.add(b)
		if current, ok := models[group]; ok {
			current.add(b)
		} else {
			created := b
			models[group] = &created
		}
		bucketFor(providers, providerKey).add(b)
		bucketFor(scenarios, scenario).add(b)
		bucketFor(days, day).add(b)
	}

	// scanDirect scans a span that lies at or after the trusted baseline: every
	// row in it is in the window. The window's own semantics (rows before the
	// baseline count only when usage_trusted = 1) are applied by scanPreTrusted
	// for the [requested, trusted) span, and by the whole-window call when the
	// rollup is unavailable.
	scanDirect := func(from, to time.Time, preTrusted bool) error {
		clause := `julianday(r.start_time) >= julianday(?)
			  AND julianday(r.start_time) < julianday(?)
			  AND (? = '' OR r.provider = ?)`
		if preTrusted {
			clause = `julianday(r.start_time) >= julianday(?)
			  AND julianday(r.start_time) < julianday(?)
			  AND r.usage_trusted = 1
			  AND (? = '' OR r.provider = ?)`
		}
		rows, err := a.db.DB().QueryContext(ctx, snapshotDirectQuery(clause),
			from.Format(time.RFC3339Nano), to.Format(time.RFC3339Nano), window.provider, window.provider)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var group modelGroup
			var providerKey, scenario, day string
			var b analyticBucket
			if err := rows.Scan(&group.model, &group.provider, &providerKey, &scenario, &day,
				&b.requests, &b.known, &b.errors, &b.successes,
				&b.input, &b.output, &b.cacheRead, &b.cacheCreation,
				&b.cost, &b.costRows, &b.fallbacks,
				&b.latencySum, &b.latencyCount, &b.tpTokens, &b.tpDuration,
				&b.contentTokens, &b.contentDuration, &b.contentSamples,
				&b.generationTokens, &b.generationDuration, &b.generationSamples); err != nil {
				return err
			}
			fold(group.model, group.provider, providerKey, scenario, day, b)
		}
		return rows.Err()
	}

	// The window is [requested, end) with rows before the trusted baseline
	// admitted only when usage_trusted = 1. The rollup path therefore scans
	// [requested, trusted) with that filter, reads whole days of
	// [trusted, end) from the rollup, and direct-scans the partial days of
	// [trusted, end) at each end.
	preEnd := window.trusted
	if window.end.Before(preEnd) {
		preEnd = window.end
	}
	if window.requested.Before(preEnd) {
		if err := scanDirect(window.requested, preEnd, true); err != nil {
			return nil, err
		}
	}
	if !useRollup {
		if err := scanDirect(preEnd, window.end, false); err != nil {
			return nil, err
		}
	} else {
		firstDay, lastDay, partials := splitWindowByDay(preEnd, window.end)
		if firstDay != "" {
			rows, err := a.db.DB().QueryContext(ctx, `
				SELECT model, provider, scenario, day,
				       requests, successes, success_rows,
				       input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens,
				       cost_usd, cost_rows,
				       fallbacks, latency_sum, latency_count, tp_tokens, tp_duration,
				       content_tokens, content_duration, content_samples,
				       generation_tokens, generation_duration, generation_samples
				FROM requests_summary_rollup
				WHERE requests > 0
				  AND day >= ? AND day <= ?
				  AND (? = '' OR provider = ?)
				  AND EXISTS (SELECT 1 FROM requests)`, firstDay, lastDay, window.provider, window.provider)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var model, provider, scenario, day string
				var b analyticBucket
				var successes, successRows int64
				if err := rows.Scan(&model, &provider, &scenario, &day,
					&b.requests, &successes, &successRows,
					&b.input, &b.output, &b.cacheRead, &b.cacheCreation,
					&b.cost, &b.costRows,
					&b.fallbacks, &b.latencySum, &b.latencyCount, &b.tpTokens, &b.tpDuration,
					&b.contentTokens, &b.contentDuration, &b.contentSamples,
					&b.generationTokens, &b.generationDuration, &b.generationSamples); err != nil {
					_ = rows.Close()
					return nil, err
				}
				b.successes = successes
				b.known = successRows
				b.errors = successRows - successes
				providerKey := provider
				if providerKey == "" {
					providerKey = "unknown"
				}
				fold(model, provider, providerKey, scenario, day, b)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if err := rows.Close(); err != nil {
				return nil, err
			}
		}
		for _, span := range partials {
			if err := scanDirect(span[0], span[1], false); err != nil {
				return nil, err
			}
		}
	}

	out := &AnalyticsSnapshot{Summary: &TokenSummary{
		TotalRequests:       total.requests,
		KnownRequests:       total.known,
		ErrorRequests:       total.errors,
		InputTokens:         total.input,
		OutputTokens:        total.output,
		CacheReadTokens:     total.cacheRead,
		CacheCreationTokens: total.cacheCreation,
		SuccessRate:         total.successRate(),
		EstCostUSD:          total.cost,
		UnknownCostRequests: total.requests - total.costRows,
		PeriodStart:         window.trusted,
		PeriodEnd:           window.end,
	}}

	// The orderings reproduce the ORDER BY each query used to carry, so the
	// panels rank models and platforms exactly as they did.
	modelKeys := make([]modelGroup, 0, len(models))
	for key := range models {
		modelKeys = append(modelKeys, key)
	}
	sort.Slice(modelKeys, func(i, j int) bool {
		left, right := models[modelKeys[i]], models[modelKeys[j]]
		if left.requests != right.requests {
			return left.requests > right.requests
		}
		if modelKeys[i].provider != modelKeys[j].provider {
			return modelKeys[i].provider < modelKeys[j].provider
		}
		return modelKeys[i].model < modelKeys[j].model
	})
	out.Models = make([]ModelBreakdown, 0, len(modelKeys))
	for _, key := range modelKeys {
		b := models[key]
		out.Models = append(out.Models, ModelBreakdown{
			Model: key.model, Provider: key.provider,
			Requests: b.requests, KnownRequests: b.known,
			InputTokens: b.input, OutputTokens: b.output,
			CacheReadTokens: b.cacheRead, CacheCreationTokens: b.cacheCreation,
			AvgLatencyMs: b.avgLatencyMs(), SuccessRate: b.successRate(),
			TokensPerSecond:        b.tokensPerSecond(),
			ContentTokensPerSecond: b.contentTokensPerSecond(), ContentSamples: b.contentSamples,
			GenerationTokensPerSecond: b.generationTokensPerSecond(), GenerationSamples: b.generationSamples,
			EstCostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}

	providerKeys := make([]string, 0, len(providers))
	for key := range providers {
		providerKeys = append(providerKeys, key)
	}
	sort.Slice(providerKeys, func(i, j int) bool {
		left, right := providers[providerKeys[i]], providers[providerKeys[j]]
		if left.requests != right.requests {
			return left.requests > right.requests
		}
		return providerKeys[i] < providerKeys[j]
	})
	out.Providers = make([]ProviderBreakdown, 0, len(providerKeys))
	for _, key := range providerKeys {
		b := providers[key]
		fallbackRate := 0.0
		if b.known > 0 {
			fallbackRate = 100.0 * float64(b.fallbacks) / float64(b.known)
		}
		out.Providers = append(out.Providers, ProviderBreakdown{
			Provider: key, Requests: b.requests, KnownRequests: b.known,
			InputTokens: b.input, OutputTokens: b.output,
			CacheReadTokens: b.cacheRead, CacheCreationTokens: b.cacheCreation,
			AvgLatencyMs: b.avgLatencyMs(), SuccessRate: b.successRate(),
			TokensPerSecond: b.tokensPerSecond(), FallbackRate: fallbackRate,
			ContentTokensPerSecond: b.contentTokensPerSecond(), ContentSamples: b.contentSamples,
			GenerationTokensPerSecond: b.generationTokensPerSecond(), GenerationSamples: b.generationSamples,
			EstCostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}

	scenarioKeys := make([]string, 0, len(scenarios))
	for key := range scenarios {
		scenarioKeys = append(scenarioKeys, key)
	}
	sort.Slice(scenarioKeys, func(i, j int) bool {
		left, right := scenarios[scenarioKeys[i]], scenarios[scenarioKeys[j]]
		if left.requests != right.requests {
			return left.requests > right.requests
		}
		return scenarioKeys[i] < scenarioKeys[j]
	})
	out.Scenarios = make([]ScenarioBreakdown, 0, len(scenarioKeys))
	for _, key := range scenarioKeys {
		b := scenarios[key]
		out.Scenarios = append(out.Scenarios, ScenarioBreakdown{
			Scenario: key, Requests: b.requests, KnownRequests: b.known,
			InputTokens: b.input, OutputTokens: b.output,
			CacheReadTokens: b.cacheRead, CacheCreationTokens: b.cacheCreation,
			SuccessRate: b.successRate(),
			EstCostUSD:  b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}

	dayKeys := make([]string, 0, len(days))
	for key := range days {
		dayKeys = append(dayKeys, key)
	}
	sort.Strings(dayKeys)
	out.Trend = make([]DailyTokenPoint, 0, len(dayKeys))
	for _, key := range dayKeys {
		b := days[key]
		out.Trend = append(out.Trend, DailyTokenPoint{
			Date: key, Requests: b.requests, KnownRequests: b.known,
			ErrorRequests:   b.errors,
			InputTokens:     b.input,
			OutputTokens:    b.output,
			CacheReadTokens: b.cacheRead, CacheCreationTokens: b.cacheCreation,
			CostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}
	return out, nil
}

// TokenSummary returns aggregated token/request metrics for a resolved window.
// Corrected rows remain included through usage_trusted semantics.
//
// Its own cache: the overview's compare=1 response asks for four windows
// (today, last minute, retained, previous), and going through Summary() made
// every one of them build or evict a full snapshot - breakdowns and trend
// included - in a cache sized for the handful of ranges the Analytics tab
// reads. The scan below answers the same question with one SUM.
func (a *Analytics) TokenSummary(ctx context.Context, window Window) (*TokenSummary, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := a.db.lockAggregate(ctx); err != nil {
		return nil, err
	}
	defer func() { <-a.db.aggregateLoad }()

	revision, err := a.db.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	key := window.cacheKey()
	if cached, ok := a.db.cachedTokenSummary(key, revision); ok {
		return cached, nil
	}
	// A window that ends before today's UTC midnight is closed: requests
	// landing today cannot change its totals, yet the global revision bumps
	// with every new request and used to re-scan the previous period (19k
	// rows, ~1.2s on a loaded host) on each of the overview's 3s polls. A
	// closed window's entry may outlive its revision for a short TTL.
	if window.endsBeforeToday() {
		if cached, ok := a.db.cachedTokenSummaryTTL(key, tokenSummaryClosedTTL); ok {
			return cached, nil
		}
	}
	// The totals read whole-day buckets from requests_summary_rollup when the
	// marker is current, and direct-scan only the partial days at each end.
	// The all-retained window (36500 days) is 121k request rows direct but a
	// ~174-row rollup read plus the partial days, which is what the overview's
	// compare poll pays on every revision bump. A failed rebuild falls back
	// to the direct scan like the snapshot does.
	useRollup := false
	rebuildCtx, cancelRebuild := context.WithTimeout(context.WithoutCancel(ctx), rollupRebuildBudget)
	if err := (&Requests{db: a.db}).ensureRollup(rebuildCtx, revision); err == nil {
		useRollup = true
	}
	cancelRebuild()
	summary, err := a.queryTokenSummary(ctx, window, useRollup)
	if err != nil {
		return nil, err
	}
	if window.endsBeforeToday() {
		a.db.storeTokenSummaryTTL(key, summary)
	} else {
		a.db.storeTokenSummary(key, revision, summary)
	}
	return summary, nil
}

// queryTokenSummary answers the window's totals: the whole days from the
// rollup when useRollup, the partial days at each end by direct scan, or the
// whole window direct when the rollup is unavailable. Every condition is
// spelled exactly as in snapshot(): the shared outcome predicates carry bare
// column names, and the queries only resolve them because they select nothing
// by those names.
func (a *Analytics) queryTokenSummary(ctx context.Context, window Window, useRollup bool) (*TokenSummary, error) {
	var b analyticBucket
	// scan covers a span at or after the trusted baseline; preTrusted adds the
	// usage_trusted = 1 filter for the [requested, trusted) span, matching the
	// snapshot's window semantics.
	scan := func(from, to time.Time, preTrusted bool) error {
		clause := `julianday(r.start_time) >= julianday(?)
			  AND julianday(r.start_time) < julianday(?)
			  AND (? = '' OR r.provider = ?)`
		if preTrusted {
			clause = `julianday(r.start_time) >= julianday(?)
			  AND julianday(r.start_time) < julianday(?)
			  AND r.usage_trusted = 1
			  AND (? = '' OR r.provider = ?)`
		}
		rows, err := a.db.DB().QueryContext(ctx, `
			SELECT COUNT(*),
			       COUNT(CASE WHEN `+observedOutcome+` AND r.success IN (0, 1) THEN 1 END),
			       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND r.success = 0 THEN 1 ELSE 0 END), 0),
			       COALESCE(SUM(r.input_tokens), 0),
			       COALESCE(SUM(r.output_tokens), 0),
			       COALESCE(SUM(r.cache_read_tokens), 0),
			       COALESCE(SUM(r.cache_creation_tokens), 0),
			       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND r.success = 1 THEN 1 ELSE 0 END), 0),
			       COALESCE(SUM(r.cost_usd), 0),
			       COUNT(r.cost_usd)
			FROM requests r
			WHERE `+clause,
			from.Format(time.RFC3339Nano), to.Format(time.RFC3339Nano), window.provider, window.provider)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		var part analyticBucket
		if rows.Next() {
			if err := rows.Scan(&part.requests, &part.known, &part.errors, &part.input, &part.output, &part.cacheRead, &part.cacheCreation,
				&part.successes, &part.cost, &part.costRows); err != nil {
				return err
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		b.add(part)
		return nil
	}
	preEnd := window.trusted
	if window.end.Before(preEnd) {
		preEnd = window.end
	}
	if window.requested.Before(preEnd) {
		if err := scan(window.requested, preEnd, true); err != nil {
			return nil, err
		}
	}
	if !useRollup {
		if err := scan(preEnd, window.end, false); err != nil {
			return nil, err
		}
	} else {
		firstDay, lastDay, partials := splitWindowByDay(preEnd, window.end)
		if firstDay != "" {
			rows, err := a.db.DB().QueryContext(ctx, `
				SELECT COALESCE(SUM(requests), 0), COALESCE(SUM(success_rows), 0), COALESCE(SUM(successes), 0),
				       COALESCE(SUM(input_tokens), 0), COALESCE(SUM(output_tokens), 0),
				       COALESCE(SUM(cache_read_tokens), 0), COALESCE(SUM(cache_creation_tokens), 0),
				       COALESCE(SUM(cost_usd), 0), COALESCE(SUM(cost_rows), 0)
				FROM requests_summary_rollup
				WHERE requests > 0
				  AND day >= ? AND day <= ?
				  AND (? = '' OR provider = ?)
				  AND EXISTS (SELECT 1 FROM requests)`, firstDay, lastDay, window.provider, window.provider)
			if err != nil {
				return nil, err
			}
			var part analyticBucket
			if rows.Next() {
				if err := rows.Scan(&part.requests, &part.known, &part.successes,
					&part.input, &part.output, &part.cacheRead, &part.cacheCreation,
					&part.cost, &part.costRows); err != nil {
					_ = rows.Close()
					return nil, err
				}
				part.errors = part.known - part.successes
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, err
			}
			if err := rows.Close(); err != nil {
				return nil, err
			}
			b.add(part)
		}
		for _, span := range partials {
			if err := scan(span[0], span[1], false); err != nil {
				return nil, err
			}
		}
	}
	return &TokenSummary{
		TotalRequests:       b.requests,
		KnownRequests:       b.known,
		ErrorRequests:       b.errors,
		InputTokens:         b.input,
		OutputTokens:        b.output,
		CacheReadTokens:     b.cacheRead,
		CacheCreationTokens: b.cacheCreation,
		SuccessRate:         b.successRate(),
		EstCostUSD:          b.cost,
		UnknownCostRequests: b.requests - b.costRows,
		PeriodStart:         window.trusted,
		PeriodEnd:           window.end,
	}, nil
}

// cachedTokenSummary and storeTokenSummary hold the lightweight window sums.
// A handful of windows (today, last minute, retained, previous) are polled
// every few seconds, so the map is bounded like the snapshot cache.
func (d *Database) cachedTokenSummary(key, revision string) (*TokenSummary, bool) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.tokenSummaryRev != revision {
		return nil, false
	}
	summary, ok := d.tokenSummaries[key]
	return summary, ok
}

func (d *Database) storeTokenSummary(key, revision string, summary *TokenSummary) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.tokenSummaryRev != revision || len(d.tokenSummaries) >= analyticsCacheLimit {
		d.tokenSummaries = make(map[string]*TokenSummary, analyticsCacheLimit)
		d.tokenSummaryRev = revision
	}
	d.tokenSummaries[key] = summary
}

// tokenSummaryClosedTTL is how long a closed window's token summary may
// outlive a revision bump. The previous period's totals do not move while
// today's requests land; a minute of staleness on that comparison is
// invisible, and the recompute it avoids is a full-window scan.
const tokenSummaryClosedTTL = time.Minute

// closedTokenSummaries holds the token summaries of closed windows (windows
// ending before today's UTC midnight). It is separate from tokenSummaries
// because a revision bump clears that map; a closed window's totals cannot
// change with today's requests, so its entry stays valid across bumps for
// tokenSummaryClosedTTL and the stamp decides expiry.
type closedTokenSummary struct {
	summary *TokenSummary
	stored  time.Time
}

func (d *Database) cachedTokenSummaryTTL(key string, ttl time.Duration) (*TokenSummary, bool) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	entry, ok := d.closedTokenSummaries[key]
	if !ok || time.Since(entry.stored) > ttl {
		return nil, false
	}
	return entry.summary, true
}

func (d *Database) storeTokenSummaryTTL(key string, summary *TokenSummary) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.closedTokenSummaries == nil {
		d.closedTokenSummaries = make(map[string]closedTokenSummary, analyticsCacheLimit)
	}
	if len(d.closedTokenSummaries) >= analyticsCacheLimit {
		// Drop the oldest entry so a script sweeping closed windows cannot
		// grow the map without bound.
		oldestKey := ""
		var oldest time.Time
		for k, v := range d.closedTokenSummaries {
			if oldestKey == "" || v.stored.Before(oldest) {
				oldestKey, oldest = k, v.stored
			}
		}
		delete(d.closedTokenSummaries, oldestKey)
	}
	d.closedTokenSummaries[key] = closedTokenSummary{summary: summary, stored: time.Now()}
}

// ModelBreakdown returns usage stats per model for a resolved window.
func (a *Analytics) ModelBreakdown(ctx context.Context, window Window) ([]ModelBreakdown, error) {
	snapshot, err := a.Summary(ctx, window)
	if err != nil {
		return nil, err
	}
	return snapshot.Models, nil
}

// ScenarioBreakdown returns local usage grouped by routing scenario for a
// resolved window.
func (a *Analytics) ScenarioBreakdown(ctx context.Context, window Window) ([]ScenarioBreakdown, error) {
	snapshot, err := a.Summary(ctx, window)
	if err != nil {
		return nil, err
	}
	return snapshot.Scenarios, nil
}

// ProviderBreakdown returns usage by provider (with fallback rate) for a
// resolved window.
func (a *Analytics) ProviderBreakdown(ctx context.Context, window Window) ([]ProviderBreakdown, error) {
	snapshot, err := a.Summary(ctx, window)
	if err != nil {
		return nil, err
	}
	return snapshot.Providers, nil
}

// TokenTrend returns hourly or daily aggregates for a resolved window.
//
// A daily trend reuses the grouped snapshot. An hourly trend needs its own
// query: no panel asks for it by default, and grouping the same rows into 689
// hour buckets costs about as much as the whole daily snapshot.
func (a *Analytics) TokenTrend(ctx context.Context, window Window, granularity string) ([]DailyTokenPoint, error) {
	switch granularity {
	case "day":
		snapshot, err := a.Summary(ctx, window)
		if err != nil {
			return nil, err
		}
		return snapshot.Trend, nil
	case "hour":
		return a.hourlyTrend(ctx, window)
	default:
		return nil, errors.New("analytics granularity must be day or hour")
	}
}

// hourlyTrend buckets the window by UTC hour.
//
// Cached like the snapshot: the analytics tab polls every three seconds while
// it is open, and an hourly view is the one configuration that pays for this
// query on every poll.
func (a *Analytics) hourlyTrend(ctx context.Context, window Window) ([]DailyTokenPoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := a.db.lockAggregate(ctx); err != nil {
		return nil, err
	}
	defer func() { <-a.db.aggregateLoad }()

	revision, err := a.db.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	key := window.cacheKey()
	if cached, ok := a.db.cachedHourly(key, revision); ok {
		return cached, nil
	}

	result, err := a.queryHourly(ctx, window)
	if err != nil {
		return nil, err
	}
	a.db.storeHourly(key, revision, result)
	return result, nil
}

func (a *Analytics) queryHourly(ctx context.Context, window Window) ([]DailyTokenPoint, error) {
	rows, err := a.db.DB().QueryContext(ctx, `
		SELECT strftime('%Y-%m-%dT%H:00:00Z', r.start_time) AS bucket,
		       COUNT(*),
		       COUNT(CASE WHEN `+observedOutcome+` AND r.success IN (0, 1) THEN 1 END),
		       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND r.success = 0 THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(r.input_tokens), 0),
		       COALESCE(SUM(r.output_tokens), 0),
		       COALESCE(SUM(r.cache_read_tokens), 0),
		       COALESCE(SUM(r.cache_creation_tokens), 0),
		       COALESCE(SUM(r.cost_usd), 0),
		       COUNT(r.cost_usd)
		FROM requests r
		WHERE julianday(r.start_time) >= julianday(?)
		  AND julianday(r.start_time) < julianday(?)
		  AND (julianday(r.start_time) >= julianday(?) OR r.usage_trusted = 1)
		  AND (? = '' OR r.provider = ?)
		GROUP BY bucket
		ORDER BY bucket
	`, window.requested.Format(time.RFC3339Nano), window.end.Format(time.RFC3339Nano),
		window.trusted.Format(time.RFC3339Nano), window.provider, window.provider)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make([]DailyTokenPoint, 0)
	for rows.Next() {
		var point DailyTokenPoint
		var costRows int64
		if err := rows.Scan(&point.Date, &point.Requests, &point.KnownRequests, &point.ErrorRequests,
			&point.InputTokens, &point.OutputTokens, &point.CacheReadTokens,
			&point.CacheCreationTokens, &point.CostUSD, &costRows); err != nil {
			return nil, err
		}
		point.UnknownCostRequests = point.Requests - costRows
		result = append(result, point)
	}
	return result, rows.Err()
}

// analyticsCacheLimit bounds the snapshot cache. The dashboard offers a handful
// of date ranges and platforms; the limit exists so a script sweeping query
// parameters cannot grow the map without bound.
const analyticsCacheLimit = 32

// cachedAnalytics returns the snapshot computed for this window, if the request
// table still holds the same rows.
func (d *Database) cachedAnalytics(key, revision string) (*AnalyticsSnapshot, bool) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.analyticsRevision != revision {
		return nil, false
	}
	snapshot, ok := d.analytics[key]
	return snapshot, ok
}

func (d *Database) storeAnalytics(key, revision string, snapshot *AnalyticsSnapshot) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.analyticsRevision != revision || len(d.analytics) >= analyticsCacheLimit {
		d.analytics = make(map[string]*AnalyticsSnapshot, analyticsCacheLimit)
		d.analyticsRevision = revision
	}
	d.analytics[key] = snapshot
}

// cachedHourly and storeHourly carry the hourly trend, which is a separate
// query with its own lifetime. It shares the snapshot's bound and its revision
// validation but not its map: an hourly view must not evict the daily snapshot
// the rest of the tab is reading.
func (d *Database) cachedHourly(key, revision string) ([]DailyTokenPoint, bool) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.hourlyRevision != revision {
		return nil, false
	}
	points, ok := d.hourly[key]
	return points, ok
}

func (d *Database) storeHourly(key, revision string, points []DailyTokenPoint) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.hourlyRevision != revision || len(d.hourly) >= analyticsCacheLimit {
		d.hourly = make(map[string][]DailyTokenPoint, analyticsCacheLimit)
		d.hourlyRevision = revision
	}
	d.hourly[key] = points
}

// MinuteActivity is one minute of request arrivals: the UTC minute start and
// how many requests began in it.
type MinuteActivity struct {
	Minute string `json:"minute"`
	Count  int64  `json:"count"`
}

// Activity returns per-minute request counts for the trailing `minutes`
// minutes, ending with the minute in progress. It reads start_time through the
// existing index (a half-hour slice of one column), not the recent feed: the
// feed is the eight newest requests, so a busy minute could show fewer
// arrivals than it had and a quiet half hour looked the same as an empty one.
//
// The trailing window is snapped to the current minute so consecutive three-
// second polls share one cached answer until a request lands.
func (a *Analytics) Activity(ctx context.Context, minutes int, provider string) ([]MinuteActivity, error) {
	if minutes <= 0 || minutes > 24*60 {
		minutes = 30
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := a.db.lockAggregate(ctx); err != nil {
		return nil, err
	}
	defer func() { <-a.db.aggregateLoad }()

	revision, err := a.db.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Minute)
	start := now.Add(-time.Duration(minutes) * time.Minute)
	key := now.Format(time.RFC3339) + "|" + strconv.Itoa(minutes) + "|" + provider
	if cached, ok := a.db.cachedActivity(key, revision); ok {
		return cached, nil
	}
	// julianday bounds, not string comparison: start_time is stored as
	// RFC3339Nano ("2026-12-23T16:00:00Z"), whose byte ten is "T" rather than
	// the space in a "%Y-%m-%d %H:%M:%S" bound, so a lexical bound compares
	// "T" against " " and the whole range matches nothing. The index cannot
	// serve a julianday() range directly, but a half-hour slice of one table is
	// small enough that the scan is bounded by the same 30-minute predicate.
	rows, err := a.db.DB().QueryContext(ctx, `
		SELECT strftime('%Y-%m-%dT%H:%M:00Z', r.start_time) AS bucket, COUNT(*)
		FROM requests r
		WHERE julianday(r.start_time) >= julianday(?)
		  AND julianday(r.start_time) < julianday(?)
		  AND (? = '' OR r.provider = ?)
		GROUP BY bucket
	`, start.Format(time.RFC3339Nano), now.Add(time.Minute).Format(time.RFC3339Nano), provider, provider)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]MinuteActivity, 0, minutes)
	for rows.Next() {
		var item MinuteActivity
		if err := rows.Scan(&item.Minute, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	a.db.storeActivity(key, revision, out)
	return out, nil
}

func (d *Database) cachedActivity(key, revision string) ([]MinuteActivity, bool) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.activityRevision != revision {
		return nil, false
	}
	items, ok := d.activity[key]
	return items, ok
}

func (d *Database) storeActivity(key, revision string, items []MinuteActivity) {
	d.analyticsMu.Lock()
	defer d.analyticsMu.Unlock()
	if d.activityRevision != revision || len(d.activity) >= analyticsCacheLimit {
		d.activity = make(map[string][]MinuteActivity, analyticsCacheLimit)
		d.activityRevision = revision
	}
	d.activity[key] = items
}
