package gui

import (
	"fmt"
	"strings"
	"testing"
)

// The overview success-rate KPI used to be a neutral figure while the same
// number was amber on the Performance tab and in Platform health. These checks
// pin the shared grade, its reset when the data is cleared, and that Platform
// health omits an unmeasured throughput rather than printing a dangling dash.
func TestOverviewSuccessKpiSharesTheGrade(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const data = (rate, known) => ({
    summary:{total_requests:known, known_requests:known, success_rate:rate, input_tokens:10, output_tokens:5,
      cache_read_tokens:0, cache_creation_tokens:0, est_cost_usd:0.1, unknown_cost_requests:0},
    providers:[], models:[], today:{}, retained:{}, last_minute:{},
  });
  renderOverviewUsage(data(0.932, 100), [], {avg_latency_ms:35100});
  const el = get('m-success');
  assert.equal(el.textContent, '93.2%');
  assert.equal(el.className, 'metric-value warn-rate', 'the KPI must use the same amber grade as the Performance table');
  // The header latency is a plain phrase now; the separator is CSS-owned.
  assert.equal(get('overview-latency').textContent, t('analytics.avgLatency') + ' 35.1 s');
  renderOverviewUsage(data(1, 100), [], {});
  assert.equal(get('m-success').className, 'metric-value success-rate');
  renderOverviewUsage(data(0.5, 100), [], {});
  assert.equal(get('m-success').className, 'metric-value error-rate');
  // No known outcomes: a dash must stay neutral, never green.
  renderOverviewUsage(data(null, 0), [], {});
  assert.equal(get('m-success').className, 'metric-value');

  // Clearing the view must drop the grade, not keep the last colour behind a dash.
  renderOverviewUsage(data(0.932, 100), [], {});
  clearOverviewUsage();
  assert.equal(get('m-success').className, 'metric-value', 'a cleared figure must not inherit the old grade');
}
`+platformBehaviorRunScript)
}

// Platform health used to print "Average latency 35.1 s · — · 109 Upstream
// attempts" whenever the generation speed had no samples. The tooltip already
// explains the missing sample count, so the visible line drops the placeholder.
func TestPlatformHealthOmitsUnmeasuredThroughput(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  AnalyticsModule.renderPlatformHealth([
    {provider:'opencode-go', requests:109, known_requests:103, success_rate:0.932, avg_latency_ms:35100, fallback_rate:8},
  ], null);
  let html = get('platform-health-rows').innerHTML;
  const visible = html.replace(/<[^>]*>/g, '');
  assert.ok(!visible.includes('· —'), 'an unmeasured speed must not leave a dangling dash: ' + visible);
  assert.ok(visible.includes(t('analytics.avgLatency')), 'latency still shows');
  assert.ok(html.includes(t('analytics.generationThroughputHint')), 'the tooltip still explains the missing sample');

  AnalyticsModule.renderPlatformHealth([
    {provider:'workbuddy', requests:7, known_requests:7, success_rate:1, avg_latency_ms:0, generation_tokens_per_second:235, generation_samples:7},
  ], null);
  html = get('platform-health-rows').innerHTML.replace(/<[^>]*>/g, '');
  assert.ok(html.includes('235.0 tok/s'), 'a measured speed still shows in the row');
}
`+platformBehaviorRunScript)
}

