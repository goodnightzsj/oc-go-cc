package storage

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// directSummary runs the original GROUP BY scan and folds it through the same
// helper the rollup read uses, so the comparison isolates the data source.
func directSummary(t *testing.T, db *Database, q RequestQuery) *RequestSummary {
	t.Helper()
	where, args := requestWhere(q)
	rows, err := db.DB().Query(`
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
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	summary, err := foldSummaryRows(rows)
	if err != nil {
		t.Fatal(err)
	}
	return summary
}

func assertSummaryMatchesDirect(t *testing.T, db *Database, step string) {
	t.Helper()
	got, err := NewRequests(db).Summary(t.Context(), RequestQuery{})
	if err != nil {
		t.Fatalf("%s: summary: %v", step, err)
	}
	want := directSummary(t, db, RequestQuery{})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: rollup summary differs from the direct scan:\nrollup=%+v\ndirect=%+v", step, got, want)
	}
}

// The unfiltered summary reads requests_summary_rollup, maintained on the
// write path and rebuilt when the revision marker falls behind. Every path
// that changes the table must leave the two answers equal: inserts through
// Requests.Insert, a replace of an existing id, raw SQL writes (which bypass
// the delta and force a rebuild), offset timestamps, and the scenario's two
// no-choice spellings.
func TestSummaryRollupMatchesDirectScan(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	base := time.Date(2026, 9, 10, 3, 0, 0, 0, time.UTC)
	for _, rec := range []history.RequestRecord{
		{ID: "a", Model: "m1", Provider: "cline-pass", Scenario: "complex", StartTime: base, InputTokens: 100, OutputTokens: 10, CacheReadTokens: 5, CacheCreationTokens: 2, Success: true, CostKnown: true, CostUSD: 1.5},
		{ID: "b", Model: "m1", Provider: "cline-pass", Scenario: "", StartTime: base.Add(time.Hour), InputTokens: 50, Success: false},
		{ID: "c", Model: "m2", Provider: "workbuddy", Scenario: "unknown", StartTime: base.Add(26 * time.Hour), OutputTokens: 20, Success: true, CostKnown: true, CostUSD: 0.5, UsageUnobserved: true},
		{ID: "d", Model: "m1", Provider: "", Scenario: "default", StartTime: base.Add(2 * time.Hour), InputTokens: 7, Success: true},
	} {
		if err := repo.Insert(rec); err != nil {
			t.Fatal(err)
		}
	}
	assertSummaryMatchesDirect(t, db, "after inserts")

	// A legacy offset timestamp inserted with raw SQL: the revision advances
	// without the delta, so the next summary rebuilds the rollup.
	if _, err := db.DB().Exec(`INSERT INTO requests (id, model, provider, scenario, start_time, input_tokens, details_known, success)
		VALUES ('off', 'm3', 'cline-pass', 'default', '2026-08-30T01:00:00+08:00', 9, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	assertSummaryMatchesDirect(t, db, "after raw offset insert")

	// Replacing an existing id through Requests.Insert must not double-count.
	if err := repo.Insert(history.RequestRecord{ID: "a", Model: "m1", Provider: "cline-pass", Scenario: "complex", StartTime: base, InputTokens: 200, OutputTokens: 20, Success: false, CostKnown: true, CostUSD: 3}); err != nil {
		t.Fatal(err)
	}
	assertSummaryMatchesDirect(t, db, "after replace")

	// A raw delete leaves the rollup behind until the rebuild.
	if _, err := db.DB().Exec(`DELETE FROM requests WHERE id = 'b'`); err != nil {
		t.Fatal(err)
	}
	assertSummaryMatchesDirect(t, db, "after raw delete")
}

// A rollup table created before the analytics columns existed must not be
// trusted while those columns hold zeros: opening the database adds them and
// clears the revision marker, so the next read rebuilds the table instead of
// serving zero-filled latency and throughput figures.
func TestRollupColumnMigrationInvalidatesMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollup-migrate.db")
	db, err := Open(Config{DatabasePath: path})
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	insertCostRecord(t, db, history.RequestRecord{ID: "a", Model: "alpha", Provider: "opencode-go",
		StartTime: at, Duration: 2 * time.Second, Success: true, Attempt: 2, OutputTokens: 100})
	// Give the rollup a current marker, then strip the analytics columns to
	// recreate the schema an older build left behind.
	for _, col := range summaryRollupColumnMigrations {
		if _, err := db.DB().Exec(`ALTER TABLE requests_summary_rollup DROP COLUMN ` + col.column); err != nil {
			t.Fatalf("drop %s: %v", col.column, err)
		}
	}
	rev, err := db.historyRevision(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO schema_info (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, summaryRollupMarkerKey, rev); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = Open(Config{DatabasePath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, ok, err := db.rollupMarker(t.Context()); err != nil || ok {
		t.Fatalf("marker after migration = %v (present=%v), want cleared", ok, ok)
	}
	snapshot, err := NewAnalytics(db).Summary(t.Context(), mustWindow(t, NewAnalytics(db), at, at.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Models) != 1 || snapshot.Models[0].AvgLatencyMs != 2000 || snapshot.Models[0].TokensPerSecond == 0 {
		t.Fatalf("rebuilt rollup lost analytics columns: %+v", snapshot.Models)
	}
}
