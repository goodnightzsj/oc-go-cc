package storage

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
)

// Latency provides methods for recording and querying latency samples.
type Latency struct {
	db       *Database
	provider string
}

// NewLatency creates a new Latency repository backed by the given database.
func NewLatency(db *Database) *Latency {
	return &Latency{db: db}
}

// ForProvider leaves the shared repository unchanged while scoping both samples
// and outcome counts to the same provider. Empty preserves the all-provider view.
func (l *Latency) ForProvider(provider string) *Latency {
	return &Latency{db: l.db, provider: provider}
}

// ModelLatencyStats holds latency percentiles and counts for one provider/model.
//
// The JSON tags matter: /api/analytics/latency serialises this type straight to
// the dashboard, so the field names below are the wire contract. Durations are
// exposed as whole milliseconds (via MarshalJSON) rather than Go's native
// nanoseconds, because that is the unit the UI labels and renders.
type ModelLatencyStats struct {
	Provider string        `json:"provider"`
	Model    string        `json:"model"`
	Count    int64         `json:"count"`
	Avg      time.Duration `json:"-"`
	P50      time.Duration `json:"-"`
	P90      time.Duration `json:"-"`
	P95      time.Duration `json:"-"`
	P99      time.Duration `json:"-"`
	Min      time.Duration `json:"-"`
	Max      time.Duration `json:"-"`
}

// MarshalJSON emits millisecond fields so the dashboard reads plain numbers in
// the unit it displays, instead of raw nanosecond durations.
func (s ModelLatencyStats) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Count    int64  `json:"count"`
		AvgMs    int64  `json:"avg_ms"`
		P50Ms    int64  `json:"p50_ms"`
		P90Ms    int64  `json:"p90_ms"`
		P95Ms    int64  `json:"p95_ms"`
		P99Ms    int64  `json:"p99_ms"`
		MinMs    int64  `json:"min_ms"`
		MaxMs    int64  `json:"max_ms"`
	}{
		Provider: s.Provider,
		Model:    s.Model,
		Count:    s.Count,
		AvgMs:    s.Avg.Milliseconds(),
		P50Ms:    s.P50.Milliseconds(),
		P90Ms:    s.P90.Milliseconds(),
		P95Ms:    s.P95.Milliseconds(),
		P99Ms:    s.P99.Milliseconds(),
		MinMs:    s.Min.Milliseconds(),
		MaxMs:    s.Max.Milliseconds(),
	})
}

// maxSamplesPerModel bounds how many request rows GetStats pulls per provider/model.
// Percentiles over the most recent 20k samples are representative, and this
// keeps a long-running proxy from loading millions of rows into memory.
const maxSamplesPerModel = 20000

// LatencySnapshot is everything the performance panels need: the per-model
// percentile table and the outcome counts.
//
// The scan is what costs (modernc.org/sqlite reads this table roughly 15x
// slower than the C library does), so the result is cached against the request
// table's revision and normally costs one counter read.
type LatencySnapshot struct {
	Stats    []ModelLatencyStats
	Success  map[string]int64
	Failures map[string]int64
}

