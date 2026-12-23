package gui

import (
	"strings"
	"testing"
)

// The page-size and performance time-range selects are localized controls, but
// their aria-label was a static English string (and aria-label overrides the
// visible <label> text CustomSelect reads), so a Chinese reader heard the
// English control name. Each now carries data-i18n-aria-label, which
// applyTranslations rewrites on a language switch.
func TestHistoryPageSizeAndPerfTimeRangeHaveLocalizedLabels(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{
		`id="history-page-size" aria-label="Rows per page" data-i18n-aria-label="history.perPage"`,
		`id="perf-time-range" aria-label="Time range filter" data-i18n-aria-label="filter.timeRange"`,
		`id="fp-model" aria-label="Model" data-i18n-aria-label="fp.model"`,
		`id="fp-rounds" aria-label="Rounds" data-i18n-aria-label="fp.rounds"`,
		`id="history-date-popover" role="dialog" aria-label="Date range" data-i18n-aria-label="filter.dateRange"`,
	} {
		if !strings.Contains(string(page), marker) {
			t.Errorf("index.html missing localized aria-label: %s", marker)
		}
	}
	for _, lang := range []string{"en", "zh"} {
		keys := translationKeys(t, string(app), lang)
		if !keys["filter.timeRange"] {
			t.Errorf("%s table is missing filter.timeRange", lang)
		}
	}
}
