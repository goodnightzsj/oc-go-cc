package gui

import "testing"

// The History tab polls every 3s. An identical answer must not rebuild the
// table (it would reset the reader's scroll and hover state); any changed
// answer, the summary metric switch or a language switch must still render.
func TestHistoryPollSkipsRebuildWhenResponseUnchanged(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  activeTab = 'history';
  const page = () => ({items:[{id:'r1',start_time:'2026-12-23T01:00:00Z',model:'m',provider:'workbuddy',success:true,streaming:false,duration_ms:12}],total:1});
  const summary = () => ({total_requests:1,success_rows:1,success_rate:1,models:[],providers:[{name:'workbuddy',requests:1,tokens:5,cost_usd:0.1}],scenarios:[]});
  fetch = async raw => {
    const path = new URL(raw,'http://synthetic.invalid').pathname;
    if (path === '/api/history/channels') return {ok:true,json:async()=>({channels:[]})};
    if (path === '/api/history') return {ok:true,json:async()=>page()};
    if (path === '/api/history/summary') return {ok:true,json:async()=>summary()};
    return {ok:true,json:async()=>({})};
  };
  clearHistoryView(true);

  await refreshHistory();
  const tbody = get('history-tbody');
  assert.ok(tbody.innerHTML.includes('data-id="r1"'), 'first answer renders the row');
  let rebuilds = 0;
  const first = tbody.innerHTML;
  Object.defineProperty(tbody, 'innerHTML', {
    configurable: true,
    get: () => first,
    set: () => { rebuilds++; },
  });

  await refreshHistory();
  assert.equal(rebuilds, 0, 'an identical poll answer must not rebuild the table');

  // Switching the breakdown metric rewrites the summary; the next poll has to
  // restore the DOM it no longer matches.
  historyBreakdownMetric = 'tokens';
  applyHistoryBreakdownMetric({dataset: {metric: 'cost'}, parentElement: {querySelectorAll: () => []}, classList: {toggle() {}}, setAttribute() {}});
  assert.equal(historyBreakdownMetric, 'cost', 'the metric switch applied');
  await refreshHistory();
  assert.equal(rebuilds, 1, 'a direct re-render must make the next poll render again');

  await refreshHistory();
  assert.equal(rebuilds, 1, 'the repeat of that answer is skipped again');

  langEpoch++;
  await refreshHistory();
  assert.equal(rebuilds, 2, 'a language switch must force a rebuild');
}
`+platformBehaviorRunScript)
}
