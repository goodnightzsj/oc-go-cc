package gui

import "testing"

// The palette searches data the page already holds, not only its own commands:
// typing a model name lists the models in the current overview window and the
// recent requests that mention it. A model row drills to History filtered to
// that model (the same action as a distribution row); a request row opens that
// request. No request is issued by the palette itself.
func TestCommandPaletteSearchesHeldData(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const get = id => document.getElementById(id);
  for (const id of VIEW_CONTROLS.platform) {
    get(id).options = ['', ...visiblePlatforms].map(value => ({value, disabled:false}));
  }
  captureViewDefaults();
  const dynamic = get('command-list-dynamic');
  lastModelCounts = {'global:deepseek-v4.1-flash': 60, 'kimi-k2.6': 12};
  lastOverviewView = {data: {
    models: [
      {model: 'global:deepseek-v4.1-flash', provider: 'workbuddy', requests: 60},
      {model: 'kimi-k2.6', provider: 'commandcode', requests: 12},
    ],
    recent: [
      {id: 'req-1', model: 'global:deepseek-v4.1-flash', provider: 'workbuddy', success: true, outcome_known: true, start_time: new Date(Date.now() - 60000).toISOString()},
      {id: 'req-2', model: 'kimi-k2.6', provider: 'commandcode', success: false, outcome_known: true, start_time: new Date(Date.now() - 3600000).toISOString()},
    ],
  }};

  // An empty query is a menu, not a search: no data section.
  updateCommandList('');
  assert.equal(dynamic.hidden, true, 'an empty palette shows no data section');
  assert.equal(dynamic.innerHTML, '');

  // A model name matches its model row and its recent requests.
  updateCommandList('deepseek');
  assert.equal(dynamic.hidden, false, 'a query with matches shows the data section');
  assert.ok(dynamic.innerHTML.includes('data-action="filter-model"'), 'the matching model is offered');
  assert.ok(dynamic.innerHTML.includes('global:deepseek-v4.1-flash'), 'the model id is shown');
  assert.ok(!dynamic.innerHTML.includes('kimi-k2.6</code>'), 'a non-matching model is not offered');
  assert.ok(dynamic.innerHTML.includes('data-action="open-request"') && dynamic.innerHTML.includes('data-id="req-1"'), 'matching recent requests are offered');
  assert.ok(!dynamic.innerHTML.includes('data-id="req-2"'), 'a non-matching request is not');
  assert.ok(dynamic.innerHTML.includes('<span class="recent-dot is-ok"'), 'a request row keeps its outcome dot');

  // No match: the section hides instead of showing an empty frame.
  updateCommandList('zzz-no-such-model');
  assert.equal(dynamic.hidden, true, 'no matches hides the data section');

  // A model row drills into History filtered to that model and platform.
  const modelRow = {dataset: {action: 'filter-model', model: 'kimi-k2.6', provider: 'commandcode'}};
  executeCommand('filter-model', modelRow);
  assert.equal(activeTab, 'history', 'a model row opens History');
  assert.equal(get('model-filter').value, 'kimi-k2.6', 'the model filter is applied');
  assert.equal(historyQueryParams().get('provider'), 'commandcode', 'the platform filter follows');

  // A request row behaves like the overview feed: filtered to the record id.
  get('history-search').value = '';
  allHistory = [];
  executeCommand('open-request', {dataset: {action: 'open-request', id: 'req-9'}});
  assert.equal(get('history-search').value, 'req-9', 'a request row narrows History to that record');
}
`+platformBehaviorRunScript)
}
