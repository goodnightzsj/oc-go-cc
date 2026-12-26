package storage

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestLatencyScopesProviderAndKnownDetails(t *testing.T) {
	db := newCostTestDB(t)
	for _, row := range []struct {
		id, start string
		provider  any
		duration  int
		known     int
		success   any
	}{
		{"commandcode-utc", "2026-09-10T03:00:00Z", "commandcode", 100, 1, 1},
		{"commandcode-offset", "2026-09-10T11:00:00+08:00", "commandcode", 300, 1, 1},
		{"commandcode-zero", "2026-09-10T03:00:00Z", "commandcode", 0, 1, 0},
		{"commandcode-old", "2026-09-10T10:00:00+08:00", "commandcode", 2000, 1, 0},
		{"openrouter", "2026-09-10T03:00:00Z", "openrouter", 900, 1, 1},
		{"legacy-null", "2026-09-10T03:00:00Z", nil, 500, 1, 1},
		{"legacy-empty", "2026-09-10T03:00:00Z", "", 700, 1, 0},
		{"imported-null", "2026-09-10T03:00:00Z", "commandcode", 0, 0, nil},
		{"imported-success", "2026-09-10T03:00:00Z", "commandcode", 1500, 0, 1},
	} {
		if _, err := db.DB().Exec(`INSERT INTO requests
			(id, provider, model, start_time, duration_ms, details_known, success)
			VALUES (?, ?, 'org/shared-model', ?, ?, ?, ?)`,
			row.id, row.provider, row.start, row.duration, row.known, row.success); err != nil {
			t.Fatal(err)
		}
	}

	want := map[string]struct{ count, avgMS, success, failure int64 }{
		"commandcode": {2, 200, 2, 1},
		"openrouter":  {1, 900, 1, 0},
		"":            {2, 600, 1, 1},
	}
	latency := NewLatency(db)
	since := time.Date(2026, 9, 10, 2, 30, 0, 0, time.UTC)
	for _, zone := range []*time.Location{time.UTC, time.FixedZone("UTC+8", 8*60*60)} {
		t.Run(zone.String(), func(t *testing.T) {
			stats, err := latency.GetStats(t.Context(), since.In(zone))
			if err != nil {
				t.Fatal(err)
			}
			if len(stats) != len(want) {
				t.Fatalf("provider groups = %+v, want %d", stats, len(want))
			}
			success, failure, err := latency.GetSuccessCounts(t.Context(), since.In(zone))
			if err != nil {
				t.Fatal(err)
			}
			for _, stat := range stats {
				w, ok := want[stat.Provider]
				if !ok || stat.Model != "org/shared-model" || stat.Count != w.count || stat.Avg.Milliseconds() != w.avgMS {
					t.Errorf("unexpected provider stats: %+v", stat)
				}
				key := stat.Provider + "/" + stat.Model
				if success[key] != w.success || failure[key] != w.failure {
					t.Errorf("%s success/failure = %d/%d, want %d/%d", key, success[key], failure[key], w.success, w.failure)
				}
				encoded, err := json.Marshal(stat)
				if err != nil {
					t.Fatal(err)
				}
				var wire map[string]any
				if err := json.Unmarshal(encoded, &wire); err != nil {
					t.Fatal(err)
				}
				if wire["provider"] != stat.Provider || wire["model"] != stat.Model {
					t.Errorf("wire identity = %s, want provider %q/model %q", encoded, stat.Provider, stat.Model)
				}
			}
		})
	}
}

