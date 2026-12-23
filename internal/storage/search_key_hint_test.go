package storage

import (
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// The masked key label is the only key handle the History row shows, so the
// search box has to find a request by it. A search for another key's suffix
// must not match, and a row with no key label is not found by it either.
func TestHistorySearchFindsRowsByKeyHint(t *testing.T) {
	db := newCostTestDB(t)
	repo := NewRequests(db)
	now := time.Now().UTC()
	for _, rec := range []history.RequestRecord{
		{ID: "a", Model: "m", Provider: "workbuddy", StartTime: now, KeyHint: "****wd58", Success: true},
		{ID: "b", Model: "m", Provider: "workbuddy", StartTime: now, KeyHint: "****zz01", Success: true},
		{ID: "c", Model: "m", Provider: "workbuddy", StartTime: now, Success: true},
	} {
		if err := repo.Insert(rec); err != nil {
			t.Fatal(err)
		}
	}
	rows, total, err := repo.Query(t.Context(), RequestQuery{Page: 1, PageSize: 10, Search: "wd58"})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(rows) != 1 || rows[0].ID != "a" {
		t.Fatalf("search wd58 -> total %d rows %+v, want only 'a'", total, rows)
	}
	if _, total, _ := repo.Query(t.Context(), RequestQuery{Page: 1, PageSize: 10, Search: "****"}); total != 2 {
		t.Fatalf("search **** -> %d, want the two labelled rows", total)
	}
}
