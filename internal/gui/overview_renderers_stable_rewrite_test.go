package gui

import "testing"

// The overview polls every 3s and re-runs these four renderers with the same
// answer. Each used to rebuild its subtree unconditionally: the charts lost
// keyboard focus on their scrub slider and rebound every listener, the daily
// spend and platform health rows churned their buttons. An unchanged answer
// must leave the DOM untouched; a changed one must still redraw.
func TestOverviewRenderersSkipIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watch = id => {
    const root = get(id);
    let writes = 0;
    let html = root.innerHTML;
    Object.defineProperty(root, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
    return () => writes;
  };

  // --- request trend chart ---
  const points = [
    {date:'2026-09-20',requests:10,error_requests:1,input_tokens:100,output_tokens:10,cache_read_tokens:5,cache_creation_tokens:1},
    {date:'2026-09-21',requests:20,error_requests:0,input_tokens:200,output_tokens:20,cache_read_tokens:9,cache_creation_tokens:2},
  ];
  AnalyticsModule.renderRequestTrend(points, 'overview-request-trend');
  let writes = watch('overview-request-trend');
  AnalyticsModule.renderRequestTrend(points, 'overview-request-trend');
  AnalyticsModule.renderRequestTrend(points.map(p => ({...p})), 'overview-request-trend');
  assert.equal(writes(), 0, 'an identical request trend must not rewrite the chart');
  AnalyticsModule.renderRequestTrend(points.map((p, i) => i === 1 ? {...p, requests: 21} : p), 'overview-request-trend');
  assert.equal(writes(), 1, 'a changed request trend redraws the chart');

  // --- token trend chart ---
  AnalyticsModule.renderTokenLines(points, 'overview-token-trend');
  writes = watch('overview-token-trend');
  AnalyticsModule.renderTokenLines(points, 'overview-token-trend');
  AnalyticsModule.renderTokenLines(points.map(p => ({...p})), 'overview-token-trend');
  assert.equal(writes(), 0, 'an identical token trend must not rewrite the chart');
  AnalyticsModule.renderTokenLines(points.map((p, i) => i === 1 ? {...p, input_tokens: 201} : p), 'overview-token-trend');
  assert.equal(writes(), 1, 'a changed token trend redraws the chart');

  // --- platform health rows ---
  const providers = [
    {provider:'opencode-go', requests:10, known_requests:10, success_rate:1, avg_latency_ms:100, fallback_rate:0},
    {provider:'cline-pass', requests:5, known_requests:5, success_rate:0.8, avg_latency_ms:200, fallback_rate:10},
  ];
  const breakers = {'opencode-go/glm-5.2': 'closed', 'cline-pass/deepseek-v4-pro': 'open'};
  AnalyticsModule.renderPlatformHealth(providers, breakers);
  writes = watch('platform-health-rows');
  AnalyticsModule.renderPlatformHealth(providers, breakers);
  AnalyticsModule.renderPlatformHealth(providers.map(p => ({...p})), {...breakers});
  assert.equal(writes(), 0, 'an identical platform health list must not rewrite the rows');
  AnalyticsModule.renderPlatformHealth(providers, {...breakers, 'cline-pass/deepseek-v4-pro': 'half_open'});
  assert.equal(writes(), 1, 'a breaker state change rewrites the rows');

  // --- daily spend bars ---
  const days = [{date:'2026-09-21', cost_usd:1, requests:2}, {date:'2026-09-22', cost_usd:2, requests:3}];
  AnalyticsModule.renderDailySpend(days);
  writes = watch('daily-spend-bars');
  AnalyticsModule.renderDailySpend(days);
  AnalyticsModule.renderDailySpend(days.map(d => ({...d})));
  assert.equal(writes(), 0, 'an identical daily spend must not rewrite the bars');
  AnalyticsModule.renderDailySpend(days.map((d, i) => i === 1 ? {...d, cost_usd: 3} : d));
  assert.equal(writes(), 1, 'a changed daily spend rewrites the bars');
  // Empty answers also repeat every poll while the window has no spend.
  AnalyticsModule.renderDailySpend([]);
  const emptyAfter = writes();
  AnalyticsModule.renderDailySpend([]);
  assert.equal(writes(), emptyAfter, 'an identical empty daily spend is not rewritten');
  // Platform health empty path too.
  AnalyticsModule.renderPlatformHealth([], null);
  writes = watch('platform-health-rows');
  AnalyticsModule.renderPlatformHealth([], null);
  AnalyticsModule.renderPlatformHealth([], null);
  assert.equal(writes(), 0, 'an identical empty platform health list is not rewritten');
}
`+platformBehaviorRunScript)
}

// The History summary breakdown rows are drill-down buttons (role=button,
// tabindex=0). They are rebuilt on a metric switch or language change; an
// unchanged answer must not replace them and drop focus.
func TestCompactBreakdownSkipsIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const items = [
    {name:'m1', provider:'workbuddy', requests:5, tokens:100, cost_usd:1.5, unknown_cost_requests:0},
    {name:'m2', provider:'opencode-go', requests:3, tokens:60, cost_usd:0.5, unknown_cost_requests:0},
  ];
  renderCompactBreakdown('history-model-breakdown', items, 'model');
  const root = get('history-model-breakdown');
  let writes = 0;
  let html = root.innerHTML;
  Object.defineProperty(root, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
  renderCompactBreakdown('history-model-breakdown', items, 'model');
  renderCompactBreakdown('history-model-breakdown', items.map(i => ({...i})), 'model');
  assert.equal(writes, 0, 'an identical breakdown must not rewrite the rows');
  renderCompactBreakdown('history-model-breakdown', [{...items[0], requests:6}, items[1]], 'model');
  assert.equal(writes, 1, 'a changed figure rewrites the rows');
  renderCompactBreakdown('history-model-breakdown', [], 'model');
  const afterEmpty = writes;
  renderCompactBreakdown('history-model-breakdown', [], 'model');
  assert.equal(writes, afterEmpty, 'an identical empty state is not rewritten');
}
`+platformBehaviorRunScript)
}