// The boot microtask now reads /api/metrics once alongside the other global
// reads, so the status badge leaves "Checking…" on the first answer instead of
// waiting a full 3 s poll tick. This pins the call: remove it and the badge
// stays on its initial text until the interval fires.
func TestBootReadsProcessStatusImmediately(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  // The harness records every URL the page asked for; the boot read of
  // /api/metrics is the one that makes the header answer at once.
  const metrics = requests.filter(url => url.pathname === '/api/metrics');
  assert.equal(metrics.length, 1, 'boot must read /api/metrics once so the status badge is answered at once, got ' + metrics.length);
  const core = requests.filter(url => url.pathname === '/api/catalog/lock');
  assert.equal(core.length, 1, 'boot must not read the catalog age twice');
}
`+platformBehaviorRunScript)
}

// The analytics heading used to stack the description and the generated date on
// two lines, leaving the date's "· " prefix as a stray dot on its own line. The
// separator now comes from CSS so wrapping keeps "· Dec 20" together.
func TestAnalyticsHeadingKeepsTheSeparatorWithTheDate(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if !strings.Contains(html, `class="analytics-subline"`) {
		t.Fatal("analytics heading lost its subline wrapper")
	}
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(app), `genEl.textContent = '· '`) {
		t.Error("the generated date must not carry its own dot prefix; CSS owns it")
	}
	css := readStyleSheet(t)
	rule := cssSectionContaining(css, "#analytics-generated", "::before")
	if !strings.Contains(rule, `content: " · "`) {
		t.Errorf("the separator must be attached to the date via CSS: %q", rule)
	}
}

// Start Proxy and Stop Proxy are opposites. Opening the palette used to offer
// both regardless of the proxy's state, inviting the reader to pick a command
// that does nothing. The state-aware filter keeps only the one that applies.
func TestCommandPaletteHidesTheNoOpProxyCommand(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const item = (action, label) => {
    const el = get('cmd-' + action);
    el.dataset.action = action;
    el.querySelector = () => ({textContent: label});
    return el;
  };
  const items = [item('start-proxy', 'Start Proxy'), item('stop-proxy', 'Stop Proxy'), item('refresh', 'Refresh Data')];
  document.querySelectorAll = selector => selector === '.command-item' ? items : [];

  get('toggle-proxy').checked = true;
  updateCommandList('');
  assert.equal(get('cmd-start-proxy').classList.contains('hidden'), true, 'a running proxy must not offer Start');
  assert.equal(get('cmd-stop-proxy').classList.contains('hidden'), false, 'a running proxy offers Stop');
  assert.equal(get('cmd-refresh').classList.contains('hidden'), false, 'unrelated commands stay');

  get('toggle-proxy').checked = false;
  updateCommandList('');
  assert.equal(get('cmd-start-proxy').classList.contains('hidden'), false, 'a stopped proxy offers Start');
  assert.equal(get('cmd-stop-proxy').classList.contains('hidden'), true, 'a stopped proxy must not offer Stop');
}
`+platformBehaviorRunScript)
}

