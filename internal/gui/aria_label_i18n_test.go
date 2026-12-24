package gui

import (
	"regexp"
	"strings"
	"testing"
)

// The remaining static aria-labels on group/region landmarks and dialog
// controls were English in both languages: a Chinese reader's screen reader
// still announced "History filters", "Close modal", "Search history". Each
// now carries data-i18n-aria-label pointing at a key in both tables.
func TestGroupAndDialogAriaLabelsAreLocalized(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{
		`class="history-filter-band" aria-label="History filters" data-i18n-aria-label="history.filterBand"`,
		`class="history-summary-band" aria-label="Filtered history summary" data-i18n-aria-label="history.summaryBand"`,
		`id="history-search" placeholder="Search requests..." data-i18n-placeholder="history.searchPlaceholder" aria-label="Search history" data-i18n-aria-label="a11y.searchHistory"`,
		`id="history-columns-list" role="group" aria-label="Visible columns" data-i18n-aria-label="a11y.visibleColumns"`,
		`id="catalog-modal-close" aria-label="Close modal" data-i18n-aria-label="a11y.closeModal"`,
		`id="catalog-search" type="search" class="filter-select flex-1" placeholder="Filter models..." data-i18n-placeholder="catalog.searchPlaceholder" aria-label="Filter models" data-i18n-aria-label="a11y.filterModels"`,
		`id="test-modal-close" aria-label="Close modal" data-i18n-aria-label="a11y.closeModal"`,
		`data-i18n-placeholder="test.promptPlaceholder" aria-label="Test prompt" data-i18n-aria-label="a11y.testPrompt"`,
		`placeholder="Search models or platforms…" data-i18n-placeholder="a11y.searchModelsPlaceholder" aria-label="Search models" data-i18n-aria-label="a11y.searchModels"`,
		`id="fallback-add-list" role="listbox" aria-label="Available models" data-i18n-aria-label="a11y.availableModels"`,
		`id="fallback-chain" aria-label="Fallback chain models" data-i18n-aria-label="a11y.fallbackChain"`,
		`id="analytics-date-popover" role="dialog" aria-label="Analytics date range" data-i18n-aria-label="filter.dateRange"`,
		`id="analytics-granularity" role="group" aria-label="Usage granularity" data-i18n-aria-label="analytics.granularity"`,
		`id="quota-go-summary" aria-label="OpenCode Go quota summary" data-i18n-aria-label="a11y.quotaSummary"`,
		`id="overview-range" role="group" aria-label="Dashboard range" data-i18n-aria-label="filter.dashboardRange"`,
		`id="overview-breakdown-metric" role="group" aria-label="Dashboard distribution metric" data-i18n-aria-label="history.distribution"`,
		`id="history-breakdown-metric" role="group" aria-label="History distribution metric" data-i18n-aria-label="history.distribution"`,
		`id="analytics-breakdown-metric" role="group" aria-label="Analytics distribution metric" data-i18n-aria-label="history.distribution"`,
	} {
		if !strings.Contains(string(page), marker) {
			t.Errorf("index.html missing localized aria-label: %s", marker)
		}
	}
	for _, lang := range []string{"en", "zh"} {
		keys := translationKeys(t, string(app), lang)
		for _, key := range []string{"a11y.closeModal", "a11y.searchHistory", "a11y.filterModels", "a11y.testPrompt",
			"a11y.searchModels", "a11y.availableModels", "a11y.fallbackChain", "a11y.quotaSummary",
			"a11y.visibleColumns", "history.filterBand", "history.summaryBand", "filter.dashboardRange"} {
			if !keys[key] {
				t.Errorf("%s table is missing %s", lang, key)
			}
		}
	}
	// Every element still carrying a literal aria-label in the markup must be
	// the one that is rewritten by script (the theme toggle) or carry a
	// data-i18n-aria-label of its own; a new static label fails here.
	for _, match := range regexp.MustCompile(`<[^>]*\baria-label="[^"]+"[^>]*>`).FindAllString(string(page), -1) {
		if strings.Contains(match, "data-i18n-aria-label") || strings.Contains(match, `id="btn-theme-toggle"`) {
			continue
		}
		t.Errorf("aria-label without data-i18n-aria-label: %s", match)
	}
}

// The two remaining static title attributes in the markup were English-only
// tooltips. applyTranslations now rewrites title from data-i18n-title, and
// these two carry it.
func TestStaticTitleTooltipsAreLocalized(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{
		`title="Health" data-i18n-title="perf.th.health"`,
		`data-i18n-title="setting.trustForwardedForHint"`,
	} {
		if !strings.Contains(string(page), marker) {
			t.Errorf("index.html missing localized title: %s", marker)
		}
	}
	if !strings.Contains(string(app), "el.title = t(el.getAttribute('data-i18n-title'));") {
		t.Error("applyTranslations must rewrite title from data-i18n-title")
	}
	for _, lang := range []string{"en", "zh"} {
		keys := translationKeys(t, string(app), lang)
		for _, key := range []string{"perf.th.health", "setting.trustForwardedForHint"} {
			if !keys[key] {
				t.Errorf("%s table is missing %s", lang, key)
			}
		}
	}
}

// The four Settings labels that stayed hard-coded English (Listen Host, Listen
// Port, Hot Reload, Log Level) now carry data-i18n; the host/port labels reuse
// the long-standing label.host / label.port keys, which had never been wired.
func TestSettingsStaticLabelsAreLocalized(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{
		`for="cfg-host" class="block text-[11px] font-medium text-[#98989d] mb-0.5" data-i18n="label.host"`,
		`for="cfg-port" class="block text-[11px] font-medium text-[#98989d] mb-0.5" data-i18n="label.port"`,
		`<span data-i18n="label.hotReload">Hot Reload</span>`,
		`for="cfg-log-level" class="block text-[11px] font-medium text-[#98989d] mb-0.5" data-i18n="label.logLevel"`,
	} {
		if !strings.Contains(string(page), marker) {
			t.Errorf("index.html missing localized settings label: %s", marker)
		}
	}
	for _, lang := range []string{"en", "zh"} {
		keys := translationKeys(t, string(app), lang)
		for _, key := range []string{"label.host", "label.port", "label.hotReload", "label.logLevel"} {
			if !keys[key] {
				t.Errorf("%s table is missing %s", lang, key)
			}
		}
	}
}

// The language toggle showed only the target language name ("中文" / "English")
// as its accessible name. It now carries a translated "Switch language" label.
func TestLanguageToggleHasALocalizedName(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `id="btn-lang-toggle" onclick="toggleLanguage()" aria-label="Switch language" data-i18n-aria-label="lang.switchLabel"`) {
		t.Error("the language toggle is missing its localized aria-label")
	}
	if !strings.Contains(string(app), "langBtn.setAttribute('aria-label', t('lang.switchLabel'));") {
		t.Error("applyTranslations must keep the language toggle's aria-label in the current language")
	}
	for _, lang := range []string{"en", "zh"} {
		if !translationKeys(t, string(app), lang)["lang.switchLabel"] {
			t.Errorf("%s table is missing lang.switchLabel", lang)
		}
	}
}
