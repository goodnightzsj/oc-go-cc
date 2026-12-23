package gui

import "testing"

// The history page size is a stored view-state preference (VIEW_CONTROLS.size),
// so a reload restores it with a change event. Its change handler called
// refreshHistory() unconditionally, unlike the other history controls whose
// handler (scheduleHistoryRefresh) guards on document.hidden and the active
// tab. A restored size therefore fired /api/history and /api/history/summary
// on whatever tab the page opened (overview, quota...), and so did a change
// made while another tab was showing.
func TestPageSizeChangeOffTabDoesNotQueryHistory(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const get = id => document.getElementById(id);
  const hits = () => requests.filter(u => u.pathname === '/api/history' || u.pathname === '/api/history/summary');
  assert.equal(activeTab, 'overview');
  requests.length = 0;
  get('history-page-size').value = '100';
  await get('history-page-size').dispatchEvent(new Event('change', {bubbles: true}));
  await settleView();
  assert.equal(historySize, 100, 'the page size choice is still recorded while off-tab');
  assert.equal(hits().length, 0, 'changing the page size off-tab must not query history: ' + hits().map(String).join(','));

  // On the History tab the change still loads immediately with the new size.
  get('nav-history').click();
  await settleView();
  requests.length = 0;
  get('history-page-size').value = '25';
  await get('history-page-size').dispatchEvent(new Event('change', {bubbles: true}));
  await settleView();
  const history = hits().find(u => u.pathname === '/api/history');
  assert.ok(history, 'changing the page size on the History tab loads the new page');
  assert.equal(history.searchParams.get('size'), '25', 'the new size is sent with the query');
}
`+platformBehaviorRunScript)
}

// A deep link straight to #history restores the saved page size during boot
// (applyViewState runs before activateTab) and the first history read that
// activateTab issues carries it. The boot microtask already ran in this harness
// with an empty hash, so this repeats its two steps in its order.
func TestDeepLinkToHistoryRestoresTheSavedPageSize(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  writeSavedView({size: '100'});
  activeTab = 'overview';
  historySize = 50;
  requests.length = 0;
  applyViewState(readSavedView());
  await settleView();
  assert.equal(historySize, 100, 'the restored size takes effect');
  assert.equal(requests.filter(u => u.pathname === '/api/history').length, 0,
    'restoring view state before the tab activates issues no history read');
  location.hash = '#history';
  await settleView();
  assert.equal(activeTab, 'history');
  const reads = requests.filter(u => u.pathname === '/api/history');
  assert.equal(reads.length, 1, 'activating History issues exactly one read');
  assert.equal(reads[0].searchParams.get('size'), '100', 'the first query uses the restored size');
}
`+platformBehaviorRunScript)
}
