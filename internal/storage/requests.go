package storage

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/metrics"
)

const (
	CostSourceEstimated = "estimated"
	CostSourceProvider  = "provider"
	// Legacy imports never mark streaming. A failed stream was locally observed
	// even when missing usage left details_known=0. Explicit new values win.
	observedOutcome = `COALESCE(outcome_known, CASE WHEN details_known = 1 OR (streaming = 1 AND success = 0) THEN 1 ELSE 0 END) = 1`
	// totalTokensSQL is the four-part sum the history table labels "Tokens".
	// The column, its sort and the min_tokens filter all read this one
	// expression so they cannot disagree about what a row's total is.
	totalTokensSQL = `(COALESCE(input_tokens, 0) + COALESCE(output_tokens, 0) + COALESCE(cache_read_tokens, 0) + COALESCE(cache_creation_tokens, 0))`
)

// Requests provides methods for reading and writing request records.
type Requests struct {
	db *Database
}

// NewRequests creates a new Requests repository backed by the given database.
func NewRequests(db *Database) *Requests {
	return &Requests{db: db}
}

// storageWriteBudget bounds one write. It exceeds the 30s an aggregate may hold
// the only connection for; past that the write is genuinely stuck rather than
// waiting in line.
const storageWriteBudget = 45 * time.Second

// Insert stores a request record, replacing any existing record with the same ID.
func (r *Requests) Insert(rec history.RequestRecord) error {
	var generationStart, generationDuration, generationOutput *int64
	if s := rec.GenerationSample; s != nil {
		if !rec.ValidGenerationSample() {
			return fmt.Errorf("invalid generation sample for request %q", rec.ID)
		}
		generationStart, generationDuration, generationOutput = &s.FirstOutputMs, &s.DurationMs, &s.OutputTokens
	}
	// The insert shares the one connection with every aggregate. A cold
	// grouped scan is allowed 30s, so a 5s insert budget meant a request could
	// lose its history row to an Analytics read that had nothing to do with it.
	ctx, cancel := context.WithTimeout(context.Background(), storageWriteBudget)
	defer cancel()

	attempt := rec.Attempt
	if attempt < 1 {
		attempt = 1
	}
	costUSD, costSource, err := r.costForRecord(ctx, rec)
	if err != nil {
		return err
	}

	// One transaction for the request row, its rollup delta and the rollup's
	// revision marker: a crash or rollback leaves all three together, and the
	// dashboard's next poll sees either the old answer or the new one, never a
	// half-applied rollup.
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// A row with this id may already exist (an idempotent import retrying).
	// INSERT OR REPLACE removes it silently - no DELETE trigger fires for a
	// REPLACE conflict - so the rollup has to subtract the old row's
	// contribution explicitly before the replace overwrites it.
	if err := applyRollupDeltaTx(ctx, tx, rec.ID, -1); err != nil {
		return err
	}

	// INSERT OR REPLACE deletes and re-inserts, so a conflict would reset
	// created_at (pushing the retention cutoff forward) and clear usage_trusted.
	// No current writer reuses an id - each attempt generates its own - so this
	// is the idempotent-import hazard to keep in mind rather than a live
	// defect; the fix would be an ON CONFLICT DO UPDATE listing these columns
	// explicitly.
	_, err = tx.ExecContext(ctx, `
		INSERT OR REPLACE INTO requests (
			id, request_id, model, requested_model, provider, scenario, start_time, duration_ms,
			input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, reasoning_tokens,
			cost_usd, cost_source, details_known, outcome_known, usage_trusted, streaming, success, error_msg, attempt,
			peak_multiplier, upstream_channel, upstream_model, response_model, first_byte_ms, reasoning_effort,
			key_hint, first_event_ms, first_content_ms, message_end_ms,
			generation_first_output_ms, generation_duration_ms, generation_output_tokens, candidate_position
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		rec.ID,
		nullIfEmpty(rec.RequestID),
		rec.Model,
		requestedModelForRecord(rec),
		rec.Provider,
		rec.Scenario,
		rec.StartTime.UTC().Format(time.RFC3339Nano),
		rec.Duration.Milliseconds(),
		rec.InputTokens,
		rec.OutputTokens,
		rec.CacheReadTokens,
		rec.CacheCreationTokens,
		rec.ReasoningTokens,
		costUSD,
		costSource,
		boolToInt(!rec.UsageUnobserved),
		boolToInt(rec.Streaming),
		boolToInt(rec.Success),
		rec.ErrorMsg,
		attempt,
		peakMultiplierForRecord(rec),
		nullIfEmpty(rec.UpstreamChannel),
		nullIfEmpty(rec.UpstreamModel),
		nullIfEmpty(rec.ResponseModel),
		nullIfZero(int64(rec.FirstByte.Milliseconds())),
		nullIfEmpty(rec.ReasoningEffort),
		nullIfEmpty(rec.KeyHint),
		rec.FirstEventMs,
		rec.FirstContentMs,
		rec.MessageEndMs,
		generationStart, generationDuration, generationOutput,
		nullIfZero(int64(rec.CandidatePosition)),
	)
	if err != nil {
		return err
	}
	// The insert trigger has already advanced history_revision by one inside
	// this transaction. A rollup that described the previous revision now
	// describes this one too - if its marker is still there, move it; if it is
	// missing or was already behind, leave it behind so the next Summary
	// rebuilds from the request rows. Moving a behind marker would claim a
	// rollup covers rows it never saw.
	if err := applyRollupDeltaTx(ctx, tx, rec.ID, 1); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE schema_info SET value = (SELECT CAST(revision AS TEXT) FROM history_revision WHERE id = 1)
		WHERE key = ? AND value = (SELECT CAST(revision - 1 AS TEXT) FROM history_revision WHERE id = 1)`, summaryRollupMarkerKey); err != nil {
		return err
	}
	return tx.Commit()
}

