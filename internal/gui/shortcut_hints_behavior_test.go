package gui

import (
	"strings"
	"testing"
)

// The shortcut hints are authored for macOS (⌘K, ⌘F, ⌘1…). The handler also
// accepts Ctrl, so on Windows/Linux the glyphs must read Ctrl+ instead of a
// symbol those keyboards do not have.
func TestShortcutHintsFollowPlatform(t *testing.T) {
	runPlatformBehavior(t, shortcutHintBehaviorScript)
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), "applyTranslations();\n  localizeShortcutHints();") {
		t.Error("localizeShortcutHints must run in the DOMContentLoaded handler next to applyTranslations")
	}
}

const shortcutHintBehaviorScript = platformBehaviorDOMScript + `
async function checks() {
  const cmdBtn = document.getElementById('btn-command-palette');
  cmdBtn.textContent = '⌘K'; cmdBtn.title = '⌘K';
  const searchBtn = document.getElementById('btn-header-search');
  searchBtn.title = '⌘K';
  const kbd = {_text: '⌘1', childElementCount: 0, attributes: {'aria-keyshortcuts': 'Meta+1'},
    get textContent(){ return this._text; }, set textContent(v){ this._text = String(v); },
    setAttribute(k, v){ this.attributes[k] = String(v); }, getAttribute(k){ return this.attributes[k] || null; }};
  const historyShortcut = {_text: '⌘F', childElementCount: 0,
    get textContent(){ return this._text; }, set textContent(v){ this._text = String(v); }};
  document.querySelectorAll = sel => {
    if (sel === 'kbd, .history-shortcut, #btn-command-palette') return [kbd, historyShortcut, cmdBtn];
    if (sel === '[aria-keyshortcuts]') return [kbd];
    return [];
  };

  globalThis.navigator = {platform: 'Win32'};
  localizeShortcutHints();
  assert.equal(kbd.textContent, 'Ctrl+1', 'Windows hint must read Ctrl+1');
  assert.equal(historyShortcut.textContent, 'Ctrl+F');
  assert.equal(cmdBtn.textContent, 'Ctrl+K');
  assert.equal(searchBtn.title, 'Ctrl+K');
  assert.equal(kbd.getAttribute('aria-keyshortcuts'), 'Control+1');

  kbd.textContent = '⌘1';
  globalThis.navigator = {platform: 'MacIntel'};
  localizeShortcutHints();
  assert.equal(kbd.textContent, '⌘1', 'macOS keeps the glyph');

}
` + platformBehaviorRunScript
