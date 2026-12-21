package storage

import (
	"testing"
	"time"
)

// Window(days) covers exactly `days` UTC calendar dates, today included, so a
// daily-chart trend has one bucket per date. A rolling `now - days` start made
// the 7-day trend span eight dates (partial first and last days) and disagree
// with the dashboard's calendar-aligned "Last 7 days" preset.
func TestAnalyticsWindowCalendarAligned(t *testing.T) {
	a := &Analytics{}
	for _, days := range []int{1, 7, 30} {
		w := a.Window(days)
		now := time.Now().UTC()
		wantStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
		if !w.Start().Equal(wantStart) {
			t.Errorf("Window(%d).Start() = %v, want %v", days, w.Start(), wantStart)
		}
		if got := w.Start().Format(time.RFC3339); got != wantStart.Format(time.RFC3339) {
			t.Errorf("Window(%d) start has a mid-day component: %s", days, got)
		}
	}
	// Non-positive falls back to 30 days.
	if got, want := a.Window(0).Start(), a.Window(30).Start(); !got.Equal(want) {
		t.Errorf("Window(0).Start() = %v, want Window(30) %v", got, want)
	}
}