// applyRollupDeltaTx adds (sign=1) or removes (sign=-1) one request row's
// contribution from requests_summary_rollup, reading the row's own columns so
// the grouping rules stay in one place: provider NULL becomes ”, the two
// no-choice scenario spellings collapse to "override", the day is
// DATE(start_time) - UTC, which SQLite computes for an offset spelling too -
// and the outcome predicate is observedOutcome verbatim. The bucket row is
// removed when its request count reaches zero so the table holds no ghosts.
//
// This is the write-path half of the rollup; the read path (summarize) trusts
// the table only while its revision marker matches history_revision, so a row
// that arrived by any other writer (a CLI import, a raw SQL fixture) is picked
// up by the rebuild instead of being lost here.
func applyRollupDeltaTx(ctx context.Context, tx *sql.Tx, id string, sign int) error {
	// Build the delta from the stored row with the same expressions the full
	// summarize query uses, then upsert it. `sign` scales every column; the
	// delete-side cleanup uses `requests <= 0` on the bucket keyed by the row.
	q := `
		INSERT INTO requests_summary_rollup (model, provider, scenario, day, requests, successes, success_rows,
			input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, total_tokens, cost_usd, cost_rows,
			fallbacks, latency_sum, latency_count, tp_tokens, tp_duration,
			content_tokens, content_duration, content_samples,
			generation_tokens, generation_duration, generation_samples)
		SELECT r.model, COALESCE(r.provider, ''), ` + scenarioDimension + `, DATE(r.start_time),
		       ?1 * 1,
		       ?1 * CASE WHEN ` + observedOutcome + ` AND r.success = 1 THEN 1 ELSE 0 END,
		       ?1 * CASE WHEN ` + observedOutcome + ` AND r.success IN (0, 1) THEN 1 ELSE 0 END,
		       ?1 * COALESCE(r.input_tokens, 0), ?1 * COALESCE(r.output_tokens, 0),
		       ?1 * COALESCE(r.cache_read_tokens, 0), ?1 * COALESCE(r.cache_creation_tokens, 0),
		       ?1 * (COALESCE(r.input_tokens, 0) + COALESCE(r.output_tokens, 0) + COALESCE(r.cache_read_tokens, 0) + COALESCE(r.cache_creation_tokens, 0)),
		       ?1 * COALESCE(r.cost_usd, 0), ?1 * CASE WHEN r.cost_usd IS NULL THEN 0 ELSE 1 END,
		       ?1 * CASE WHEN ` + observedOutcome + ` AND r.success IN (0, 1)
		                  THEN COALESCE(r.candidate_position, r.attempt, 1) > 1 ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredLatencyRollup + ` THEN r.duration_ms ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredLatencyRollup + ` THEN 1 ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredThroughput + ` THEN r.output_tokens ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredThroughput + ` THEN r.duration_ms ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredContentThroughput + ` THEN r.output_tokens ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredContentThroughput + ` THEN r.message_end_ms - r.first_content_ms ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredContentThroughput + ` THEN 1 ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredGenerationThroughput + ` THEN generation_output_tokens ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredGenerationThroughput + ` THEN generation_duration_ms ELSE 0 END,
		       ?1 * CASE WHEN ` + measuredGenerationThroughput + ` THEN 1 ELSE 0 END
		FROM requests r WHERE r.id = ?2
		ON CONFLICT(model, provider, scenario, day) DO UPDATE SET
			requests = requests + excluded.requests,
			successes = successes + excluded.successes,
			success_rows = success_rows + excluded.success_rows,
			input_tokens = input_tokens + excluded.input_tokens,
			output_tokens = output_tokens + excluded.output_tokens,
			cache_read_tokens = cache_read_tokens + excluded.cache_read_tokens,
			cache_creation_tokens = cache_creation_tokens + excluded.cache_creation_tokens,
			total_tokens = total_tokens + excluded.total_tokens,
			cost_usd = cost_usd + excluded.cost_usd,
			cost_rows = cost_rows + excluded.cost_rows,
			fallbacks = fallbacks + excluded.fallbacks,
			latency_sum = latency_sum + excluded.latency_sum,
			latency_count = latency_count + excluded.latency_count,
			tp_tokens = tp_tokens + excluded.tp_tokens,
			tp_duration = tp_duration + excluded.tp_duration,
			content_tokens = content_tokens + excluded.content_tokens,
			content_duration = content_duration + excluded.content_duration,
			content_samples = content_samples + excluded.content_samples,
			generation_tokens = generation_tokens + excluded.generation_tokens,
			generation_duration = generation_duration + excluded.generation_duration,
			generation_samples = generation_samples + excluded.generation_samples
	`
	if _, err := tx.ExecContext(ctx, q, sign, id); err != nil {
		return err
	}
	if sign < 0 {
		// A replaced row leaves its old bucket behind if the key moved; the
		// upsert above only touches the new key, so prune the old one the same
		// way: any bucket with no rows left goes away.
		if _, err := tx.ExecContext(ctx, `DELETE FROM requests_summary_rollup WHERE requests <= 0`); err != nil {
			return err
		}
	}
	return nil
}

// requestedModelForRecord returns the model to store, or NULL when the client
// asked for the model that served it.
//
// Storing NULL rather than a copy of Model keeps the column meaningful as a
// filter: "where the client's model differs from the served one" is then a plain
// non-null test, and a row cannot claim a reroute that did not happen. It also
// keeps the column sparse, so an index over it (if one is ever added) stays
// small.
func requestedModelForRecord(rec history.RequestRecord) any {
	if !history.RequestedModelDiffers(rec.RequestedModel, rec.Model) {
		return nil
	}
	return strings.TrimSpace(rec.RequestedModel)
}

// nullIfEmpty keeps "we did not observe a channel" distinct from "we observed
// an empty one". Only the former is a real state, so it is the only one stored.
func nullIfEmpty(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

// nullIfZero keeps "not measured" distinct from "measured as zero". A latency
// of 0ms is not a real observation, so it is the absence that gets stored.
func nullIfZero(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}

// RequestQuery describes a filtered, sorted history page. Empty fields keep
// the existing all-records behavior.
type RequestQuery struct {
	Page, PageSize     int
	Search, Model      string
	Provider, Scenario string
	// Channel filters on the upstream channel the gateway reported. Only
	// ClinePass publishes one, so this narrows that platform's rows; a row from
	// any other platform stores NULL and can never match a channel name.
	Channel            string
	CostSource         string
	Start, End         *time.Time
	Success, Streaming *bool
	// MinTokens keeps only rows whose four-part token total (the "Tokens"
	// column) is at least this large; zero means no floor. Long-context
	// triage is the reason: the handful of requests that approach a model's
	// context window are outliers a total token count cannot see.
	MinTokens         int64
	SortBy, SortOrder string
}

type RequestSummary struct {
	TotalRequests       int64              `json:"total_requests"`
	SuccessRate         float64            `json:"success_rate"`
	SuccessRows         int64              `json:"success_rows"`
	TotalTokens         int64              `json:"total_tokens"`
	InputTokens         int64              `json:"input_tokens"`
	OutputTokens        int64              `json:"output_tokens"`
	CacheReadTokens     int64              `json:"cache_read_tokens"`
	CacheCreationTokens int64              `json:"cache_creation_tokens"`
	CostUSD             float64            `json:"cost_usd"`
	CostRows            int64              `json:"cost_rows"`
	UnknownCostRequests int64              `json:"unknown_cost_requests"`
	Models              []RequestBreakdown `json:"models"`
	Providers           []RequestBreakdown `json:"providers"`
	Scenarios           []RequestBreakdown `json:"scenarios"`
	Trend               []RequestTrend     `json:"trend"`
}

type RequestBreakdown struct {
	Name                string  `json:"name"`
	Provider            string  `json:"provider,omitempty"` // model breakdowns only
	Requests            int64   `json:"requests"`
	Tokens              int64   `json:"tokens"`
	CostUSD             float64 `json:"cost_usd"`
	UnknownCostRequests int64   `json:"unknown_cost_requests"`
}

type RequestTrend struct {
	Date                string  `json:"date"` // UTC calendar date
	Requests            int64   `json:"requests"`
	Tokens              int64   `json:"tokens"`
	CostUSD             float64 `json:"cost_usd"`
	UnknownCostRequests int64   `json:"unknown_cost_requests"`
}

// scenarioDimension collapses the two spellings of "no scenario was chosen"
// into one label. A row written by the override path and a row whose scenario
// was never recorded mean the same thing to the reader, so they share a bucket
// rather than appearing as two rows that each look like half the traffic.
const scenarioDimension = `CASE WHEN LOWER(TRIM(COALESCE(scenario, ''))) IN ('', 'unknown') THEN 'override' ELSE scenario END`

// requestBucket accumulates one group's aggregates. It is a plain struct rather
// than the wire types so the same fold can feed all four dimensions.
type requestBucket struct {
	requests      int64
	successes     int64
	successRows   int64
	input         int64
	output        int64
	cacheRead     int64
	cacheCreation int64
	tokens        int64
	cost          float64
	costRows      int64
}

func (b *requestBucket) add(o requestBucket) {
	b.requests += o.requests
	b.successes += o.successes
	b.successRows += o.successRows
	b.input += o.input
	b.output += o.output
	b.cacheRead += o.cacheRead
	b.cacheCreation += o.cacheCreation
	b.tokens += o.tokens
	b.cost += o.cost
	b.costRows += o.costRows
}

// modelGroup keys a model breakdown, which is per model *and* platform: the
// same model name served by two platforms is two rows, as it was when the
// database did the grouping.
type modelGroup struct {
	model    string
	provider string
}

// summaryCacheKey identifies a cached summary by the filter that produced it.
// Every field requestWhere reads must appear here, or two different filters
// would share one entry.
func summaryCacheKey(q RequestQuery) string {
	return strings.Join([]string{
		strings.TrimSpace(q.Search), strings.TrimSpace(q.Model), strings.TrimSpace(q.Provider),
		strings.TrimSpace(q.Scenario), strings.TrimSpace(q.Channel), q.CostSource,
		timeArg(q.Start), timeArg(q.End), boolArg(q.Success), boolArg(q.Streaming),
		strconv.FormatInt(q.MinTokens, 10),
	}, "\x1f")
}

func timeArg(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func boolArg(b *bool) string {
	switch {
	case b == nil:
		return ""
	case *b:
		return "1"
	default:
		return "0"
	}
}

// historyRevision reads the transactional change counter in constant time.
// Unlike a row-count fingerprint it covers UPDATE, replacement and rowid reuse,
// including writes committed by a separate costs-reconcile process.
//
// It hangs off Database because every cached aggregate is validated by it, not
// only the history summary.
func (d *Database) historyRevision(ctx context.Context) (string, error) {
	var revision int64
	if err := d.DB().QueryRowContext(ctx, "SELECT revision FROM history_revision WHERE id = 1").Scan(&revision); err != nil {
		return "", err
	}
	return strconv.FormatInt(revision, 10), nil
}

func (r *Requests) historyRevision(ctx context.Context) (string, error) {
	return r.db.historyRevision(ctx)
}

// Summary aggregates the exact same population as Query, without pagination.
// It uses one scan and caches until any committed request-table change.
//
// This replaced five separate GROUP BY queries - one per dimension plus a total
// - each of which scanned the whole table. The scan, not the aggregation, is
// what costs: modernc.org/sqlite is a pure-Go SQLite, and on a 60k-row history
// a full scan measures around 100ms through this driver against roughly 6ms for
// the same scan through the C CLI. Five of them dominated the history tab's
// load, because the dashboard fetches this endpoint in parallel with the page
// query and waits for the slower of the two.
//
// Grouping by all four dimensions at once multiplies the number of groups - a
// row contributes to a model bucket, a platform bucket, a scenario bucket and a
// day bucket - but the scan happens once. Measured on a production history at
// roughly 2.3x faster end to end, and verified field for field against the five
// queries it replaces: every aggregate of every group matched, so the wire
// response is unchanged.
func (r *Requests) Summary(ctx context.Context, q RequestQuery) (*RequestSummary, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := r.db.lockAggregate(ctx); err != nil {
		return nil, err
	}
	defer func() { <-r.db.aggregateLoad }()

	revision, err := r.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	key := summaryCacheKey(q)
	if cached, ok := r.db.cachedSummary(key, revision); ok {
		return cached, nil
	}

	useRollup := false
	if summaryUnfiltered(q) {
		// The rollup answers this query once it describes the current
		// revision. A writer outside Requests.Insert (a CLI import, a cost
		// reconcile, a test's raw SQL) advances the revision without touching
		// the rollup, so the marker no longer matches and the table is
		// rebuilt here, once, under the aggregate gate every other caller is
		// already waiting behind.
		//
		// The rebuild gets its own budget rather than the caller's 10s: on a
		// loaded host the full scan can take longer than one poll, and a
		// rebuild killed by the caller's deadline rolls back and leaves the
		// marker stale - every following poll would retry the whole scan. If
		// the rebuild still cannot finish, this request answers from the
		// direct scan instead of failing; the next poll tries again.
		rebuildCtx, cancelRebuild := context.WithTimeout(context.WithoutCancel(ctx), rollupRebuildBudget)
		err := r.ensureRollup(rebuildCtx, revision)
		cancelRebuild()
		useRollup = err == nil
	}

	summary, err := r.summarize(ctx, q, useRollup)
	if err != nil {
		return nil, err
	}
	r.db.storeSummary(key, revision, summary)
	return summary, nil
}

// rollupRebuildBudget bounds one full rollup rebuild. It exceeds the Summary
// call's own 10s because the rebuild is shared cache repair, not this
// request's work: measured 8-11s on a 121k-row production history at load 40.
const rollupRebuildBudget = 60 * time.Second

// ensureRollup rebuilds requests_summary_rollup from the request rows when its
// revision marker does not match the table's current revision. The rebuild is
// one grouped INSERT ... SELECT - the same query summarize used to run - and
// rewrites every bucket, so a stale or half-written table is repaired rather
// than patched.
func (r *Requests) ensureRollup(ctx context.Context, revision string) error {
	marker, ok, err := r.db.rollupMarker(ctx)
	if err != nil {
		return err
	}
	if ok && marker == revision {
		return nil
	}
	// One transaction: a reader never sees the table emptied between the
	// DELETE and the INSERT, and a crash leaves the old rollup and its marker
	// intact for the next attempt rather than an empty table with a fresh
	// marker claiming it is current.
	tx, err := r.db.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM requests_summary_rollup`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO requests_summary_rollup (model, provider, scenario, day, requests, successes, success_rows,
			input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, total_tokens, cost_usd, cost_rows,
			fallbacks, latency_sum, latency_count, tp_tokens, tp_duration,
			content_tokens, content_duration, content_samples,
			generation_tokens, generation_duration, generation_samples)
		SELECT r.model, COALESCE(r.provider, ''), `+scenarioDimension+`, DATE(r.start_time),
		       COUNT(*),
		       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND r.success = 1 THEN 1 ELSE 0 END), 0),
		       COUNT(CASE WHEN `+observedOutcome+` AND r.success IN (0, 1) THEN 1 END),
		       COALESCE(SUM(COALESCE(r.input_tokens, 0)), 0),
		       COALESCE(SUM(COALESCE(r.output_tokens, 0)), 0),
		       COALESCE(SUM(COALESCE(r.cache_read_tokens, 0)), 0),
		       COALESCE(SUM(COALESCE(r.cache_creation_tokens, 0)), 0),
		       COALESCE(SUM(COALESCE(r.input_tokens, 0) + COALESCE(r.output_tokens, 0) +
		                    COALESCE(r.cache_read_tokens, 0) + COALESCE(r.cache_creation_tokens, 0)), 0),
		       COALESCE(SUM(r.cost_usd), 0), COUNT(r.cost_usd),
		       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND r.success IN (0, 1)
		                         THEN COALESCE(r.candidate_position, r.attempt, 1) > 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN `+measuredLatencyRollup+` THEN r.duration_ms ELSE 0 END), 0),
		       COUNT(CASE WHEN `+measuredLatencyRollup+` THEN 1 END),
		       COALESCE(SUM(CASE WHEN `+measuredThroughput+` THEN r.output_tokens ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN `+measuredThroughput+` THEN r.duration_ms ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN `+measuredContentThroughput+` THEN r.output_tokens ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN `+measuredContentThroughput+` THEN r.message_end_ms - r.first_content_ms ELSE 0 END), 0),
		       COUNT(CASE WHEN `+measuredContentThroughput+` THEN 1 END),
		       COALESCE(SUM(CASE WHEN `+measuredGenerationThroughput+` THEN generation_output_tokens ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN `+measuredGenerationThroughput+` THEN generation_duration_ms ELSE 0 END), 0),
		       COUNT(CASE WHEN `+measuredGenerationThroughput+` THEN 1 END)
		FROM requests r
		GROUP BY 1, 2, 3, 4`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO schema_info (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, summaryRollupMarkerKey, revision); err != nil {
		return err
	}
	return tx.Commit()
}

// summaryUnfiltered reports whether q narrows nothing, so the rollup answers
// it exactly. Every filter requestWhere understands must be checked here: a
// filter this misses would read the whole-history rollup and return
// unfiltered numbers under a filtered heading.
func summaryUnfiltered(q RequestQuery) bool {
	return strings.TrimSpace(q.Search) == "" &&
		strings.TrimSpace(q.Model) == "" &&
		strings.TrimSpace(q.Provider) == "" &&
		strings.TrimSpace(q.Scenario) == "" &&
		strings.TrimSpace(q.Channel) == "" &&
		q.CostSource == "" &&
		q.Start == nil && q.End == nil &&
		q.Success == nil && q.Streaming == nil &&
		q.MinTokens == 0
}

func (r *Requests) summarize(ctx context.Context, q RequestQuery, useRollup bool) (*RequestSummary, error) {
	var rows *sql.Rows
	var err error
	if useRollup {
		// The rollup holds one row per (model, provider, scenario, day)
		// bucket with the sums summarize needs, so the whole-history summary
		// is a ~174-row read instead of a GROUP BY over every request row.
		// The EXISTS probe keeps the read honest: with the request table
		// missing (a schema mid-migration) the query fails like the direct
		// scan would rather than serving a rollup that describes no rows.
		rows, err = r.db.DB().QueryContext(ctx, `
			SELECT model, provider, scenario, day,
			       requests, successes, success_rows,
			       input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens,
			       total_tokens, cost_usd, cost_rows
			FROM requests_summary_rollup
			WHERE requests > 0
			  AND EXISTS (SELECT 1 FROM requests)
			ORDER BY model, provider, scenario, day`)
	} else {
		where, args := requestWhere(q)
		rows, err = r.db.DB().QueryContext(ctx, `
			SELECT model, COALESCE(provider, ''), `+scenarioDimension+`, DATE(start_time),
			       COUNT(*),
			       COALESCE(SUM(CASE WHEN `+observedOutcome+` AND success = 1 THEN 1 ELSE 0 END), 0),
			       COUNT(CASE WHEN `+observedOutcome+` AND success IN (0, 1) THEN 1 END),
			       COALESCE(SUM(COALESCE(input_tokens, 0)), 0),
			       COALESCE(SUM(COALESCE(output_tokens, 0)), 0),
			       COALESCE(SUM(COALESCE(cache_read_tokens, 0)), 0),
			       COALESCE(SUM(COALESCE(cache_creation_tokens, 0)), 0),
			       COALESCE(SUM(COALESCE(input_tokens, 0) + COALESCE(output_tokens, 0) +
			                    COALESCE(cache_read_tokens, 0) + COALESCE(cache_creation_tokens, 0)), 0),
			       COALESCE(SUM(cost_usd), 0), COUNT(cost_usd)
			FROM requests`+where+`
			GROUP BY 1, 2, 3, 4`, args...)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return foldSummaryRows(rows)
}

// foldSummaryRows turns the per-(model, provider, scenario, day) bucket rows -
// from either the direct GROUP BY or the rollup table, which have the same 14
// columns - into the RequestSummary the wire returns. Both sources must fold
// identically, so the fold lives here rather than twice.
func foldSummaryRows(rows *sql.Rows) (*RequestSummary, error) {
	models := map[modelGroup]*requestBucket{}
	providers := map[string]*requestBucket{}
	scenarios := map[string]*requestBucket{}
	days := map[string]*requestBucket{}
	var total requestBucket
	bucketFor := func(m map[string]*requestBucket, key string) *requestBucket {
		if current, ok := m[key]; ok {
			return current
		}
		created := &requestBucket{}
		m[key] = created
		return created
	}

	for rows.Next() {
		var group modelGroup
		var scenario, day string
		var b requestBucket
		if err := rows.Scan(&group.model, &group.provider, &scenario, &day,
			&b.requests, &b.successes, &b.successRows,
			&b.input, &b.output, &b.cacheRead, &b.cacheCreation, &b.tokens,
			&b.cost, &b.costRows); err != nil {
			return nil, err
		}
		total.add(b)
		if current, ok := models[group]; ok {
			current.add(b)
		} else {
			created := b
			models[group] = &created
		}
		bucketFor(providers, group.provider).add(b)
		bucketFor(scenarios, scenario).add(b)
		bucketFor(days, day).add(b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := &RequestSummary{
		TotalRequests:       total.requests,
		SuccessRows:         total.successRows,
		TotalTokens:         total.tokens,
		InputTokens:         total.input,
		OutputTokens:        total.output,
		CacheReadTokens:     total.cacheRead,
		CacheCreationTokens: total.cacheCreation,
		CostUSD:             total.cost,
		CostRows:            total.costRows,
	}
	if out.SuccessRows > 0 {
		out.SuccessRate = float64(total.successes) / float64(out.SuccessRows)
	}
	out.UnknownCostRequests = out.TotalRequests - out.CostRows

	// The orderings reproduce the ORDER BY each query used to carry: the ranked
	// dimensions by volume then name, the trend by date.
	modelKeys := make([]modelGroup, 0, len(models))
	for key := range models {
		modelKeys = append(modelKeys, key)
	}
	sort.Slice(modelKeys, func(i, j int) bool {
		left, right := models[modelKeys[i]], models[modelKeys[j]]
		if left.requests != right.requests {
			return left.requests > right.requests
		}
		if modelKeys[i].model != modelKeys[j].model {
			return modelKeys[i].model < modelKeys[j].model
		}
		return modelKeys[i].provider < modelKeys[j].provider
	})
	for _, key := range modelKeys {
		b := models[key]
		out.Models = append(out.Models, RequestBreakdown{
			Name: key.model, Provider: key.provider, Requests: b.requests, Tokens: b.tokens,
			CostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}
	for _, spec := range []struct {
		buckets map[string]*requestBucket
		into    *[]RequestBreakdown
	}{
		{providers, &out.Providers}, {scenarios, &out.Scenarios},
	} {
		keys := make([]string, 0, len(spec.buckets))
		for key := range spec.buckets {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool {
			left, right := spec.buckets[keys[i]], spec.buckets[keys[j]]
			if left.requests != right.requests {
				return left.requests > right.requests
			}
			return keys[i] < keys[j]
		})
		for _, key := range keys {
			b := spec.buckets[key]
			*spec.into = append(*spec.into, RequestBreakdown{
				Name: key, Requests: b.requests, Tokens: b.tokens,
				CostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
			})
		}
	}
	daysList := make([]string, 0, len(days))
	for day := range days {
		daysList = append(daysList, day)
	}
	sort.Strings(daysList)
	for _, day := range daysList {
		b := days[day]
		out.Trend = append(out.Trend, RequestTrend{
			Date: day, Requests: b.requests, Tokens: b.tokens,
			CostUSD: b.cost, UnknownCostRequests: b.requests - b.costRows,
		})
	}
	return out, nil
}

// Query returns one server-side filtered history page and the matching total.
func (r *Requests) Query(ctx context.Context, q RequestQuery) ([]history.RequestRecord, int64, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize <= 0 || q.PageSize > 1000 {
		q.PageSize = 50
	}
	offset := (q.Page - 1) * q.PageSize
	where, args := requestWhere(q)

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var total int64
	if err := r.db.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM requests`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectArgs := append(append([]any{}, args...), q.PageSize, offset)
	rows, err := r.db.DB().QueryContext(ctx, historySelectSQL+where+`
		ORDER BY `+requestOrderBy(q)+`
		LIMIT ? OFFSET ?
	`, selectArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	records, err := scanRequests(rows)
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

const historySelectSQL = `
		SELECT id, COALESCE(request_id, ''), model, requested_model, provider, scenario, start_time, duration_ms,
		       input_tokens, output_tokens, cache_read_tokens, cache_creation_tokens, reasoning_tokens,
		       cost_usd, cost_source, details_known, ` + observedOutcome + `, streaming, success, error_msg, attempt,
		       peak_multiplier, upstream_channel, upstream_model, response_model, first_byte_ms, reasoning_effort,
		       key_hint, first_event_ms, first_content_ms, message_end_ms,
		       generation_first_output_ms, generation_duration_ms, generation_output_tokens, candidate_position
		FROM requests`

func requestOrderBy(q RequestQuery) string {
	order := "DESC"
	if strings.EqualFold(q.SortOrder, "asc") {
		order = "ASC"
	}
	sortColumn := requestSortColumn(q.SortBy)
	orderBy := sortColumn + " " + order
	if sortColumn != "julianday(start_time)" {
		orderBy += ", julianday(start_time) DESC"
	}
	return orderBy + ", id ASC"
}

// ExportHistory walks every row matching q in the same order Query returns
// pages in, calling fn for each; fn returning false ends the walk early.
//
// It is one statement iterated row by row: a single consistent snapshot (no
// row is seen twice or skipped), no re-reading what was already emitted (the
// page walk paid LIMIT/OFFSET's O(n^2) and a 10-second budget per page), and
// no result held in memory. The first row is decoded before fn is called, so
// a query that fails on its first row (a missing table, bad SQL) returns an
// error to the caller rather than looking like an empty result. Query cannot
// stream the same way: it also needs a COUNT(*) and the database has a single
// connection, so counting while rows are open would wait for the walk to
// finish. The caller's ctx carries into the statement.
func (r *Requests) ExportHistory(ctx context.Context, q RequestQuery, fn func(history.RequestRecord) bool) error {
	where, args := requestWhere(q)
	rows, err := r.db.DB().QueryContext(ctx, historySelectSQL+where+`
		ORDER BY `+requestOrderBy(q), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return rows.Err()
	}
	for {
		rec, err := scanRequestRow(rows)
		if err != nil {
			return err
		}
		if !fn(rec) {
			return nil
		}
		// Checked per row: the driver only notices a cancelled context on the
		// next statement call, so a walk interrupted by a disconnected client
		// would otherwise keep feeding rows until the result is exhausted.
		if err := ctx.Err(); err != nil {
			return err
		}
		if !rows.Next() {
			return rows.Err()
		}
	}
}

// ObservedChannels lists the upstream channels this history actually recorded,
// most-used first.
//
// It reads the recorded values rather than the gateway's advertised candidate
// list. Those answer different questions: the catalogue says which channels
// exist, and this says which ones served traffic here. Only the second is a
// usable filter - offering a channel that never served a request produces an
// empty page, which reads as a broken filter rather than an unused channel.
//
// provider narrows the list to one platform's rows. It is empty for "every
// platform", which is the same population the history filter sees when no
// platform is selected.
func (r *Requests) ObservedChannels(ctx context.Context, provider string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// The answer changes only when the request table changes, which is exactly
	// what the revision counter reports. One counter read replaces a full scan
	// on every poll.
	revision, err := r.historyRevision(ctx)
	if err != nil {
		return nil, err
	}
	scope := strings.TrimSpace(provider)
	if cached, ok := r.db.cachedChannels(scope, revision); ok {
		return cached, nil
	}

	query := `SELECT upstream_channel FROM requests WHERE upstream_channel IS NOT NULL`
	var args []any
	if scope != "" {
		query += ` AND provider = ?`
		args = append(args, scope)
	}
	query += ` GROUP BY upstream_channel ORDER BY COUNT(*) DESC, upstream_channel`

	rows, err := r.db.DB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	channels := []string{}
	for rows.Next() {
		var channel string
		if err := rows.Scan(&channel); err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	r.db.storeChannels(scope, revision, channels)
	return channels, nil
}

func requestWhere(q RequestQuery) (string, []any) {
	var clauses []string
	var args []any

	if search := strings.TrimSpace(q.Search); search != "" {
		term := "%" + strings.ToLower(search) + "%"
		// LIKE is case-insensitive for ASCII on its own, so wrapping every
		// column in LOWER() bought nothing and cost roughly half the search
		// time - the function call defeats the comparison's own fast path. The
		// columns hold ASCII model, provider and scenario names and generated
		// UUIDs; there is no non-ASCII text here for LOWER to fold. Verified
		// row for row on a production history: the two forms agree on every
		// row, and a mixed-case term returns the same count.
		//
		// requested_model is searched: "find the requests where the client
		// asked for opus" is the question this column exists to answer, and
		// without it here the term would only ever match the served model.
		//
		// error_msg stays searched even though it is empty on this instance:
		// only the non-streaming failure path fills it, and a history with no
		// such failure yet is not a history that never has one. Dropping the
		// column would make "search the error text" silently match nothing.
		//
		// key_hint is the masked credential label the row displays (last four
		// characters), so searching it answers "which requests did this key
		// carry" - the only handle the UI exposes for a key.
		clauses = append(clauses, `(id LIKE ? OR COALESCE(request_id, '') LIKE ? OR model LIKE ? OR COALESCE(requested_model, '') LIKE ? OR COALESCE(provider, '') LIKE ? OR COALESCE(scenario, '') LIKE ? OR COALESCE(error_msg, '') LIKE ? OR response_model LIKE ? OR upstream_model LIKE ? OR upstream_channel LIKE ? OR COALESCE(key_hint, '') LIKE ?)`)
		args = append(args, term, term, term, term, term, term, term, term, term, term, term)
	}
	for _, filter := range []struct {
		column string
		value  string
	}{
		{"model", q.Model},
		{"provider", q.Provider},
		{"scenario", q.Scenario},
		{"upstream_channel", q.Channel},
	} {
		if value := strings.TrimSpace(filter.value); value != "" {
			clauses = append(clauses, filter.column+" = ?")
			args = append(args, value)
		}
	}
	if q.CostSource == CostSourceProvider || q.CostSource == CostSourceEstimated {
		clauses = append(clauses, "cost_source = ?")
		args = append(args, q.CostSource)
	}
	if q.Start != nil {
		clauses = append(clauses, "julianday(start_time) >= julianday(?)")
		args = append(args, q.Start.UTC().Format(time.RFC3339Nano))
	}
	if q.End != nil {
		clauses = append(clauses, "julianday(start_time) < julianday(?)")
		args = append(args, q.End.UTC().Format(time.RFC3339Nano))
	}
	if q.Success != nil {
		clauses = append(clauses, observedOutcome+" AND success = ?")
		args = append(args, boolToInt(*q.Success))
	}
	if q.Streaming != nil {
		clauses = append(clauses, observedOutcome+" AND streaming = ?")
		args = append(args, boolToInt(*q.Streaming))
	}
	if q.MinTokens > 0 {
		// The same four-part sum the Tokens column displays and total_tokens
		// sorts by, so the floor and the column can never disagree.
		clauses = append(clauses, "("+totalTokensSQL+") >= ?")
		args = append(args, q.MinTokens)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func requestSortColumn(field string) string {
	switch field {
	case "model":
		return "LOWER(COALESCE(NULLIF(response_model, ''), NULLIF(upstream_model, ''), model))"
	case "provider":
		return "LOWER(COALESCE(provider, ''))"
	case "scenario":
		return "LOWER(COALESCE(scenario, ''))"
	case "total_tokens":
		// The column the history table labels "Tokens" shows the four-part sum,
		// output included. Sorting it by prompt_tokens - the three-part input
		// figure - made the header and the cell disagree: a row with a small
		// prompt and a large answer displayed a big total and sorted near the
		// bottom. The column is sorted by what it displays.
		return totalTokensSQL
	case "prompt_tokens":
		return "COALESCE(input_tokens, 0) + COALESCE(cache_read_tokens, 0) + COALESCE(cache_creation_tokens, 0)"
	case "output_tokens":
		return "COALESCE(output_tokens, 0)"
	case "cost_usd":
		return "COALESCE(cost_usd, 0)"
	case "reasoning_effort":
		// Pin missing observations last independently of the value direction.
		return "(CASE WHEN COALESCE(reasoning_effort, '') = '' THEN 1 ELSE 0 END) ASC, LOWER(reasoning_effort)"
	case "first_byte_ms":
		return "(CASE WHEN first_byte_ms IS NULL THEN 1 ELSE 0 END) ASC, first_byte_ms"
	case "duration_ms":
		return "COALESCE(duration_ms, 0)"
	case "generation_tokens_per_second":
		return "(CASE WHEN " + measuredGenerationThroughput + " THEN 0 ELSE 1 END) ASC, " +
			"CASE WHEN " + measuredGenerationThroughput + " THEN generation_output_tokens * 1000.0 / generation_duration_ms ELSE NULL END"
	case "tokens_per_second":
		// Preserve the legacy API's whole-request average ordering; the visible
		// Tok/s column now uses generation_tokens_per_second above.
		const measurable = "details_known = 1 AND success = 1 " +
			"AND COALESCE(output_tokens, 0) > 0 AND COALESCE(duration_ms, 0) > 0"
		// Unknowns stay last in both directions; REAL division preserves fractions.
		return "(CASE WHEN " + measurable + " THEN 0 ELSE 1 END) ASC, " +
			"CASE WHEN " + measurable +
			" THEN CAST(COALESCE(output_tokens, 0) AS REAL) / (COALESCE(duration_ms, 0) / 1000.0) " +
			"ELSE NULL END"
	case "success":
		return "COALESCE(success, 0)"
	case "streaming":
		return "COALESCE(streaming, 0)"
	default:
		return "julianday(start_time)"
	}
}

func scanRequests(rows *sql.Rows) ([]history.RequestRecord, error) {
	var records []history.RequestRecord
	for rows.Next() {
		var rec history.RequestRecord
		var startTimeStr string
		// Imported official rows carry NULL streaming/success/details_known;
		// scan them as nullable booleans instead of failing on NULL.
		var detailsKnown, streaming, success sql.NullInt64

		var requestID sql.NullString
		var attempt, candidatePosition sql.NullInt64
		var costUSD sql.NullFloat64
		var costSource sql.NullString
		var errorMsg sql.NullString
		var provider, scenario, requestedModel sql.NullString
		var upstreamChannel, upstreamModel, responseModel sql.NullString
		var firstByteMS sql.NullInt64
		var generationStart, generationDuration, generationOutput sql.NullInt64
		var reasoningEffort, keyHint sql.NullString
		var peakMul float64
		err := rows.Scan(
			&rec.ID,
			&requestID,
			&rec.Model,
			&requestedModel,
			&provider,
			&scenario,
			&startTimeStr,
			&rec.Duration,
			&rec.InputTokens,
			&rec.OutputTokens,
			&rec.CacheReadTokens,
			&rec.CacheCreationTokens,
			&rec.ReasoningTokens,
			&costUSD,
			&costSource,
			&detailsKnown,
			&rec.OutcomeKnown,
			&streaming,
			&success,
			&errorMsg,
			&attempt,
			&peakMul,
			&upstreamChannel,
			&upstreamModel,
			&responseModel,
			&firstByteMS,
			&reasoningEffort,
			&keyHint,
			&rec.FirstEventMs,
			&rec.FirstContentMs,
			&rec.MessageEndMs,
			&generationStart, &generationDuration, &generationOutput,
			&candidatePosition,
		)
		if err != nil {
			return nil, err
		}
		rec.Provider = provider.String
		rec.Scenario = scenario.String
		rec.RequestedModel = requestedModel.String
		rec.UpstreamChannel = upstreamChannel.String
		rec.UpstreamModel = upstreamModel.String
		rec.ResponseModel = responseModel.String
		rec.FirstByte = time.Duration(firstByteMS.Int64) * time.Millisecond
		rec.RequestID = requestID.String
		rec.ReasoningEffort = reasoningEffort.String
		rec.KeyHint = keyHint.String
		rec.PeakMultiplier = peakMul
		rec.CandidatePosition = int(candidatePosition.Int64)
		if attempt.Valid {
			rec.Attempt = int(attempt.Int64)
		} else {
			rec.Attempt = 1
		}
		if costUSD.Valid {
			rec.CostUSD = costUSD.Float64
			rec.CostKnown = true
			if costSource.Valid {
				rec.CostSource = costSource.String
			} else {
				rec.CostSource = CostSourceEstimated
			}
		}
		if errorMsg.Valid {
			rec.ErrorMsg = errorMsg.String
		}

		rec.StartTime, _ = time.Parse(time.RFC3339Nano, startTimeStr)
		rec.StartTime = rec.StartTime.UTC()
		rec.Streaming = streaming.Valid && streaming.Int64 == 1
		rec.Success = success.Valid && success.Int64 == 1
		rec.DetailsKnown = detailsKnown.Valid && detailsKnown.Int64 == 1 &&
			success.Valid && (success.Int64 == 0 || success.Int64 == 1)
		rec.OutcomeKnown = rec.OutcomeKnown && success.Valid && (success.Int64 == 0 || success.Int64 == 1)
		rec.Duration = time.Duration(rec.Duration) * time.Millisecond
		// The sample is returned verbatim (its zero-length and short forms
		// are still stored data; TokensPerSecond withholds the rate for them).
		// scanRequestRow treats the same columns the same way.
		if generationStart.Valid || generationDuration.Valid || generationOutput.Valid {
			rec.GenerationSample = &metrics.GenerationSample{FirstOutputMs: generationStart.Int64, DurationMs: generationDuration.Int64, OutputTokens: generationOutput.Int64}
		}

		records = append(records, rec)
	}

	return records, rows.Err()
}

// scanRequestRow scans one record row in the column order historySelectSQL
// declares.
func scanRequestRow(rows *sql.Rows) (history.RequestRecord, error) {
	var rec history.RequestRecord
	var startTimeStr string
	// Imported official rows carry NULL streaming/success/details_known;
	// scan them as nullable booleans instead of failing on NULL.
	var detailsKnown, streaming, success sql.NullInt64

	var requestID sql.NullString
	var attempt, candidatePosition sql.NullInt64
	var costUSD sql.NullFloat64
	var costSource sql.NullString
	var errorMsg sql.NullString
	var provider, scenario, requestedModel sql.NullString
	var upstreamChannel, upstreamModel, responseModel sql.NullString
	var firstByteMS sql.NullInt64
	var generationStart, generationDuration, generationOutput sql.NullInt64
	var reasoningEffort, keyHint sql.NullString
	var peakMul float64
	dest := make([]any, 0, 35)
	dest = append(dest,
		&rec.ID,
		&requestID,
		&rec.Model,
		&requestedModel,
		&provider,
		&scenario,
		&startTimeStr,
		&rec.Duration,
		&rec.InputTokens,
		&rec.OutputTokens,
		&rec.CacheReadTokens,
		&rec.CacheCreationTokens,
		&rec.ReasoningTokens,
		&costUSD,
		&costSource,
		&detailsKnown,
		&rec.OutcomeKnown,
		&streaming,
		&success,
		&errorMsg,
		&attempt,
		&peakMul,
		&upstreamChannel,
		&upstreamModel,
		&responseModel,
		&firstByteMS,
		&reasoningEffort,
		&keyHint,
		&rec.FirstEventMs,
		&rec.FirstContentMs,
		&rec.MessageEndMs,
		&generationStart, &generationDuration, &generationOutput,
		&candidatePosition,
	)
	if err := rows.Scan(dest...); err != nil {
		return rec, err
	}
	rec.Provider = provider.String
	rec.Scenario = scenario.String
	rec.RequestedModel = requestedModel.String
	rec.UpstreamChannel = upstreamChannel.String
	rec.UpstreamModel = upstreamModel.String
	rec.ResponseModel = responseModel.String
	rec.FirstByte = time.Duration(firstByteMS.Int64) * time.Millisecond
	rec.RequestID = requestID.String
	rec.ReasoningEffort = reasoningEffort.String
	rec.KeyHint = keyHint.String
	rec.PeakMultiplier = peakMul
	rec.CandidatePosition = int(candidatePosition.Int64)
	if attempt.Valid {
		rec.Attempt = int(attempt.Int64)
	} else {
		rec.Attempt = 1
	}
	if costUSD.Valid {
		rec.CostUSD = costUSD.Float64
		rec.CostKnown = true
		if costSource.Valid {
			rec.CostSource = costSource.String
		} else {
			rec.CostSource = CostSourceEstimated
		}
	}
	if errorMsg.Valid {
		rec.ErrorMsg = errorMsg.String
	}

	rec.StartTime, _ = time.Parse(time.RFC3339Nano, startTimeStr)
	rec.StartTime = rec.StartTime.UTC()
	rec.Streaming = streaming.Valid && streaming.Int64 == 1
	rec.Success = success.Valid && success.Int64 == 1
	rec.DetailsKnown = detailsKnown.Valid && detailsKnown.Int64 == 1 &&
		success.Valid && (success.Int64 == 0 || success.Int64 == 1)
	rec.OutcomeKnown = rec.OutcomeKnown && success.Valid && (success.Int64 == 0 || success.Int64 == 1)
	rec.Duration = time.Duration(rec.Duration) * time.Millisecond
	// 26 production rows written on 2026-10-25 to 2026-11-20 carry
	// generation_duration_ms = 0 (from before Insert refused zero-length
	// spans). Failing the read for them took the whole query down: every
	// /api/history page and CSV export that touched one returned 500. A
	// stored sample is data, not a contract to enforce on the way out: keep
	// it whenever any of the columns is present, and let the derived rate
	// columns apply their own validity rules (GenerationTokensPerSecond
	// returns nil for a zero span).
	if generationStart.Valid || generationDuration.Valid || generationOutput.Valid {
		rec.GenerationSample = &metrics.GenerationSample{FirstOutputMs: generationStart.Int64, DurationMs: generationDuration.Int64, OutputTokens: generationOutput.Int64}
	}
	return rec, nil
}

func (r *Requests) costForRecord(ctx context.Context, rec history.RequestRecord) (sql.NullFloat64, string, error) {
	// A row whose usage was never observed has no cost: pricing zero tokens
	// yields zero, and a stored 0 is indistinguishable from a genuinely free
	// request. NULL is the honest answer, and it is what makes the row land in
	// the unknown-cost bucket rather than in every total that sums cost.
	if rec.UsageUnobserved {
		return sql.NullFloat64{}, "", nil
	}
	if rec.CostKnown || rec.CostUSD != 0 {
		source := rec.CostSource
		if source != CostSourceProvider {
			source = CostSourceEstimated
		}
		return sql.NullFloat64{Float64: rec.CostUSD, Valid: true}, source, nil
	}
	provider := rec.Provider
	if provider == "" {
		provider = "opencode-go"
	}
	var modelsInputPerM, modelsOutputPerM sql.NullFloat64
	var tiersJSON sql.NullString
	err := r.db.DB().QueryRowContext(ctx, `
		SELECT cost_input_per_m, cost_output_per_m, cost_tiers
		FROM models
		WHERE provider = ? AND name = ?
	`, provider, modelNameForPricing(provider, rec.Model)).Scan(&modelsInputPerM, &modelsOutputPerM, &tiersJSON)
	if err != nil && err != sql.ErrNoRows {
		return sql.NullFloat64{}, "", err
	}
	reqTime := rec.StartTime
	if reqTime.IsZero() {
		reqTime = time.Now()
	}
	cost, known := costForProviderTokensAt(rec.Provider, rec.Model,
		int64(rec.InputTokens),
		int64(rec.OutputTokens),
		int64(rec.CacheReadTokens),
		int64(rec.CacheCreationTokens),
		modelsInputPerM,
		modelsOutputPerM,
		reqTime, decodeTiers(tiersJSON))
	if !known {
		return sql.NullFloat64{}, "", nil
	}
	return sql.NullFloat64{Float64: cost, Valid: true}, CostSourceEstimated, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// peakMultiplierForRecord returns the billing multiplier to persist for a
// record: the caller-set value when present, else computed from start time.
// Which platforms peak-price which models is history.ProviderPeakMultiplier's
// decision alone - a second provider gate here would silently disagree with it
// as soon as another platform adopts peak pricing.
func peakMultiplierForRecord(rec history.RequestRecord) float64 {
	if rec.PeakMultiplier > 0 {
		return rec.PeakMultiplier
	}
	return history.ProviderPeakMultiplier(rec.Provider, rec.Model, rec.StartTime)
}
