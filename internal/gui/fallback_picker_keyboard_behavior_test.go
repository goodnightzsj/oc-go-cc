package gui

import "testing"

// The fallback model picker's listbox keyboard handling covered ArrowUp/Down
// only; Home and End (which the CustomSelect list already honours) did nothing,
// so reaching the last of hundreds of models meant walking the list. Home and
// End now move the active row to the first and last entry.
func TestFallbackPickerHomeEndKeys(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const rows = [];
  const makeClassList = () => {
    const set = new Set();
    return {
      add: (...n) => n.forEach(x => set.add(x)),
      remove: (...n) => n.forEach(x => set.delete(x)),
      toggle: (name, force) => { const on = force === undefined ? !set.has(name) : !!force; on ? set.add(name) : set.delete(name); return on; },
      contains: name => set.has(name),
    };
  };
  const makeRow = (key, index) => {
    const r = {dataset:{key}, id:'picker-' + index, classList: makeClassList()};
    r.classList.toggle('active', index === 0);
    r.setAttribute = (k, v) => { r[k] = v; };
    r.scrollIntoView = () => {};
    rows.push(r);
    return r;
  };
  const models = ['a', 'b', 'c', 'd', 'e'].map((k, i) => ({provider:'cline-pass', model_id:k, input_per_m:1, output_per_m:2}));
  models.forEach((m, i) => makeRow(configModelKey(m), i));
  const list = document.getElementById('fallback-add-list');
  list.querySelectorAll = sel => sel === '.picker-row' ? rows : [];
  const search = document.getElementById('fallback-add-search');
  FallbackModule.availableModels = models;
  FallbackModule.chains = {default:[]};
  FallbackModule.currentScenario = 'default';

  const press = key => FallbackModule.onPickerKeydown({key, preventDefault(){}, target:{}});
  press('End');
  assert.equal(rows.findIndex(r => r.classList.contains('active')), 4, 'End must jump to the last row');
  assert.equal(search.getAttribute('aria-activedescendant'), 'picker-4', 'aria-activedescendant follows the active row');
  press('Home');
  assert.equal(rows.findIndex(r => r.classList.contains('active')), 0, 'Home must jump to the first row');
  assert.equal(search.getAttribute('aria-activedescendant'), 'picker-0');
  press('ArrowDown');
  assert.equal(rows.findIndex(r => r.classList.contains('active')), 1, 'arrows still step from the new position');
}
`+platformBehaviorRunScript)
}