// The model-count list is rebuilt from the 3s metrics poll; an identical
// count map must not rewrite it.
func TestModelListSkipsIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const list = document.getElementById('model-list');
  renderModelList({ 'm1': 10, 'm2': 3 });
  let writes = 0;
  let html = list.innerHTML;
  Object.defineProperty(list, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
  renderModelList({ 'm1': 10, 'm2': 3 });
  renderModelList({ 'm2': 3, 'm1': 10 });
  assert.equal(writes, 0, 'an identical model list must not rewrite the rows');
  renderModelList({ 'm1': 11, 'm2': 3 });
  assert.equal(writes, 1, 'a changed count rewrites the rows');
  renderModelList({});
  const afterEmpty = writes;
  renderModelList({});
  assert.equal(writes, afterEmpty, 'an identical empty state is not rewritten');
}
`+platformBehaviorRunScript)
}

// The Analytics tab re-renders on every 3s poll while it is visible. Its model
// rows are drill-down buttons (tabindex=0) and the period/price tables are
// plain rows; an identical answer must leave each table alone.
func TestAnalyticsTablesSkipIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watch = id => {
    const root = get(id);
    let writes = 0;
    let html = root.innerHTML;
    Object.defineProperty(root, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
    return () => writes;
  };
  const models = [
    {model:'m1', provider:'workbuddy', requests:5, input_tokens:10, output_tokens:20, cache_read_tokens:3, cache_creation_tokens:1, cost_usd:1.5, unknown_cost_requests:0},
    {model:'m2', provider:'opencode-go', requests:3, input_tokens:5, output_tokens:7, cost_usd:0.5, unknown_cost_requests:0},
  ];
  AnalyticsModule.renderModelTable(models);
  let writes = watch('analytics-model-tbody');
  AnalyticsModule.renderModelTable(models);
  AnalyticsModule.renderModelTable(models.map(m => ({...m})));
  assert.equal(writes(), 0, 'an identical model table must not rewrite the rows');
  AnalyticsModule.renderModelTable(models.map((m, i) => i === 0 ? {...m, requests: 6} : m));
  assert.equal(writes(), 1, 'a changed model row rewrites the table');

  const points = [
    {date:'2026-09-20',requests:10,error_requests:1,known_requests:10,input_tokens:100,output_tokens:10,cache_read_tokens:5,cache_creation_tokens:1,cost_usd:1,unknown_cost_requests:0},
    {date:'2026-09-21',requests:20,error_requests:0,known_requests:20,input_tokens:200,output_tokens:20,cache_read_tokens:9,cache_creation_tokens:2,cost_usd:2,unknown_cost_requests:0},
  ];
  AnalyticsModule.renderPeriodTable(points);
  writes = watch('analytics-period-tbody');
  AnalyticsModule.renderPeriodTable(points);
  AnalyticsModule.renderPeriodTable(points.map(p => ({...p})));
  assert.equal(writes(), 0, 'an identical period table must not rewrite the rows');
  AnalyticsModule.renderPeriodTable(points.map((p, i) => i === 1 ? {...p, requests: 21} : p));
  assert.equal(writes(), 1, 'a changed period row rewrites the table');

  const prices = {tables: {workbuddy: {rules: 12, reference_only: true}, 'opencode-go': {rules: 30, live: true, refreshed_at: new Date().toISOString()}}};
  AnalyticsModule.renderPriceTables(prices);
  writes = watch('price-tables-tbody');
  let metaWrites = 0;
  const meta = get('price-tables-meta');
  const oldText = Object.getOwnPropertyDescriptor(meta, 'textContent');
  let metaText = meta.textContent;
  Object.defineProperty(meta, 'textContent', {configurable: true, get: () => metaText, set: v => { metaWrites++; metaText = String(v); }});
  AnalyticsModule.renderPriceTables(prices);
  AnalyticsModule.renderPriceTables({tables: {...prices.tables}});
  assert.equal(writes(), 0, 'an identical price table must not rewrite the rows');
  assert.equal(metaWrites, 0, 'an identical price meta line is not rewritten');
  AnalyticsModule.renderPriceTables({tables: {...prices.tables, workbuddy: {rules: 13, reference_only: true}}});
  assert.equal(writes(), 1, 'a changed price table rewrites the rows');
  if (oldText) Object.defineProperty(meta, 'textContent', oldText);
}
`+platformBehaviorRunScript)
}