// Snapshot returns the latency table and outcome counts for a window, reusing
// the previous answer while the request table is unchanged.
//
// since is snapped to the minute for the same reason Analytics.Window is: a
// poll that passes `now-24h` produces a new window every three seconds, and an
// unsnapped one therefore never hits the cache it is meant to use.
func (l *Latency) Snapshot(ctx context.Context, since time.Time) (*LatencySnapshot, error) {
	if !since.IsZero() {
		since = since.UTC().Truncate(time.Minute)
	}
	key, ttl := l.snapshotKey(since)
	// A stale TTL entry is served before the aggregate slot is taken: right
	// after a request lands, the dashboard's polls queue behind a cold
	// recompute that the TTL already makes unnecessary.
	if ttl > 0 {
		if cached, ok := l.db.cachedLatencyTTL(key, ttl); ok {
			return cached, nil
		}
	}

	// A TTL range has a last resort the short windows do not: when its
	// recompute fails, the entry the TTL just expired is a better answer than
	// an error. The all-time and long-range tables cannot shrink their scan
	// (83k rows through the pure-Go driver), so they are the ones that can
	// miss their budget under load.
	var stale *LatencySnapshot
	if ttl > 0 {
		stale, _ = l.db.cachedLatencyAny(key)
	}
	fail := func(err error) (*LatencySnapshot, error) {
		if stale != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
			return stale, nil
		}
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := l.db.lockAggregate(ctx); err != nil {
		return fail(err)
	}
	defer func() { <-l.db.aggregateLoad }()

	// Read the revision inside the slot: a concurrent recompute may have
	// stored a fresh entry while this call was waiting for it.
	revision, err := l.db.historyRevision(ctx)
	if err != nil {
		return fail(err)
	}
	if cached, ok := l.db.cachedLatency(key, revision); ok {
		return cached, nil
	}
	if ttl > 0 {
		// Re-check under the slot: the TTL entry may have been stored while
		// this call waited.
		if cached, ok := l.db.cachedLatencyTTL(key, ttl); ok {
			return cached, nil
		}
	}
	// A TTL range's recompute is expensive (seconds). A caller that gives up
	// mid-way - the dashboard's own display deadline - must not discard work
	// that is already inside the budget: the load keeps the deadline but not
	// the caller's cancellation, so it finishes and stores, and the next poll
	// reads the stored snapshot. Short windows keep the caller's cancellation
	// because recomputing them is cheap.
	loadCtx := ctx
	if ttl > 0 {
		loadCtx = context.WithoutCancel(ctx)
	}
	snapshot, err := l.loadSnapshot(loadCtx, since)
	if err != nil {
		return fail(err)
	}
	l.db.storeLatency(key, revision, snapshot)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return snapshot, nil
}

// snapshotKey returns the cache key for a window and the TTL its entry may
// outlive a revision bump for (0 means the entry is revision-checked only).
//
// The all-time snapshot (range=all, zero time) and long ranges (30d, 90d:
// windows starting more than latencyLongRangeMinAge ago) are the expensive
// ones: their percentile table is drawn from tens of thousands of samples
// through the pure-Go driver (5-25s on a loaded host) and one more request
// moves it imperceptibly. Those entries may outlive a revision bump for a
// minute; the dashboard polls them every 3-6s and any request landing used to
// invalidate them. Shorter windows are cheap to recompute and move
// noticeably with each request, so they stay revision-checked.
func (l *Latency) snapshotKey(since time.Time) (string, time.Duration) {
	if since.IsZero() {
		return allTimeKeyPrefix + l.provider, latencyAllTTL
	}
	if time.Since(since) >= latencyLongRangeMinAge {
		return longRangeKeyPrefix + since.UTC().Format(time.RFC3339Nano) + "\x1f" + l.provider, latencyAllTTL
	}
	return since.UTC().Format(time.RFC3339Nano) + "\x1f" + l.provider, 0
}

// latencyAllTTL is how long an all-time or long-range latency snapshot may
// outlive a revision bump. The dashboard polls every 3-6s; a minute of
// staleness on those tables is invisible, and the recompute it avoids is
// seconds.
const latencyAllTTL = time.Minute

// latencyLongRangeMinAge is the window age at which a latency snapshot gets
// the TTL treatment. 14 days puts 30d and 90d (the Performance tab's and the
// overview's long ranges) in it while leaving 1h/24h/7d revision-checked.
const latencyLongRangeMinAge = 14 * 24 * time.Hour

