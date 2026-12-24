package gui

import "testing"

// The ClinePass channel combobox is a role=combobox input over a role=listbox
// list. ArrowUp/Down moved the active option; Home/End (which the CustomSelect
// list and command palette already honour) did nothing. They now move to the
// first and last option.
func TestChannelComboboxHomeEndKeys(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const input = get('cfg-cline-pass-channel-pin');
  const list = get('cline-pass-channel-options');
  const root = get('cline-pass-channel-combobox');
  root.contains = el => el === root || el === input || el === list;
  const options = [];
  const makeClassList = () => {
    const set = new Set();
    return {
      add: (...n) => n.forEach(x => set.add(x)),
      remove: (...n) => n.forEach(x => set.delete(x)),
      toggle: (name, force) => { const on = force === undefined ? !set.has(name) : !!force; on ? set.add(name) : set.delete(name); return on; },
      contains: name => set.has(name),
    };
  };
  ['alibaba', 'deepseek', 'deepinfra', 'novita'].forEach((channel, i) => {
    options.push({
      id: 'ch-' + i, dataset: {channel}, classList: makeClassList(),
      setAttribute(k, v) { this[k] = v; }, scrollIntoView() {},
      getAttribute(k) { return this[k] ?? null; },
    });
  });
  list.querySelectorAll = sel => sel === '[role="option"]' ? options : [];
  list.hidden = true;
  input.getBoundingClientRect = () => ({bottom: 10, top: 0});
  list.getBoundingClientRect = () => ({height: 20});
  initChannelCombobox();
  const press = key => {
    for (const handler of input.listeners.keydown || []) handler({key, isComposing: false, preventDefault(){}, target: input});
  };
  press('End');
  assert.equal(list.hidden, false, 'End opens the list when closed');
  assert.equal(input.getAttribute('aria-activedescendant'), 'ch-3', 'End selects the last option');
  press('Home');
  assert.equal(input.getAttribute('aria-activedescendant'), 'ch-0', 'Home selects the first option');
  press('ArrowDown');
  assert.equal(input.getAttribute('aria-activedescendant'), 'ch-1', 'arrows still step from the new position');
  press('Escape');
  assert.equal(list.hidden, true, 'Escape closes the list');
}
`+platformBehaviorRunScript)
}
