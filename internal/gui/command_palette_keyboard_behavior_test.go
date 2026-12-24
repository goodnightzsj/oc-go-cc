package gui

import "testing"

// The palette is a combobox over a listbox of role=option rows. ArrowUp/Down
// moved the selection; Home/End did nothing, so the first or last match of a
// long result list had to be walked to. Home and End now select the first and
// last visible item.
func TestCommandPaletteHomeEndKeys(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const items = [];
  const makeClassList = () => {
    const set = new Set();
    return {
      add: (...n) => n.forEach(x => set.add(x)),
      remove: (...n) => n.forEach(x => set.delete(x)),
      toggle: (name, force) => { const on = force === undefined ? !set.has(name) : !!force; on ? set.add(name) : set.delete(name); return on; },
      contains: name => set.has(name),
    };
  };
  const makeItem = (action, index) => {
    const item = {
      id: 'cmd-' + action, dataset: {action}, classList: makeClassList(),
      setAttribute(k, v) { this[k] = v; }, scrollIntoView() {},
      querySelector: () => ({textContent: action}),
    };
    items.push(item);
    return item;
  };
  ['goto-overview', 'goto-history', 'goto-analytics', 'goto-settings'].forEach((action, i) => makeItem(action, i));
  document.querySelectorAll = selector => selector === '.command-item' ? items : [];
  document.querySelector = selector => selector === '.command-item.selected' ? items.find(i => i.classList.contains('selected')) || null : null;
  const input = document.getElementById('command-input');
  commandPaletteOpen = true;
  updateCommandList('');
  assert.equal(items.filter(i => i.classList.contains('selected')).length, 0, 'an empty query selects nothing');

  // The keydown listener is bound at load on the shim's command-input node.
  const press = key => {
    const listeners = input.listeners.keydown || [];
    for (const handler of listeners) handler({key, preventDefault(){}, target: input});
  };
  assert.ok((input.listeners.keydown || []).length > 0, 'command-input keydown listener is bound');
  press('End');
  assert.equal(items[items.length - 1].classList.contains('selected'), true, 'End selects the last item');
  assert.equal(input.getAttribute('aria-activedescendant'), 'cmd-goto-settings');
  press('Home');
  assert.equal(items[0].classList.contains('selected'), true, 'Home selects the first item');
  assert.equal(input.getAttribute('aria-activedescendant'), 'cmd-goto-overview');
  press('ArrowDown');
  assert.equal(items[1].classList.contains('selected'), true, 'arrows still step from the new position');
}
`+platformBehaviorRunScript)
}
