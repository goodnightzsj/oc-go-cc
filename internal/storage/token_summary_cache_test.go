package storage

import (
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// TokenSummary is cached on its own path now that it no longer goes through
// the full snapshot scan. It must still return exactly what the snapshot's
// Summary carries for the same window, and its cache must follow the table's
// revision like the snapshot cache does.
func TestTokenSummaryMatchesSnapshotAndCachesByRevision(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	now := time.Now().UTC().Truncate(time.Minute)
	records := []history.RequestRecord{
		{ID: "ok", Model: "m1", Provider: "workbuddy", StartTime: now.Add(-time.Hour), InputTokens: 100, OutputTokens: 20, CacheReadTokens: 30, Success: true, CostKnown: true, CostUSD: 0.01, OutcomeKnown: true},
		{ID: "fail", Model: "m1", Provider: "workbuddy", StartTime: now.Add(-2 * time.Hour), InputTokens: 50, OutputTokens: 0, Success: false, OutcomeKnown: true},
		{ID: "unknown", Model: "m2", Provider: "workbuddy", StartTime: now.Add(-3 * time.Hour), InputTokens: 10, Success: true},
	}
	for _, rec := range records {
		if err := repo.Insert(rec); err != nil {
			t.Fatalf("insert %s: %v", rec.ID, err)
		}
	}
	a := NewAnalytics(db)
	window := a.Window(7)
	direct, err := a.TokenSummary(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := a.Summary(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	got, want := *direct, *snap.Summary
	if got.TotalRequests != want.TotalRequests || got.KnownRequests != want.KnownRequests ||
		got.ErrorRequests != want.ErrorRequests || got.SuccessRate != want.SuccessRate ||
		got.InputTokens != want.InputTokens || got.OutputTokens != want.OutputTokens ||
		got.CacheReadTokens != want.CacheReadTokens || got.CacheCreationTokens != want.CacheCreationTokens ||
		got.EstCostUSD != want.EstCostUSD || got.UnknownCostRequests != want.UnknownCostRequests {
		t.Fatalf("direct TokenSummary %+v disagrees with snapshot summary %+v", got, want)
	}
	// Provider scoping and the trust baseline are part of the same query.
	scoped, err := a.TokenSummary(t.Context(), window.ForProvider("commandcode"))
	if err != nil {
		t.Fatal(err)
	}
	if scoped.TotalRequests != 0 {
		t.Fatalf("provider filter leaked: %+v", scoped)
	}
	// A write invalidates the cached answer.
	if err := repo.Insert(history.RequestRecord{ID: "late", Model: "m1", Provider: "workbuddy", StartTime: now, InputTokens: 5, Success: true, OutcomeKnown: true}); err != nil {
		t.Fatal(err)
	}
	after, err := a.TokenSummary(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	if after.TotalRequests != direct.TotalRequests+1 {
		t.Fatalf("cache did not follow the new revision: before=%d after=%d", direct.TotalRequests, after.TotalRequests)
	}
}

func TestClosedWindowTokenSummarySurvivesRevisionBumpForTTL(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	a := NewAnalytics(db)
	closed, err := a.WindowBetween(today.AddDate(0, 0, -7), today)
	if err != nil {
		t.Fatal(err)
	}
	open := a.Window(7)

	if err := repo.Insert(history.RequestRecord{ID: "old", Model: "m1", Provider: "workbuddy", StartTime: today.Add(-24 * time.Hour), InputTokens: 10, Success: true, OutcomeKnown: true}); err != nil {
		t.Fatal(err)
	}
	first, err := a.TokenSummary(t.Context(), closed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.TokenSummary(t.Context(), open); err != nil {
		t.Fatal(err)
	}
	// A new row today bumps the revision. The closed window cannot contain it,
	// so the cached answer survives; the open window must see it.
	if err := repo.Insert(history.RequestRecord{ID: "new", Model: "m1", Provider: "workbuddy", StartTime: now, InputTokens: 5, Success: true, OutcomeKnown: true}); err != nil {
		t.Fatal(err)
	}
	after, err := a.TokenSummary(t.Context(), closed)
	if err != nil {
		t.Fatal(err)
	}
	if after != first {
		t.Fatalf("closed window was recomputed inside its TTL: %+v vs %+v", after, first)
	}
	opened, err := a.TokenSummary(t.Context(), open)
	if err != nil {
		t.Fatal(err)
	}
	if opened.TotalRequests != 2 {
		t.Fatalf("open window did not see the new row: %+v", opened)
	}
}
