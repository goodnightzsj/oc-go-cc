package storage

import (
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// Activity is the per-minute histogram behind the overview's live pulse. It
// must count every row in the trailing window (not just the newest few),
// scope to a provider when asked, and follow the table's revision like the
// other caches.
func TestActivityCountsEveryRowInTheTrailingWindowByMinute(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	now := time.Now().UTC().Truncate(time.Minute)
	records := []history.RequestRecord{
		// Three rows inside the minute in progress: the recent feed would
		// hold all three, but a fourth minute-ago row proves the query does
		// not just mirror the feed.
		{ID: "a", Model: "m", Provider: "workbuddy", StartTime: now.Add(2 * time.Second), Success: true},
		{ID: "b", Model: "m", Provider: "workbuddy", StartTime: now.Add(5 * time.Second), Success: true},
		{ID: "c", Model: "m", Provider: "cline-pass", StartTime: now.Add(9 * time.Second), Success: true},
		{ID: "d", Model: "m", Provider: "workbuddy", StartTime: now.Add(-5*time.Minute + 10*time.Second), Success: true},
		// Outside the 30-minute window entirely.
		{ID: "old", Model: "m", Provider: "workbuddy", StartTime: now.Add(-40 * time.Minute), Success: true},
	}
	for _, rec := range records {
		if err := repo.Insert(rec); err != nil {
			t.Fatalf("insert %s: %v", rec.ID, err)
		}
	}

	activity, err := NewAnalytics(db).Activity(t.Context(), 30, "workbuddy")
	if err != nil {
		t.Fatal(err)
	}
	byMinute := map[string]int64{}
	var total int64
	for _, item := range activity {
		byMinute[item.Minute] += item.Count
		total += item.Count
	}
	if total != 3 {
		t.Fatalf("workbuddy total = %d, want 3 (two in the current minute and one five minutes ago); activity=%+v", total, activity)
	}
	if got := byMinute[now.Format("2006-01-02T15:04:00Z")]; got != 2 {
		t.Fatalf("current-minute count = %d, want 2 (a and b; c belongs to cline-pass)", got)
	}
	if got := byMinute[now.Add(-5*time.Minute).Format("2006-01-02T15:04:00Z")]; got != 1 {
		t.Fatalf("five-minutes-ago count = %d, want 1", got)
	}

	// An unscoped read counts every platform.
	all, err := NewAnalytics(db).Activity(t.Context(), 30, "")
	if err != nil {
		t.Fatal(err)
	}
	var allTotal int64
	for _, item := range all {
		allTotal += item.Count
	}
	if allTotal != 4 {
		t.Fatalf("unscoped total = %d, want 4", allTotal)
	}
}

// A new row must invalidate the cached histogram: the revision counter is
// what the cache validates against, so a stale pulse would keep showing the
// old counts until the map is evicted.
func TestActivityCacheFollowsTheHistoryRevision(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	now := time.Now().UTC().Truncate(time.Minute)
	analytics := NewAnalytics(db)

	if err := repo.Insert(history.RequestRecord{ID: "first", Model: "m", Provider: "workbuddy", StartTime: now.Add(time.Second), Success: true}); err != nil {
		t.Fatal(err)
	}
	first, err := analytics.Activity(t.Context(), 30, "workbuddy")
	if err != nil {
		t.Fatal(err)
	}
	if got := totalActivity(first); got != 1 {
		t.Fatalf("first total = %d, want 1", got)
	}
	// A hot cache hit must still read the revision and notice the insert.
	if err := repo.Insert(history.RequestRecord{ID: "second", Model: "m", Provider: "workbuddy", StartTime: now.Add(3 * time.Second), Success: true}); err != nil {
		t.Fatal(err)
	}
	second, err := analytics.Activity(t.Context(), 30, "workbuddy")
	if err != nil {
		t.Fatal(err)
	}
	if got := totalActivity(second); got != 2 {
		t.Fatalf("after insert total = %d, want 2 (cache did not follow the revision)", got)
	}
}

func totalActivity(items []MinuteActivity) int64 {
	var total int64
	for _, item := range items {
		total += item.Count
	}
	return total
}