// The Performance tab refreshes every 6s; its rows are drill-down buttons
// (drill-row, tabindex=0). An identical answer must leave the table, the
// summary strip and the percentile guide untouched.
func TestPerformanceTablesSkipIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watch = id => {
    const root = get(id);
    let writes = 0;
    let html = root.innerHTML;
    Object.defineProperty(root, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
    return () => writes;
  };
  lastCircuitBreakers = null;
  PerfModule.sortField = 'count';
  PerfModule.sortDir = 'desc';
  PerfModule.data = [
    {provider:'opencode-go', model:'perfect', count:10, success:10, failed:0, avg_ms:900, p50_ms:800, p90_ms:900, p99_ms:950},
    {provider:'opencode-go', model:'shaky', count:10, success:8, failed:2, avg_ms:900, p50_ms:800, p90_ms:900, p99_ms:950},
  ];
  PerfModule.render();
  const bodyWrites = watch('perf-tbody');
  const summaryWrites = watch('perf-summary');
  const guideWrites = watch('perf-guide');
  PerfModule.render();
  PerfModule.render();
  assert.equal(bodyWrites(), 0, 'an identical perf table must not rewrite the rows');
  assert.equal(summaryWrites(), 0, 'an identical perf summary must not be rewritten');
  assert.equal(guideWrites(), 0, 'an identical perf guide must not be rewritten');
  PerfModule.data = [{...PerfModule.data[0], success: 9, failed: 1}, PerfModule.data[1]];
  PerfModule.render();
  assert.equal(bodyWrites(), 1, 'a changed perf row rewrites the table');
  assert.equal(summaryWrites(), 1, 'a changed success rate rewrites the summary');
}
`+platformBehaviorRunScript)
}

// The History tab re-renders its pager, count and advanced-filter badge on
// every 3s poll; #history-count and #history-advanced-count are aria-live, so
// an identical text must not be assigned again (a screen reader would repeat
// it). The same holds for the summary cells on a metric switch.
func TestHistoryLiveRegionsSkipIdenticalTextWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  historyTotal = 120; historySize = 50; historyPage = 2;
  renderHistoryPager();
  let pageWrites = watchText('history-pageinfo');
  renderHistoryPager();
  renderHistoryPager();
  assert.equal(pageWrites(), 0, 'an unchanged page counter must not be rewritten');
  historyPage = 3;
  renderHistoryPager();
  assert.equal(pageWrites(), 1, 'a changed page counter is rewritten');
  historyPage = 2;

  const countWrites = watchText('history-count');
  allHistory = [];
  renderHistory();
  const afterFirst = countWrites();
  assert.equal(afterFirst, 1, 'first render writes the count');
  renderHistory();
  renderHistory();
  assert.equal(countWrites(), 1, 'an identical count is not rewritten (aria-live would repeat)');

  const advWrites = watchText('history-advanced-count');
  syncAdvancedFilters(false);
  const advAfterFirst = advWrites();
  syncAdvancedFilters(false);
  syncAdvancedFilters(false);
  assert.equal(advWrites(), advAfterFirst, 'an unchanged advanced-filter count is not rewritten');
  get('model-filter').value = 'm1';
  syncAdvancedFilters(false);
  assert.equal(advWrites(), advAfterFirst + 1, 'a new advanced filter updates the count');
  get('model-filter').value = '';

  const summary = {
    total_requests: 2, success_rows: 2, success_rate: 1,
    total_tokens: 10, input_tokens: 6, output_tokens: 4,
    cache_read_tokens: 0, cache_creation_tokens: 0,
    cost_usd: 0.1, unknown_cost_requests: 0,
    models: [], providers: [], scenarios: [],
  };
  renderHistorySummary(summary);
  const reqWrites = watchText('history-summary-requests');
  renderHistorySummary(summary);
  assert.equal(reqWrites(), 0, 'an identical summary cell is not rewritten');
  renderHistorySummary({...summary, total_requests: 3});
  assert.equal(reqWrites(), 1, 'a changed summary cell is rewritten');
}
`+platformBehaviorRunScript)
}

