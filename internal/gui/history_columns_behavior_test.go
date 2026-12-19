package gui

import "testing"

// The History column chooser hides columns via the table's hide-col-N class and
// remembers the choice in the view state alongside the other filters.
func TestHistoryColumnChooserPersistsThroughViewState(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  localStorage.removeItem(VIEW_STATE_KEY);
  setHistoryHiddenColumns('');
  const table = get('history-table');
  const has = name => table.classList.contains(name);
  assert.equal(has('hide-col-1'), false, 'all columns start visible');

  setHistoryHiddenColumns('effort,key');
  assert.ok(has('hide-col-4') && has('hide-col-5'), 'chosen columns hidden');
  assert.equal(has('hide-col-1'), false, 'other columns stay visible');
  const saved = buildViewState();
  assert.equal(saved.hcols, 'effort,key', 'hidden columns are remembered');

  // The menu lists one checkbox per column, unchecked for hidden ones.
  const opts = [...get('history-columns-list').innerHTML.matchAll(/data-hcol="(\w+)"\s*(checked)?/g)];
  assert.equal(opts.length, 10, 'one option per column');
  assert.ok(opts.find(o => o[1] === 'effort')[2] === undefined, 'hidden column renders unchecked');

  // Restore: a saved hcols string re-hides the same columns on a fresh table.
  setHistoryHiddenColumns('');
  assert.equal(has('hide-col-4'), false);
  const applied = applyViewState({hcols: 'effort,key'});
  assert.equal(applied, false, 'column hiding does not change the history query');
  assert.ok(has('hide-col-4'), 'restored column is hidden');
  setHistoryHiddenColumns('');
}
`+platformBehaviorRunScript)
}