// Clicking a recent-request row must land on that request, not just on the
// History tab: the loaded record opens its detail dialog, and when it is not
// loaded yet the History tab opens filtered to the record id.
func TestRecentRowOpensTheRequestItNames(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const get = id => document.getElementById(id);
  const clickRow = id => {
    const row = {dataset: {id}, closest: sel => sel === '.recent-row' ? row : null};
    const list = get('recent-requests-list');
    for (const handler of list.listeners.click || []) handler({target: row});
  };
  allHistory = [];
  get('history-search').value = '';
  clickRow('rec-9');
  assert.equal(activeTab, 'history', 'the History tab opens');
  assert.equal(get('history-search').value, 'rec-9', 'the search narrows to the clicked record');
  assert.equal(historyQueryParams().get('search'), 'rec-9', 'the request carries the search');

  // Record already loaded from a History visit: the detail dialog opens directly.
  allHistory = [{ id: 'rec-9', model: 'glm-5.2', provider: 'opencode-go', success: true, outcome_known: true,
    details_known: true, duration_ms: 5000, start_time: '2026-12-19T00:00:00Z' }];
  get('history-search').value = 'keep-me';
  clickRow('rec-9');
  assert.equal(get('history-modal').classList.contains('visible'), true, 'a loaded record opens its detail dialog');
  assert.equal(get('history-search').value, 'keep-me', 'opening the loaded record does not rewrite the search');
  closeHistoryModal();
}
`+platformBehaviorRunScript)
}

// A breakdown row used to be a dead end: clicking a model or platform in the
// overview distribution did nothing. The rows are buttons now that open the
// History tab narrowed to that platform (and the model on a model row).
func TestDistributionRowsDrillIntoHistory(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const get = id => document.getElementById(id);
  for (const id of VIEW_CONTROLS.platform) {
    get(id).options = ['', ...visiblePlatforms].map(value => ({value, disabled:false}));
  }
  captureViewDefaults();
  const clickRow = (containerId, dataset) => {
    const row = {dataset, closest: sel => sel === '.analytics-distribution-row' ? row : null};
    const container = get(containerId);
    for (const handler of container.listeners.click || []) handler({target: row});
  };
  get('model-filter').value = 'stale-model';
  get('history-search').value = 'stale-q';
  clickRow('overview-model-distribution', {provider: 'opencode-go', model: 'glm-5.2'});
  assert.equal(activeTab, 'history', 'the History tab opens');
  assert.equal(get('provider-filter').value, 'opencode-go', 'the platform filter follows the row');
  assert.equal(get('model-filter').value, 'glm-5.2', 'the model filter follows a model row');
  assert.equal(get('history-search').value, '', 'other filters reset');

  clickRow('provider-distribution', {provider: 'commandcode', model: ''});
  assert.equal(get('provider-filter').value, 'commandcode');
  assert.equal(get('model-filter').value, '', 'a provider row clears the model filter');

  // The analytics model details table rows drill the same way.
  const tableRow = get('analytics-model-tbody');
  const row = {dataset: {provider: 'opencode-go', model: 'qwen3.6-plus'}, closest: sel => sel === '.drill-row' ? row : null};
  for (const handler of tableRow.listeners.click || []) handler({target: row});
  assert.equal(activeTab, 'history');
  assert.equal(get('model-filter').value, 'qwen3.6-plus', 'a model details row filters history to that model');
  assert.equal(get('provider-filter').value, 'opencode-go');

  // A Platform health row's platform name opens History filtered to that platform.
  get('model-filter').value = 'stale';
  const link = {dataset: {provider: 'workbuddy'}, closest: sel => sel === '.platform-health-link' ? link : null};
  const healthRows = get('platform-health-rows');
  for (const handler of healthRows.listeners.click || []) handler({target: link});
  assert.equal(activeTab, 'history');
  assert.equal(get('provider-filter').value, 'workbuddy', 'the platform health link filters history to that platform');
  assert.equal(get('model-filter').value, '', 'other filters reset');
}
`+platformBehaviorRunScript)
}