// The Quota tab polls every 3s; renderLocalUsage re-assigns text to the same
// cells, and some of them are read by the quota meta live region. Identical
// values must not be written again.
func TestQuotaLocalUsageSkipsIdenticalTextWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  QuotaModule.provider = 'opencode-go';
  QuotaModule.localError = '';
  QuotaModule.localView = {summary:{total_requests:5, input_tokens:10, output_tokens:20, cache_read_tokens:0, cache_creation_tokens:0, unknown_cost_requests:0, est_cost_usd:1.5}, models:[]};
  QuotaModule.renderLocalUsage();
  const costWrites = watchText('quota-local-cost');
  const reqWrites = watchText('quota-local-requests');
  QuotaModule.renderLocalUsage();
  QuotaModule.renderLocalUsage();
  assert.equal(costWrites(), 0, 'an identical local cost must not be rewritten');
  assert.equal(reqWrites(), 0, 'an identical local request count must not be rewritten');
  QuotaModule.localView = {summary:{...QuotaModule.localView.summary, total_requests:6}, models:[]};
  QuotaModule.renderLocalUsage();
  assert.equal(reqWrites(), 1, 'a changed local request count is rewritten');

}
`+platformBehaviorRunScript)
}

// renderHistoryPager calls syncViewState every 3s poll; when the serialized
// view already matches what is stored, no localStorage write is issued.
func TestSyncViewStateSkipsIdenticalStoreWrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  localStorage.removeItem(VIEW_STATE_KEY);
  historyTotal = 450; historySize = 50; historyPage = 2;
  const realSet = localStorage.setItem;
  let writes = 0;
  localStorage.setItem = (k, v) => { writes++; realSet(k, v); };
  renderHistoryPager();
  const first = writes;
  assert.equal(first, 1, 'first poll writes the view state');
  renderHistoryPager();
  renderHistoryPager();
  assert.equal(writes, first, 'identical view state must not be rewritten');
  historyPage = 3;
  renderHistoryPager();
  assert.equal(writes, first + 1, 'a changed page rewrites the view state');
  localStorage.setItem = realSet;
  localStorage.removeItem(VIEW_STATE_KEY);
  historyPage = 1;
}
`+platformBehaviorRunScript)
}

