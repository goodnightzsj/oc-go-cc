package gui

import "testing"

// The command palette, the history detail dialog and the shortcuts sheet are
// all aria-modal. Each one used to open with focus left wherever it was (or,
// for the palette, with focus dropped because the overlay was still
// visibility:hidden), so a keyboard reader was typing into the page behind the
// dialog and Tab walked out of it. These checks drive the real keydown
// listeners through the shim and assert where focus actually lands.
func TestOverlaysOwnTheKeyboard(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
const docListeners = {};
context.document.addEventListener = (type, handler) => (docListeners[type] ||= []).push(handler);
context.document.dispatchEvent = event => { for (const handler of docListeners[event.type] || []) handler(event); };
async function checks() {
  const active = () => document.activeElement;
  const keydown = (key, shiftKey = false) => {
    let prevented = false;
    document.dispatchEvent({type:'keydown', key, shiftKey, preventDefault(){prevented = true}});
    return prevented;
  };
  const focusable = id => {
    const el = document.getElementById(id);
    el.disabled = false;
    el.offsetParent = {};
    el.tagName = 'BUTTON';
    return el;
  };
  const get = id => document.getElementById(id);
  const palette = get('command-palette');
  const input = get('command-input');
  const item = get('cmd-goto-history');
  item.querySelector = () => get('cmd-goto-history-label');
  get('cmd-goto-history-label').textContent = 'Go to History';
  // The shim's querySelectorAll has no tree, so the palette's own container
  // answers for itself: its focusables, and the [data-focus-trap] sweep that
  // decides which overlay is on top.
  palette.querySelectorAll = () => [input];
  palette.contains = el => el === palette || el === input;
  document.querySelectorAll = selector => selector === '.command-item' ? [item] : selector === '[data-focus-trap]' ? [palette] : [];
  document.querySelector = () => null;

  // Palette: opening focuses the input even though the overlay transitions
  // visibility; without the inline transition the focus call is dropped.
  openCommandPalette();
  assert.equal(active(), input, 'the command palette must take focus into its input');
  assert.equal(palette.style.transition, '', 'the visibility neutraliser must not linger');
  assert.equal(input.getAttribute('aria-expanded'), 'true');
  assert.equal(keydown('Tab'), true, 'Tab inside the palette must be handled');
  assert.equal(active(), input, 'the single focusable is both first and last, so Tab stays on it');
  closeCommandPalette();
  assert.equal(input.getAttribute('aria-expanded'), 'false');

  // Closing restores focus only to a target that is still on screen. A goto-*
  // command hides the tab the palette was opened from; focusing that hidden
  // node drops focus to <body>, so the page's main region takes it instead.
  const opener = get('opener');
  opener.getClientRects = () => [{}];
  commandPaletteReturnFocus = opener;
  closeCommandPalette();
  assert.equal(active(), opener, 'a visible opener regains focus');
  opener.getClientRects = () => [];
  get('btn-header-search').getClientRects = () => [];
  commandPaletteReturnFocus = opener;
  closeCommandPalette();
  assert.equal(active(), get('main-content'), 'a hidden opener hands focus to main content when no header search is shown');
  const headerSearch = get('btn-header-search');
  headerSearch.getClientRects = () => [{}];
  commandPaletteReturnFocus = opener;
  closeCommandPalette();
  assert.equal(active(), headerSearch, 'with the header search visible, focus lands on it');
  // An opener that is the document body (nothing focused when Cmd+K was
  // pressed) is not a real target: focusing body is a no-op.
  const body = {tagName:'BODY', isConnected:true, getClientRects:() => [{}], focus(){ document.activeElement = this; }};
  document.body = body;
  commandPaletteReturnFocus = body;
  closeCommandPalette();
  assert.equal(active(), headerSearch, 'body is never a focus target; the header search takes focus instead');
  commandPaletteReturnFocus = null;

  // History dialog (native <dialog>, no .visible class): Tab on the last
  // control wraps to the first, and focus outside the dialog is pulled in.
  const dialog = get('history-modal');
  dialog.tagName = 'DIALOG';
  dialog.open = true;
  dialog.contains = el => el === dialog || el === get('modal-close') || el === get('history-copy');
  dialog.querySelectorAll = () => [focusable('modal-close'), focusable('history-copy')];
  document.querySelectorAll = selector => selector === '[data-focus-trap]' ? [palette, dialog] : [];
  openHistoryModal('detail.title');
  get('history-copy').focus();
  assert.equal(keydown('Tab'), true, 'Tab on the last dialog control must wrap');
  assert.equal(active(), get('modal-close'), 'Tab must wrap to the first control');
  get('modal-close').focus();
  assert.equal(keydown('Tab', true), true, 'Shift+Tab on the first control must wrap');
  assert.equal(active(), get('history-copy'), 'Shift+Tab must wrap to the last control');
  // Park focus on a node outside the dialog (restoring its own focus method,
  // which the line above replaced to land on the outside node).
  delete active().focus;
  document.activeElement = get('outside');
  assert.equal(keydown('Tab'), true, 'Tab from outside an open dialog must be pulled in');
  assert.equal(active(), get('modal-close'), 'focus outside the dialog must move into it');

  // A closed dialog owns nothing.
  dialog.open = false;
  assert.equal(keydown('Tab'), false, 'a closed dialog must not trap the keyboard');

  // Shortcuts sheet: same trap, its own controls. The sheet is a const the
  // page captured at load, so the shim configures that node directly; it is
  // not opened until here, so trapModalFocus still installs its listener.
  const sheet = get('shortcuts-modal');
  sheet.tagName = 'DIALOG';
  sheet.open = false;
  sheet.showModal = () => { sheet.open = true; };
  // Closing a native <dialog> fires close; the page's own listener there
  // only restores focus, which the shim's node does not model.
  sheet.close = () => { sheet.open = false; sheet.emit('close'); };
  sheet.contains = el => el === sheet || el === get('shortcuts-close');
  sheet.querySelectorAll = () => [focusable('shortcuts-close')];
  document.querySelectorAll = selector => selector === '[data-focus-trap]' ? [sheet] : [];
  openShortcuts();
  assert.equal(sheet.open, true, 'the shortcuts sheet must open');
  assert.equal(keydown('Tab'), true, 'the shortcuts sheet must trap Tab');
  assert.equal(active(), get('shortcuts-close'), 'the shortcuts sheet takes focus on its close control');
  closeShortcuts();
  assert.equal(sheet.open, false, 'the shortcuts sheet must close');
  document.querySelectorAll = selector => selector === '[data-focus-trap]' ? [] : [];
  assert.equal(keydown('Tab'), false, 'no open overlay means no trap');
}
`+platformBehaviorRunScript)
}