func TestLatencySampleLimitIsPerProviderNotSuccessCount(t *testing.T) {
	db := newCostTestDB(t)
	if _, err := db.DB().Exec(`WITH RECURSIVE samples(n) AS (
		SELECT 1 UNION ALL SELECT n + 1 FROM samples WHERE n < ?
	)
	INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
	SELECT 'sample-' || n, 'openrouter', 'shared-model', '2026-09-10T12:00:00Z', 100, 1, 1
	FROM samples`, maxSamplesPerModel+1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO requests
		(id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('other-platform', 'commandcode', 'shared-model', '2026-09-10T11:00:00Z', 900, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	latency := NewLatency(db)
	stats, err := latency.GetStats(t.Context(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("provider stats = %+v, want two independent distributions", stats)
	}
	for _, stat := range stats {
		wantCount, wantAvg := int64(maxSamplesPerModel), 100*time.Millisecond
		if stat.Provider == "commandcode" {
			wantCount, wantAvg = 1, 900*time.Millisecond
		}
		if stat.Count != wantCount || stat.Avg != wantAvg {
			t.Errorf("stats = %+v, want count %d/average %v", stat, wantCount, wantAvg)
		}
	}
	success, failure, err := latency.GetSuccessCounts(t.Context(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if success["openrouter/shared-model"] != maxSamplesPerModel+1 || success["commandcode/shared-model"] != 1 || len(failure) != 0 {
		t.Fatalf("outcome counts must not be limited by latency sampling: success=%v failure=%v", success, failure)
	}
}

func TestCalculateStatsOddMedian(t *testing.T) {
	stat := calculateStats("model", []int64{30, 10, 20})
	if stat.P50 != 20*time.Millisecond {
		t.Fatalf("P50 = %v, want the middle sample 20ms", stat.P50)
	}
}

func TestParseTimeRangeNinetyDays(t *testing.T) {
	before := time.Now().Add(-90 * 24 * time.Hour)
	got := ParseTimeRange("90d")
	after := time.Now().Add(-90 * 24 * time.Hour)
	if got.Before(before) || got.After(after) {
		t.Fatalf("90d range = %v, want a 90-day boundary", got)
	}
}

// A window boundary is an instant, not a string. A legacy row stored with a
// local offset ("10:00:00+08:00" is 02:00Z) sorts after "02:30:00Z" as text but
// is earlier than the cutoff; the offset-aware window must exclude it while
// still including an offset row that really is later ("11:00:00+08:00" =
// 03:00Z). Before this test the gated plain arm let that earlier row in.
func TestLatencyWindowComparesInstantsNotStrings(t *testing.T) {
	db := newCostTestDB(t)
	for _, row := range []struct {
		id, start string
		success   int
	}{
		{"inside-offset", "2026-09-10T11:00:00+08:00", 1},
		{"before-offset", "2026-09-10T10:00:00+08:00", 1},
		{"inside-utc", "2026-09-10T03:00:00Z", 1},
		{"before-utc", "2026-09-10T02:00:00Z", 1},
	} {
		if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
			VALUES (?, 'commandcode', 'm', ?, 100, 1, ?)`, row.id, row.start, row.success); err != nil {
			t.Fatal(err)
		}
	}
	latency := NewLatency(db)
	since := time.Date(2026, 9, 10, 2, 30, 0, 0, time.UTC)
	stats, err := latency.GetStats(t.Context(), since)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Count != 2 {
		t.Fatalf("stats = %+v, want exactly the two rows at or after 02:30Z", stats)
	}
	success, _, err := latency.GetSuccessCounts(t.Context(), since)
	if err != nil {
		t.Fatal(err)
	}
	if got := success["commandcode/m"]; got != 2 {
		t.Errorf("success count = %d, want 2 (the 02:00Z offset row must stay out)", got)
	}
}

// The all-time snapshot ("range=all") survives a revision bump for its TTL:
// recomputing it means pulling 83k sample rows through the pure-Go driver
// (13-25s on a loaded host), and one new request does not move an all-time
// percentile table. A bounded window keeps the strict revision check.
func TestLatencyAllTimeSnapshotOutlivesRevisionForTTL(t *testing.T) {
	db := newCostTestDB(t)
	latency := NewLatency(db)
	all := time.Time{}
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('a', 'commandcode', 'm', '2026-09-10T03:00:00Z', 100, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	first, err := latency.Snapshot(t.Context(), all)
	if err != nil {
		t.Fatal(err)
	}
	// A new row bumps the revision. Within the TTL the same pointer comes back.
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('b', 'commandcode', 'm', '2026-09-10T04:00:00Z', 200, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	cached, err := latency.Snapshot(t.Context(), all)
	if err != nil {
		t.Fatal(err)
	}
	if cached != first {
		t.Fatalf("all-time snapshot was recomputed inside its TTL: %+v vs %+v", cached, first)
	}
	// A bounded window is NOT served from the pre-revision entry.
	since := time.Date(2026, 9, 10, 2, 30, 0, 0, time.UTC)
	if _, err := latency.Snapshot(t.Context(), since); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('c', 'commandcode', 'm', '2026-09-10T05:00:00Z', 300, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	after, err := latency.Snapshot(t.Context(), since)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Stats) != 1 || after.Stats[0].Count != 3 {
		t.Fatalf("bounded window did not see the new row: %+v", after.Stats)
	}
}

func TestLatencyAllTimeStaleEntryAnswersWhenRecomputeFails(t *testing.T) {
	db := newCostTestDB(t)
	latency := NewLatency(db)
	all := time.Time{}
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('a', 'commandcode', 'm', '2026-09-10T03:00:00Z', 100, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	first, err := latency.Snapshot(t.Context(), all)
	if err != nil {
		t.Fatal(err)
	}
	// Age the entry past the TTL and bump the revision: the next call has to
	// recompute, not serve the TTL entry.
	db.latencyMu.Lock()
	db.latencyAt[allTimeKeyPrefix] = time.Now().Add(-2 * latencyAllTTL)
	db.latencyMu.Unlock()
	if _, err := db.DB().Exec(`INSERT INTO requests (id, provider, model, start_time, duration_ms, details_known, success)
		VALUES ('b', 'commandcode', 'm', '2026-09-10T04:00:00Z', 200, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	// The recompute runs under the caller's deadline; an expired one fails it.
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	got, err := latency.Snapshot(expired, all)
	if err != nil {
		t.Fatalf("stale all-time entry should answer when recompute fails: %v", err)
	}
	if got != first {
		t.Fatalf("expected the stale entry, got %+v", got)
	}
	// A bounded window with no entry still reports the failure.
	if _, err := latency.Snapshot(expired, time.Date(2026, 9, 10, 2, 30, 0, 0, time.UTC)); err == nil {
		t.Fatal("cold bounded window must not invent an answer")
	}
}