// #config-change-count and #fp-run-hint are aria-live; updateConfigChangeCount
// runs on every field event and language switch, and the fingerprint poll
// re-renders every 1.5s. Identical sentences must not be re-assigned.
func TestSettingsAndFingerprintLiveRegionsSkipIdenticalTextWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  currentProxyConfig = {};
  updateConfigChangeCount();
  const cfgWrites = watchText('config-change-count');
  updateConfigChangeCount();
  updateConfigChangeCount();
  assert.equal(cfgWrites(), 0, 'an unchanged config-change sentence must not be rewritten');
  currentProxyConfig = null;
  updateConfigChangeCount();
  assert.equal(cfgWrites(), 1, 'a changed sentence is rewritten');

  FingerprintModule.current = {status:'running', report:{requested_rounds:4, rounds:[{},{},{}]}};
  FingerprintModule.render();
  const hintWrites = watchText('fp-run-hint');
  FingerprintModule.render();
  FingerprintModule.render();
  assert.equal(hintWrites(), 0, 'an unchanged fingerprint run hint must not be rewritten');
  FingerprintModule.current = {status:'running', report:{requested_rounds:4, rounds:[{},{},{},{}]}};
  FingerprintModule.render();
  assert.equal(hintWrites(), 1, 'a changed round count rewrites the hint');
  FingerprintModule.current = null;
}
`+platformBehaviorRunScript)
}

// The 3s Overview render writes each metric, delta caption, daily-spend note
// and generated caption unconditionally. An identical poll must leave them
// untouched (no text reassignment, no value-flash restart); a changed value
// must still be written.
func TestOverviewMetricTextsSkipIdenticalWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  const summary = {
    total_requests: 120, known_requests: 120, success_rate: 0.95,
    input_tokens: 50, output_tokens: 10, cache_read_tokens: 40, cache_creation_tokens: 0,
    est_cost_usd: 2, unknown_cost_requests: 0,
  };
  const previous = {
    total_requests: 100, known_requests: 100, success_rate: 0.90,
    input_tokens: 30, output_tokens: 10, cache_read_tokens: 60, cache_creation_tokens: 0,
    est_cost_usd: 1.5, unknown_cost_requests: 0,
  };
  const data = () => ({summary: {...summary}, previous: {...previous}, today: {...summary}, retained: {...summary}, last_minute: {...summary}});
  renderOverviewUsage(data(), [], {});
  const totalWrites = watchText('m-total');
  const deltaWrites = watchText('m-total-delta');
  const noteWrites = watchText('m-tokens-note');
  renderOverviewUsage(data(), [], {});
  renderOverviewUsage(data(), [], {});
  assert.equal(totalWrites(), 0, 'an identical metric value must not be rewritten');
  assert.equal(deltaWrites(), 0, 'an identical delta caption must not be rewritten');
  assert.equal(noteWrites(), 0, 'an identical metric note must not be rewritten');
  const changed = data();
  changed.summary.total_requests = 130;
  renderOverviewUsage(changed, [], {});
  assert.equal(totalWrites(), 1, 'a changed total is rewritten');
  assert.equal(deltaWrites(), 1, 'a changed delta is rewritten');
  assert.ok(get('m-total').classList.contains('value-flash'), 'a changed value still flashes');
  // The first render after a flash re-flash is an identical render: the class
  // stays from the change above, and no write happens.
  renderOverviewUsage(changed, [], {});
  assert.equal(totalWrites(), 1, 'the repeat of the changed answer is not rewritten again');

  // Daily spend note and total.
  const days = [{date:'2026-09-21', cost_usd:1, requests:2}, {date:'2026-09-22', cost_usd:2, requests:3}];
  AnalyticsModule.renderDailySpend(days);
  const spendNote = watchText('daily-spend-note');
  const spendTotal = watchText('daily-spend-total');
  AnalyticsModule.renderDailySpend(days);
  assert.equal(spendNote(), 0, 'an identical daily-spend note must not be rewritten');
  assert.equal(spendTotal(), 0, 'an identical daily-spend total must not be rewritten');
  AnalyticsModule.renderDailySpend([...days.slice(0, 1)]);
  assert.equal(spendNote(), 1, 'a changed daily-spend note is rewritten');
  assert.equal(spendTotal(), 1, 'a changed daily-spend total is rewritten');

  // Distribution count caption and the analytics generated line.
  AnalyticsModule.renderDistribution('overview-provider-distribution',
    [{provider:'opencode-go', requests:3, input_tokens:10, output_tokens:5, cache_read_tokens:0, cache_creation_tokens:0, est_cost_usd:1, unknown_cost_requests:0}],
    'requests', 'provider');
  const countWrites = watchText('overview-provider-distribution-count');
  AnalyticsModule.renderDistribution('overview-provider-distribution',
    [{provider:'opencode-go', requests:3, input_tokens:10, output_tokens:5, cache_read_tokens:0, cache_creation_tokens:0, est_cost_usd:1, unknown_cost_requests:0}],
    'requests', 'provider');
  assert.equal(countWrites(), 0, 'an identical distribution count caption is not rewritten');
}
`+platformBehaviorRunScript)
}

