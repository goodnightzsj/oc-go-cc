package gui

import "testing"

// The min-tokens floor is a view-state preference like every other history
// filter: it rides in the query, counts as a filter, and resets with the rest.
func TestHistoryMinTokensFilter(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  captureViewDefaults();
  get('min-tokens-filter').value = '131072';
  assert.equal(historyQueryParams().get('min_tokens'), '131072');
  assert.equal(historyHasFilters(), true, 'a size floor is a filter');
  assert.equal(buildViewState().mintok, '131072', 'the floor is remembered with the view');
  resetHistoryFilters(false);
  assert.equal(get('min-tokens-filter').value, '', 'reset clears the floor');
  assert.equal(historyQueryParams().get('min_tokens'), null, 'no floor is sent after reset');
}
`+platformBehaviorRunScript)
}
