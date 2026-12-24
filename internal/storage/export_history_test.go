package storage

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// ExportHistory must visit exactly the rows Query returns, in the same order,
// for every sort key and direction: the cursor's tuple comparison has to agree
// with the ORDER BY it resumes from, including NULLs, ties and the id
// tie-breaker. The fixture is larger than one 1000-row batch and populates the
// nullable sort columns unevenly so a boundary lands on NULLs and ties.
func TestExportHistoryMatchesQueryOrder(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 2107; i++ {
		rec := history.RequestRecord{
			ID:              fmt.Sprintf("row-%05d", (i*7919)%2107), // ids out of insertion order
			Model:           fmt.Sprintf("m%d", i%3),
			Provider:        []string{"opencode-go", "workbuddy"}[i%2],
			Scenario:        "default",
			StartTime:       at.Add(time.Duration(i%53) * time.Minute),
			Duration:        time.Duration(i%17+1) * time.Second,
			InputTokens:     i % 91,
			OutputTokens:    i % 13,
			Success:         i%5 != 0,
			Streaming:       i%4 != 0,
			DetailsKnown:    true,
			OutcomeKnown:    true,
			Attempt:         1,
			CostKnown:       i%3 != 0,
			CostUSD:         float64(i%7) / 10,
			CostSource:      CostSourceEstimated,
			ReasoningEffort: []string{"", "low", "high"}[i%3],
		}
		if i%6 == 0 {
			rec.FirstByte = time.Duration(i%5) * time.Millisecond
		}
		if i%9 == 0 {
			rec.FirstEventMs = ptrInt64(int64(i % 300))
		}
		if err := repo.Insert(rec); err != nil {
			t.Fatal(err)
		}
	}

	sorts := [][2]string{
		{"start_time", "desc"}, {"start_time", "asc"},
		{"model", "asc"}, {"model", "desc"},
		{"provider", "asc"}, {"provider", "desc"},
		{"total_tokens", "desc"}, {"total_tokens", "asc"},
		{"prompt_tokens", "desc"}, {"output_tokens", "asc"}, {"output_tokens", "desc"},
		{"cost_usd", "desc"}, {"cost_usd", "asc"},
		{"reasoning_effort", "desc"}, {"reasoning_effort", "asc"},
		{"first_byte_ms", "desc"}, {"first_byte_ms", "asc"},
		{"duration_ms", "desc"}, {"duration_ms", "asc"},
		{"success", "desc"}, {"streaming", "asc"},
	}
	for _, sort := range sorts {
		t.Run(sort[0]+"_"+sort[1], func(t *testing.T) {
			q := RequestQuery{SortBy: sort[0], SortOrder: sort[1]}
			var want []string
			for page := 1; ; page++ {
				q.Page, q.PageSize = page, 1000
				records, total, err := repo.Query(t.Context(), q)
				if err != nil {
					t.Fatal(err)
				}
				for _, rec := range records {
					want = append(want, rec.ID)
				}
				if len(want) >= int(total) || len(records) == 0 {
					break
				}
			}
			var got []string
			if err := repo.ExportHistory(t.Context(), RequestQuery{SortBy: sort[0], SortOrder: sort[1]}, func(rec history.RequestRecord) bool {
				got = append(got, rec.ID)
				return true
			}); err != nil {
				t.Fatal(err)
			}
			if len(got) != len(want) {
				t.Fatalf("exported %d rows, query has %d", len(got), len(want))
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("first divergence at row %d: export %s, query %s", i, got[i], want[i])
				}
			}
		})
	}
}

func ptrInt64(v int64) *int64 { return &v }

// ExportHistory stops when fn asks it to, and respects filters.
func TestExportHistoryStopsEarlyAndFilters(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 30; i++ {
		if err := repo.Insert(history.RequestRecord{
			ID: fmt.Sprintf("r%02d", i), Model: "m", Provider: "p", StartTime: at.Add(time.Duration(i) * time.Minute),
			Success: true, DetailsKnown: true, OutcomeKnown: true, Attempt: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	seen := 0
	if err := repo.ExportHistory(t.Context(), RequestQuery{}, func(history.RequestRecord) bool {
		seen++
		return seen < 5
	}); err != nil {
		t.Fatal(err)
	}
	if seen != 5 {
		t.Fatalf("stopped after %d rows, want 5", seen)
	}
	seen = 0
	if err := repo.ExportHistory(t.Context(), RequestQuery{Provider: "nobody"}, func(history.RequestRecord) bool {
		seen++
		return true
	}); err != nil {
		t.Fatal(err)
	}
	if seen != 0 {
		t.Fatalf("filter ignored: %d rows", seen)
	}
}

// A cancelled caller stops the walk: a pre-cancelled context yields no rows
// and an error, and a walk cancelled mid-stream stops promptly.
func TestExportHistoryHonorsCancellation(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 50; i++ {
		if err := repo.Insert(history.RequestRecord{
			ID: fmt.Sprintf("r%02d", i), Model: "m", Provider: "p", StartTime: at, Success: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	seen := 0
	if err := repo.ExportHistory(ctx, RequestQuery{}, func(history.RequestRecord) bool { seen++; return true }); err == nil {
		t.Fatalf("cancelled context: seen=%d, err=nil", seen)
	}
	ctx, cancel = context.WithCancel(t.Context())
	seen = 0
	err := repo.ExportHistory(ctx, RequestQuery{}, func(history.RequestRecord) bool {
		seen++
		if seen == 3 {
			cancel()
		}
		return true
	})
	if err == nil {
		t.Fatal("mid-stream cancellation must surface as an error")
	}
	if seen != 3 {
		t.Fatalf("walk kept going after cancellation: seen=%d, want 3", seen)
	}
}
