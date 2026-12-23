package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// The min_tokens floor reads the same four-part sum the Tokens column shows.
// A row whose prompt is small but whose output is large must clear a floor it
// would miss if only the prompt side were counted, and the summary must
// narrow to the same population (and not reuse the unfiltered cache entry).
func TestMinTokensFiltersOnTheDisplayedTotalAndReachesSummary(t *testing.T) {
	db, err := Open(Config{DatabasePath: filepath.Join(t.TempDir(), "min.db"), RetentionDays: -1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	now := time.Now().UTC()
	rows := []history.RequestRecord{
		{ID: "small", Model: "m", Provider: "p", InputTokens: 1000, OutputTokens: 500, Success: true, DetailsKnown: true},
		{ID: "big-prompt", Model: "m", Provider: "p", InputTokens: 100000, CacheReadTokens: 50000, OutputTokens: 200, Success: true, DetailsKnown: true},
		{ID: "big-output", Model: "m", Provider: "p", InputTokens: 30000, OutputTokens: 20000, Success: true, DetailsKnown: true},
	}
	for i := range rows {
		rows[i].StartTime = now.Add(time.Duration(i) * time.Second)
		if err := NewRequests(db).Insert(rows[i]); err != nil {
			t.Fatal(err)
		}
	}

	ctx := context.Background()
	repo := NewRequests(db)
	unfiltered, err := repo.Summary(ctx, RequestQuery{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if unfiltered.TotalRequests != 3 {
		t.Fatalf("unfiltered total = %d, want 3", unfiltered.TotalRequests)
	}

	records, total, err := repo.Query(ctx, RequestQuery{Page: 1, PageSize: 50, MinTokens: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(records) != 2 {
		t.Fatalf("min_tokens=50000 total=%d records=%d, want 2 (big-prompt and big-output)", total, len(records))
	}
	for _, rec := range records {
		if rec.ID == "small" {
			t.Fatal("a 1,500-token row cleared a 50,000 floor")
		}
	}

	filtered, err := repo.Summary(ctx, RequestQuery{Page: 1, PageSize: 1, MinTokens: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if filtered.TotalRequests != 2 {
		t.Fatalf("filtered summary total = %d, want 2; the cache key must include min_tokens", filtered.TotalRequests)
	}
}
