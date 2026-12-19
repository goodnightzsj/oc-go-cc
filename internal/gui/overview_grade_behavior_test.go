package gui

import (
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
