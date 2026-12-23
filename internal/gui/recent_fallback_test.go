package gui

import (
	"testing"
	"time"

	"github.com/routatic/proxy/internal/history"
)

// The overview's recent feed carries the same attempt and candidate position
// the History row uses for its Fallback badge.
func TestRecentEntriesCarryAttemptAndCandidatePosition(t *testing.T) {
	now := time.Now()
	entries := recentEntries([]history.RequestRecord{
		{ID: "fallback", StartTime: now, Model: "m", Provider: "workbuddy", Success: true, OutcomeKnown: true, Attempt: 2, CandidatePosition: 1},
		{ID: "primary", StartTime: now, Model: "m", Provider: "workbuddy", Success: true, OutcomeKnown: true, Attempt: 1, CandidatePosition: 1},
	})
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	if entries[0].Attempt != 2 || entries[0].CandidatePosition != 1 {
		t.Fatalf("fallback entry = %+v, want attempt 2 candidate 1", entries[0])
	}
	if entries[1].Attempt != 1 {
		t.Fatalf("primary entry attempt = %d, want 1", entries[1].Attempt)
	}
}