// loadSnapshot answers both performance panels from one scan of the window.
//
// Percentiles come from every real sample: a window function keeps the most
// recent maxSamplesPerModel rows per provider/model (so a chatty platform
// cannot starve another platform's samples for the same model), and these rows
// are what the percentile calculation sorts. The outcome counts are NOT
// capped: they cover every observed row in the window.
//
// The time window is the multi-index OR described in windowClause. That is
// what replaced the unindexed julianday(start_time) predicate every range used
// to pay for (see the measured numbers there); the ORDER BY inside the window
// function keeps julianday(start_time) so the per-model cap ranks rows by
// instant even when an offset spelling is in the window.
func (l *Latency) loadSnapshot(ctx context.Context, since time.Time) (*LatencySnapshot, error) {
	where, args := l.windowClause(since)
	where += " AND success IN (0, 1)"

	type modelKey struct{ provider, model string }
	snapshot := &LatencySnapshot{
		Success:  make(map[string]int64),
		Failures: make(map[string]int64),
	}

	// Outcome counts over the whole observed window: not capped by the
	// per-model latency sample, which would undercount a busy model. The
	// fourth column counts the rows the sample query below would return for
	// that provider/model - a model under maxSamplesPerModel needs no
	// ROW_NUMBER window at all (see the sample query).
	countQuery := `
		SELECT COALESCE(provider, ''), model, success, COUNT(*),
		       SUM(CASE WHEN duration_ms > 0 THEN 1 ELSE 0 END)
		FROM requests
			` + where + `
		GROUP BY COALESCE(provider, ''), model, success
	`
	measured := map[modelKey]int64{}
	needsCap := false
	countRows, err := l.db.DB().QueryContext(ctx, countQuery, args...)
	if err != nil {
		return nil, err
	}
	for countRows.Next() {
		var provider, model string
		var success, count, samples int64
		if err := countRows.Scan(&provider, &model, &success, &count, &samples); err != nil {
			_ = countRows.Close()
			return nil, err
		}
		key := provider + "/" + model
		if success == 1 {
			snapshot.Success[key] = count
		} else {
			snapshot.Failures[key] = count
		}
		measured[modelKey{provider, model}] += samples
		if measured[modelKey{provider, model}] > maxSamplesPerModel {
			needsCap = true
		}
	}
	if err := countRows.Err(); err != nil {
		_ = countRows.Close()
		return nil, err
	}
	if err := countRows.Close(); err != nil {
		return nil, err
	}

	// The samples per provider/model. When every model is under the cap the
	// window function's partition-and-rank is pure overhead: a plain scan of
	// the same rows returns the same set (the cap cannot drop any of them)
	// without sorting the whole window into a temp B-tree. Measured on a
	// 19.8k-row 7-day window: 0.61s with the window function, 0.20s without.
	// A model over the cap (the all-time range on a busy history) keeps the
	// windowed form, which orders by instant and keeps the newest
	// maxSamplesPerModel rows.
	var sampleQuery string
	var sampleArgs []any
	if needsCap {
		sampleQuery = `
			SELECT provider, model, duration_ms
			FROM (
				SELECT COALESCE(provider, '') AS provider, model, duration_ms,
				       ROW_NUMBER() OVER (PARTITION BY COALESCE(provider, ''), model ORDER BY julianday(start_time) DESC) AS rn
				FROM requests
					` + where + `
				  AND duration_ms > 0
			)
			WHERE rn <= ?
			ORDER BY provider, model
		`
		sampleArgs = append(append([]any{}, args...), maxSamplesPerModel)
	} else {
		sampleQuery = `
			SELECT COALESCE(provider, ''), model, duration_ms
			FROM requests
				` + where + `
			  AND duration_ms > 0
		`
		sampleArgs = args
	}
	sampleRows, err := l.db.DB().QueryContext(ctx, sampleQuery, sampleArgs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = sampleRows.Close() }()

	samplesByModel := make(map[modelKey][]int64)
	for sampleRows.Next() {
		var key modelKey
		var latencyMs int64
		if err := sampleRows.Scan(&key.provider, &key.model, &latencyMs); err != nil {
			return nil, err
		}
		samplesByModel[key] = append(samplesByModel[key], latencyMs)
	}
	if err := sampleRows.Err(); err != nil {
		return nil, err
	}

	for key, samples := range samplesByModel {
		stat := calculateStats(key.model, samples)
		stat.Provider = key.provider
		snapshot.Stats = append(snapshot.Stats, stat)
	}
	return snapshot, nil
}

