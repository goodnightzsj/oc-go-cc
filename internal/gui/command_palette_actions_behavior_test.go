package gui

import (
	"strings"
	"testing"
)

// The palette's static list covers tab navigation and refresh. Theme, language
// and CSV export are header/footer actions a reader reaches for by name; they
// belong in the same list.
func TestCommandPaletteOffersThemeLanguageAndExport(t *testing.T) {
	page := readEmbeddedAsset(t, "assets/index.html")
	for _, id := range []string{"cmd-toggle-theme", "cmd-toggle-lang", "cmd-export-csv"} {
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("command palette is missing %s", id)
		}
	}
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const calls = [];
  cycleTheme = () => calls.push('theme');
  toggleLanguage = () => calls.push('lang');
  exportHistoryCSV = () => calls.push('csv');
  executeCommand('toggle-theme');
  executeCommand('toggle-lang');
  executeCommand('export-csv');
  assert.equal(JSON.stringify(calls), JSON.stringify(['theme','lang','csv']),
    'each command runs its header/footer action');
  for (const lang of ['en','zh']) {
    currentLang = lang;
    assert.notEqual(t('cmd.toggleTheme'), 'cmd.toggleTheme');
    assert.notEqual(t('cmd.toggleLang'), 'cmd.toggleLang');
  }
}
`+platformBehaviorRunScript)
}