// The Analytics tab's KPI figures, retained-range caption and period count were
// written with plain textContent on every 3s poll. Identical answers must not
// be rewritten; a changed answer must still update the same node.
func TestAnalyticsKpiTextsSkipIdenticalWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  const summary = {
    total_requests: 7, known_requests: 7, success_rate: 1,
    input_tokens: 10, output_tokens: 7, cache_read_tokens: 0, cache_creation_tokens: 0,
    est_cost_usd: 1.5, unknown_cost_requests: 0,
  };
  AnalyticsModule.renderKPIs({summary: {...summary}});
  const reqWrites = watchText('kpi-requests');
  const tokenWrites = watchText('kpi-tokens');
  const costWrites = watchText('kpi-cost');
  AnalyticsModule.renderKPIs({summary: {...summary}});
  AnalyticsModule.renderKPIs({summary: {...summary}});
  assert.equal(reqWrites(), 0, 'an identical KPI request count is not rewritten');
  assert.equal(tokenWrites(), 0, 'an identical KPI token count is not rewritten');
  assert.equal(costWrites(), 0, 'an identical KPI cost is not rewritten');
  AnalyticsModule.renderKPIs({summary: {...summary, total_requests: 8}});
  assert.equal(reqWrites(), 1, 'a changed KPI request count is rewritten');

  get('analytics-end').value = '2026-11-02';
  get('analytics-start').value = '2026-11-01';
  AnalyticsModule.renderRetainedRange({}, new URLSearchParams('from=2026-11-01T00:00:00Z&to=2026-11-03T00:00:00Z'));
  const rangeWrites = watchText('analytics-retained-range');
  AnalyticsModule.renderRetainedRange({}, new URLSearchParams('from=2026-11-01T00:00:00Z&to=2026-11-03T00:00:00Z'));
  assert.equal(rangeWrites(), 0, 'an identical retained-range caption is not rewritten');

  AnalyticsModule.renderPeriodTable([{date:'2026-11-01', requests:1, known_requests:1, error_requests:0, input_tokens:1, output_tokens:1, cache_read_tokens:0, cache_creation_tokens:0}]);
  const periodWrites = watchText('analytics-period-count');
  AnalyticsModule.renderPeriodTable([{date:'2026-11-01', requests:1, known_requests:1, error_requests:0, input_tokens:1, output_tokens:1, cache_read_tokens:0, cache_creation_tokens:0}]);
  assert.equal(periodWrites(), 0, 'an identical analytics period count is not rewritten');
  AnalyticsModule.renderPeriodTable([]);
  assert.equal(periodWrites(), 1, 'a changed analytics period count is rewritten');
}
`+platformBehaviorRunScript)
}

// The status header, port line and catalog-age caption are refreshed by the 3s
// core poll. Identical answers must not be rewritten; a state change must.
func TestCorePollTextsSkipIdenticalWrites(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watchText = id => {
    const el = get(id);
    let writes = 0;
    let text = el.textContent;
    Object.defineProperty(el, 'textContent', {configurable: true, get: () => text, set: v => { writes++; text = String(v); }});
    return () => writes;
  };
  const metrics = running => ({proxy_running: running, connected_to_existing: false, port: 3456, model_counts: {}});
  const clock = 100000;
  const setJSON = (value) => { fetch = async () => ({ok: true, json: async () => value}); };
  setJSON(metrics(true));
  await refreshServiceStatus();
  const statusWrites = watchText('status-text');
  const portWrites = watchText('port-info');
  await refreshServiceStatus();
  await refreshServiceStatus();
  assert.equal(statusWrites(), 0, 'an identical status label is not rewritten');
  assert.equal(portWrites(), 0, 'an identical port line is not rewritten');
  setJSON(metrics(false));
  await refreshServiceStatus();
  assert.equal(statusWrites(), 1, 'a changed status label is rewritten');
  assert.equal(portWrites(), 0, 'the port line is still untouched by a status change');

  setJSON({synced: true, age_seconds: 20});
  await refreshCatalogAge();
  const ageWrites = watchText('catalog-age');
  await refreshCatalogAge();
  assert.equal(ageWrites(), 0, 'an identical catalog-age caption is not rewritten');
  setJSON({synced: true, age_seconds: 90});
  await refreshCatalogAge();
  assert.equal(ageWrites(), 1, 'a changed catalog-age caption is rewritten');
}
`+platformBehaviorRunScript)
}