// windowClause builds the shared WHERE fragment: the observed-outcome filter,
// the optional provider scope and the time window.
//
// The time window is a multi-index OR over the two timestamp spellings the
// table holds:
//
//	start_time >= ?                          -- UTC rows, e.g. "2026-12-25T15:30:37.91647067Z"
//	OR (substr(start_time, 20, 1) IN ('+', '-')
//	    AND julianday(start_time) >= julianday(?))   -- legacy/imported rows with "+08:00"
//
// The plain arm reads idx_requests_start_time; the old julianday(start_time) >=
// julianday(?) form could not, so every range scanned the whole table. Text
// order is time order for the UTC spelling across its fractional-second
// lengths ("...:37Z" < "...:37.9Z" because 'Z' sorts after '.'), which makes
// the plain arm exact; "+08:00" is the one spelling where it is not
// ("10:00:00+08:00" is 02:00Z but sorts after "03:00:00Z"), and that spelling
// falls to the julianday arm. Measured on a 121k-row production history: 24h
// 0.55s -> 0.12s, 7d 1.5s -> 0.4-0.7s through sqlite3; EXPLAIN QUERY PLAN shows
// MULTI-INDEX OR over idx_requests_start_time and idx_requests_start_instant.
func (l *Latency) windowClause(since time.Time) (string, []any) {
	where := "WHERE " + observedOutcome
	args := []any{}
	if !since.IsZero() {
		// The plain arm must not admit an offset spelling that happens to sort
		// after the cutoff: the OR's first arm is text comparison, and
		// "10:00:00+08:00" is 02:00Z (before a 02:30Z cutoff) yet sorts after
		// "02:30:00Z". UTC spellings end in Z at position 20, so the arm is
		// gated on exactly that: no sign there means it is the UTC form. The
		// second arm handles every offset row with julianday, so the union of
		// the two is exact regardless of what a row's offset spelling is.
		cutoff := since.UTC().Format(time.RFC3339Nano)
		where += " AND ((substr(start_time, 20, 1) NOT IN ('+', '-') AND start_time >= ?) OR (substr(start_time, 20, 1) IN ('+', '-') AND julianday(start_time) >= julianday(?)))"
		args = append(args, cutoff, cutoff)
	}
	if l.provider != "" {
		where += " AND provider = ?"
		args = append(args, l.provider)
	}
	return where, args
}

// GetStats returns latency statistics for all models with samples recorded after the given time.
func (l *Latency) GetStats(ctx context.Context, since time.Time) ([]ModelLatencyStats, error) {
	snapshot, err := l.Snapshot(ctx, since)
	if err != nil {
		return nil, err
	}
	return snapshot.Stats, nil
}

// GetSuccessCounts returns known request outcomes since the given time, keyed
// by provider + "/" + model. Empty legacy providers retain the leading slash.
// Imported billing rows have unknown outcomes and do not enter either count.
func (l *Latency) GetSuccessCounts(ctx context.Context, since time.Time) (map[string]int64, map[string]int64, error) {
	snapshot, err := l.Snapshot(ctx, since)
	if err != nil {
		return nil, nil, err
	}
	return snapshot.Success, snapshot.Failures, nil
}

// latencyCacheLimit bounds the cache so a script sweeping range parameters
// cannot grow the map without bound. The dashboard offers four ranges.
const latencyCacheLimit = 16

func (d *Database) cachedLatency(key, revision string) (*LatencySnapshot, bool) {
	d.latencyMu.Lock()
	defer d.latencyMu.Unlock()
	if d.latencyRevision != revision {
		return nil, false
	}
	snapshot, ok := d.latencies[key]
	return snapshot, ok
}

// cachedLatencyAny returns whatever entry the map holds for key, whatever its
// revision. Callers decide whether it is fresh enough: cachedLatency for a
// revision check, cachedLatencyTTL for the all-time path, or this one as the
// last resort when a recompute fails.
func (d *Database) cachedLatencyAny(key string) (*LatencySnapshot, bool) {
	d.latencyMu.Lock()
	defer d.latencyMu.Unlock()
	snapshot, ok := d.latencies[key]
	return snapshot, ok
}