// Recent feed rows and the model details rows look and behave like buttons
// with a pointer, but were not reachable or activatable from the keyboard.
// Enter and Space on a focused row must do what a click does.
func TestRowDrillDownsWorkFromTheKeyboard(t *testing.T) {
	app, err := assets.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  const appSource = `+fmt.Sprintf("%q", app)+`;
  await bootView();
  const get = id => document.getElementById(id);
  for (const id of VIEW_CONTROLS.platform) {
    get(id).options = ['', ...visiblePlatforms].map(value => ({value, disabled:false}));
  }
  captureViewDefaults();
  const press = (containerId, row, key) => {
    let prevented = false;
    for (const handler of get(containerId).listeners.keydown || []) handler({key, target: row, preventDefault: () => { prevented = true; }});
    return prevented;
  };
  const recent = {dataset: {id: 'rec-kbd'}, closest: sel => sel === '.recent-row' ? recent : null};
  allHistory = [];
  get('history-search').value = '';
  assert.equal(press('recent-requests-list', recent, 'Tab'), false, 'other keys are left alone');
  assert.equal(press('recent-requests-list', recent, 'Enter'), true, 'Enter on a recent row is handled');
  assert.equal(activeTab, 'history', 'Enter on a recent row opens History');
  assert.equal(get('history-search').value, 'rec-kbd', 'Enter narrows to the row record');
  get('history-search').value = '';
  assert.equal(press('recent-requests-list', recent, ' '), true, 'Space on a recent row is handled');
  assert.equal(get('history-search').value, 'rec-kbd', 'Space narrows to the row record');

  const drill = {dataset: {provider: 'opencode-go', model: 'qwen3.6-plus'}, closest: sel => sel === '.drill-row' ? drill : null};
  assert.equal(press('analytics-model-tbody', drill, 'Enter'), true, 'Enter on a model details row is handled');
  assert.equal(get('model-filter').value, 'qwen3.6-plus', 'Enter on a model details row filters history');
  get('model-filter').value = '';
  assert.equal(press('quota-local-model-tbody', drill, ' '), true, 'Space on a ledger row is handled');
  assert.equal(get('model-filter').value, 'qwen3.6-plus', 'Space on a ledger row filters history');
  assert.equal(get('provider-filter').value, 'opencode-go');
  get('model-filter').value = '';
  assert.equal(press('perf-tbody', drill, 'Enter'), true, 'Enter on a Performance row is handled');
  assert.equal(get('model-filter').value, 'qwen3.6-plus', 'Enter on a Performance row filters history');
  assert.equal(get('provider-filter').value, 'opencode-go');

  // The rendered markup must put the rows in the tab order.
  assert.match(appSource, /<li class="recent-row(?:\$\{[^}]*\})?" role="button" tabindex="0"/, 'recent rows are in the tab order');
  assert.match(appSource, /class="drill-row" tabindex="0"/, 'model details rows are in the tab order');
}
`+platformBehaviorRunScript)
}

// The History tab's "Distribution details" rows narrow the same History view:
// a model row sets the model filter, a scenario row the scenario filter and a
// platform row the platform. The earlier behaviour was a row that looked like
// data but ignored clicks.
func TestHistoryBreakdownRowsNarrowTheView(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const get = id => document.getElementById(id);
  for (const id of VIEW_CONTROLS.platform) {
    get(id).options = ['', ...visiblePlatforms].map(value => ({value, disabled:false}));
  }
  captureViewDefaults();
  const click = (dimension, name) => {
    const row = {dataset: {dimension, name}, closest: sel => sel === '.compact-breakdown-row' ? row : null};
    const root = get('history-' + dimension + '-breakdown');
    for (const handler of root.listeners.click || []) handler({target: row});
  };
  click('model', 'glm-5.2');
  assert.equal(get('model-filter').value, 'glm-5.2', 'a model row sets the model filter');
  assert.equal(historyQueryParams().get('model'), 'glm-5.2');
  click('scenario', 'think');
  assert.equal(get('scenario-filter').value, 'think', 'a scenario row sets the scenario filter');
  click('provider', 'commandcode');
  assert.equal(get('provider-filter').value, 'commandcode', 'a platform row switches the platform filter');
  assert.equal(historyQueryParams().get('provider'), 'commandcode');
}
`+platformBehaviorRunScript)
}

// A history refresh queued by the view-state restore (or by leaving and
// returning to the tab within the 250ms debounce) used to fire after the first
// page load and abort it, showing the loading row again before the same data
// arrived a second time. Opening the tab must own the timer and cancel any
// 250ms debounce that was already queued.
func TestHistoryRefreshOwnsTheDebounceTimer(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const timers=new Map(); let timerID=0;
  setTimeout=(callback,ms)=>{timers.set(++timerID,{callback,ms});return timerID};
  clearTimeout=id=>timers.delete(id);
  const pending=[];
  fetch=(raw,options)=>{
    const url=new URL(raw,'http://synthetic.invalid');
    if(['/api/history','/api/history/summary','/api/history/channels'].includes(url.pathname)) {
      return new Promise((resolve,reject)=>{pending.push({url,resolve,reject});options?.signal?.addEventListener('abort',()=>reject(new Error('aborted')))});
    }
    return Promise.resolve({ok:true,json:async()=>({channels:[]})});
  };
  scheduleHistoryRefresh({type:'change'});
  assert.ok([...timers.values()].some(timer=>timer.ms===250),'the debounced filter change should queue a timer');
  document.getElementById('nav-history').click();
  await settleView();
  assert.equal([...timers.values()].filter(timer=>timer.ms===250).length,0,'opening the tab must clear a queued debounce');
  assert.ok(pending.some(p=>p.url.pathname==='/api/history'),'the tab load should be in flight');
  assert.ok(pending.every(p=>!p.url.signal?.aborted),'the page load must not be aborted by a queued timer');
  for(const p of pending) p.resolve({ok:true,json:async()=>p.url.pathname==='/api/history/channels' ? {channels:[]} : p.url.pathname==='/api/history' ? {items:[],total:0} : {total_requests:0}});
  await settleView();
}
`+platformBehaviorRunScript)
}