// The Quota tab re-renders on a 20s poll and on every loading toggle. Its
// account cards, the model-limits table and the links row were written with
// plain innerHTML every time; an identical answer must leave them alone so a
// reader's text selection inside the figures survives, while a changed answer
// must still redraw.
func TestQuotaContainersSkipIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const watch = id => {
    const root = get(id);
    let writes = 0;
    let html = root.innerHTML;
    Object.defineProperty(root, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
    return () => writes;
  };
  const account = {key_hint:'masked-go', report:{plan:'go-plan', weekly:{has_percent:true,used_percent:25,used_dollars:5,limit_dollars:20}}};
  QuotaModule.provider = 'opencode-go';
  QuotaModule.view = {provider:'opencode-go', status:'available', source:'upstream_api', accounts:[account], links:[]};
  QuotaModule.loading = false;
  QuotaModule.render();
  const accountWrites = watch('quota-accounts');
  QuotaModule.render();
  QuotaModule.render();
  assert.equal(accountWrites(), 0, 'an identical quota account answer must not rebuild the cards');
  QuotaModule.view = {provider:'opencode-go', status:'available', source:'upstream_api',
    accounts:[{...account, report:{...account.report, weekly:{...account.report.weekly, used_percent:40}}}], links:[]};
  QuotaModule.render();
  assert.equal(accountWrites(), 1, 'a changed account answer rebuilds the cards');

  QuotaModule.renderModelLimits({model_usage:[{model:'m1', used_usd:1.25, allowance_usd:10, percent:12.5}], accounts:[account]});
  const limitWrites = watch('quota-model-limits');
  QuotaModule.renderModelLimits({model_usage:[{model:'m1', used_usd:1.25, allowance_usd:10, percent:12.5}], accounts:[account]});
  assert.equal(limitWrites(), 0, 'an identical model-limits table must not be rewritten');
  QuotaModule.renderModelLimits({model_usage:[{model:'m1', used_usd:2.5, allowance_usd:10, percent:25}], accounts:[account]});
  assert.equal(limitWrites(), 1, 'a changed model-limits table is rewritten');

  QuotaModule.view = {provider:'opencode-go', status:'available', accounts:[account],
    links:[{kind:'docs', url:'https://commandcode.ai/docs'}]};
  QuotaModule.render();
  const linkWrites = watch('quota-links');
  QuotaModule.render();
  assert.equal(linkWrites(), 0, 'an identical links row must not be rewritten');
  assert.equal(get('quota-links').hidden, false);
}
`+platformBehaviorRunScript)
}

// The 3s core poll re-syncs three checkboxes (proxy, autostart, notify) with
// the same boolean on every tick. Assigning an unchanged value is skipped.
func TestCorePollCheckboxesSkipIdenticalSync(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const proxy = get('toggle-proxy'), autostart = get('toggle-autostart'), notify = get('toggle-notify');
  const watch = el => {
    let writes = 0;
    let checked = el.checked;
    Object.defineProperty(el, 'checked', {configurable: true, get: () => checked, set: v => { writes++; checked = !!v; }});
    return () => writes;
  };
  fetch = async url => {
    if (url === '/api/metrics') return {ok: true, json: async () => ({proxy_running: true, connected_to_existing: false, port: 3456, model_counts: {}})};
    return {ok: true, json: async () => ({autostart: true, notify: false})};
  };
  proxy.checked = true; autostart.checked = true; notify.checked = false;
  const pw = watch(proxy), aw = watch(autostart), nw = watch(notify);
  await refreshServiceStatus();
  await refreshConfig();
  await refreshServiceStatus();
  await refreshConfig();
  assert.equal(pw(), 0, 'an identical proxy checkbox state is not re-assigned');
  assert.equal(aw(), 0, 'an identical autostart checkbox state is not re-assigned');
  assert.equal(nw(), 0, 'an identical notify checkbox state is not re-assigned');
  fetch = async url => {
    if (url === '/api/metrics') return {ok: true, json: async () => ({proxy_running: false, connected_to_existing: false, port: 3456, model_counts: {}})};
    return {ok: true, json: async () => ({autostart: false, notify: true})};
  };
  await refreshServiceStatus();
  await refreshConfig();
  assert.equal(pw(), 1, 'a changed proxy state is applied');
  assert.equal(proxy.checked, false);
  assert.equal(aw(), 1, 'a changed autostart state is applied');
  assert.equal(nw(), 1, 'a changed notify state is applied');
}
`+platformBehaviorRunScript)
}