// cachedLatencyTTL returns an entry computed less than ttl ago, whatever the
// current revision - the TTL path for the all-time snapshot. The map is
// cleared whenever a new revision is stored, so a stale entry can only
// survive from the last store; its stamp decides whether it is young enough.
func (d *Database) cachedLatencyTTL(key string, ttl time.Duration) (*LatencySnapshot, bool) {
	d.latencyMu.Lock()
	defer d.latencyMu.Unlock()
	snapshot, ok := d.latencies[key]
	if !ok {
		return nil, false
	}
	stamped, ok := d.latencyAt[key]
	if !ok || time.Since(stamped) > ttl {
		return nil, false
	}
	return snapshot, true
}

func (d *Database) storeLatency(key, revision string, snapshot *LatencySnapshot) {
	d.latencyMu.Lock()
	defer d.latencyMu.Unlock()
	if d.latencyRevision != revision || len(d.latencies) >= latencyCacheLimit {
		// A new revision invalidates every short-window answer, but the
		// all-time and long-range entries are kept: their TTL, not the
		// revision, is what expires them (see snapshotKey).
		kept := map[string]*LatencySnapshot{}
		keptAt := map[string]time.Time{}
		for k, v := range d.latencies {
			if strings.HasPrefix(k, allTimeKeyPrefix) || strings.HasPrefix(k, longRangeKeyPrefix) {
				kept[k] = v
				keptAt[k] = d.latencyAt[k]
			}
		}
		d.latencies = kept
		d.latencyAt = keptAt
		d.latencyRevision = revision
	}
	d.latencies[key] = snapshot
	d.latencyAt[key] = time.Now()
}

// allTimeKeyPrefix identifies the zero-time (range=all) snapshot keys that
// survive a revision bump for latencyAllTTL.
const allTimeKeyPrefix = "all\x1f"

// longRangeKeyPrefix identifies the long-range snapshot keys (30d, 90d) that
// survive a revision bump for latencyAllTTL.
const longRangeKeyPrefix = "long\x1f"

func calculateStats(model string, samples []int64) ModelLatencyStats {
	if len(samples) == 0 {
		return ModelLatencyStats{Model: model}
	}

	sorted := slices.Clone(samples)
	slices.Sort(sorted)

	var sum int64
	for _, ms := range sorted {
		sum += ms
	}

	count := len(sorted)
	avg := sum / int64(count)

	pctIdx := func(fraction float64) int {
		return min(max(int(math.Ceil(float64(count)*fraction))-1, 0), count-1)
	}

	p50Idx := pctIdx(0.50)
	p90Idx := pctIdx(0.90)
	p95Idx := pctIdx(0.95)
	p99Idx := pctIdx(0.99)

	return ModelLatencyStats{
		Model: model,
		Count: int64(count),
		Avg:   time.Duration(avg) * time.Millisecond,
		P50:   time.Duration(sorted[p50Idx]) * time.Millisecond,
		P90:   time.Duration(sorted[p90Idx]) * time.Millisecond,
		P95:   time.Duration(sorted[p95Idx]) * time.Millisecond,
		P99:   time.Duration(sorted[p99Idx]) * time.Millisecond,
		Min:   time.Duration(sorted[0]) * time.Millisecond,
		Max:   time.Duration(sorted[count-1]) * time.Millisecond,
	}
}

// ParseTimeRange parses a range parameter ("1h", "24h", "7d", "30d") and returns
// the corresponding point in the past.
func ParseTimeRange(rangeParam string) time.Time {
	switch rangeParam {
	case "1h":
		return time.Now().Add(-1 * time.Hour)
	case "24h":
		return time.Now().Add(-24 * time.Hour)
	case "7d":
		return time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		return time.Now().Add(-30 * 24 * time.Hour)
	case "90d":
		return time.Now().Add(-90 * 24 * time.Hour)
	default:
		return time.Time{}
	}
}
