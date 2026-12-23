package gui

import "testing"

// The derived figures the overview gained. Each one is only worth showing if it
// refuses to answer when its inputs are missing - a runway computed from a
// zero burn rate, or a success rate over no known outcomes, would state
// something the data does not support.
//
// The DOM shim has no HTML parser, so rendered output is asserted through
// innerHTML (matching the other behavior tests) and the pure helpers are
// called directly.
func TestDashboardDerivedFigures(t *testing.T) {
	runPlatformBehavior(t, derivedFiguresScript)
}

const derivedFiguresScript = platformBehaviorDOMScript + `
async function checks() {
  const get = id => document.getElementById(id);

  // --- runway: balance divided by the platform's own burn rate ---
  // $60 left, $30 spent over 30 days = $1/day, so 60 days.
  assert.equal(runwayDays(60, 30, 30), 60, 'runway divides balance by per-day spend');
  // The same rate expressed weekly must give the same answer, or the figure
  // depends on which period the caller happened to pass.
  assert.equal(runwayDays(60, 7, 7), 60, 'runway is period-independent');
  // No burn rate means no projection - not infinity, not zero.
  assert.equal(runwayDays(60, 0, 30), null, 'a zero burn rate yields no runway');
  assert.equal(runwayDays(0, 30, 30), 0, 'an exhausted balance is zero days, not unknown');
  // A missing balance is unknown, not exhausted: Number(null) is 0, so absence
  // has to be checked before coercion or the two collapse into one claim.
  assert.equal(runwayDays(null, 30, 30), null, 'a missing balance yields no runway');
  assert.equal(runwayDays(undefined, 30, 30), null, 'an undefined balance yields no runway');
  assert.equal(runwayDays(60, null, 30), null, 'missing usage yields no runway');

  // --- success thresholds ---
  assert.equal(successColor('ok'), 'var(--ui-green)');
  assert.equal(successColor('warn'), 'var(--ui-amber)');
  assert.equal(successColor('crit'), 'var(--ui-red)');
  assert.equal(successColor('unknown'), 'var(--ui-muted)', 'unknown must not borrow a passing colour');

  // --- breaker keys are provider/model ---
  assert.equal(providerOfModelKey('cline-pass/deepseek-v4-pro'), 'cline-pass');
  assert.equal(providerOfModelKey('a/b/c'), 'a', 'only the first segment is the platform');
  assert.equal(providerOfModelKey('noslash'), '', 'an unkeyed breaker is attributed to nobody');

  // --- the health row itself ---
  const providers = [
    { provider: 'opencode-go', requests: 10, known_requests: 10, success_rate: 1, avg_latency_ms: 100, fallback_rate: 0 },
    { provider: 'cline-pass', requests: 10, known_requests: 10, success_rate: 0.5, avg_latency_ms: 200, fallback_rate: 30 },
    { provider: 'commandcode', requests: 10, known_requests: 0, success_rate: 0, avg_latency_ms: 0, fallback_rate: 0 },
    { provider: 'aws-bedrock', requests: 0, known_requests: 0, success_rate: 0, avg_latency_ms: 0, fallback_rate: 0 },
  ];
  const breakers = { 'opencode-go/glm-5.2': 'closed', 'cline-pass/deepseek-v4-pro': 'open', 'commandcode/x': 'closed' };
  AnalyticsModule.renderPlatformHealth(providers, breakers);
  let html = get('platform-health-rows').innerHTML;
  assert.equal(get('platform-health').hidden, false, 'the section shows when a platform has traffic');
  assert.equal((html.match(/platform-health-row/g) || []).length, 3,
    'a platform with no traffic is not given a health row');
  assert.ok(!html.includes('aws-bedrock'), 'the zero-traffic platform is absent from the rows');
  assert.ok(html.includes('100.0%'), 'a clean platform reads as a full success rate');
  assert.ok(html.includes('50.0%'), 'a degraded platform reads its own rate');
  assert.ok(html.includes('30%'), 'the fallback share appears on the row');
  assert.ok(html.includes(t('health.breakerOpen')) && html.includes('is-crit'),
    'an open breaker must read as a failure, not as normal');
  assert.ok(html.includes(t('health.breakerClosed')) && html.includes('is-ok'),
    'a closed breaker reads as healthy');
  // No known outcome: a dash, not 0.0%.
  assert.ok(html.includes('commandcode') && html.includes(t('health.noKnownOutcome')),
    'a platform with no known outcome says so');
  // Matched against the value element, not the whole string: a bar width of
  // "50.0%" contains the substring "0.0%" and would satisfy a loose check.
  assert.ok(!html.includes('>0.0%<'), 'no platform may claim a 0% success rate it did not measure');

  // No traffic at all: the section hides rather than showing an empty frame.
  AnalyticsModule.renderPlatformHealth([], null);
  assert.equal(get('platform-health').hidden, true, 'the section hides when no platform has traffic');
  assert.equal(get('platform-health-rows').innerHTML, '', 'hidden section keeps no rows');

  // Breaker state unavailable: the dot must not claim "closed".
  AnalyticsModule.renderPlatformHealth([providers[0]], null);
  html = get('platform-health-rows').innerHTML;
  assert.ok(!html.includes('is-ok'), 'missing breaker data must not render as healthy');
  assert.ok(html.includes(t('health.breakerUnknown')), 'missing breaker data is named as unknown');

  // --- daily bars ---
  AnalyticsModule.renderDailySpend([
    { date: '2026-09-20', cost_usd: 10 },
    { date: '2026-09-21', cost_usd: 0 },
    { date: '2026-09-22', cost_usd: 5 },
  ]);
  html = get('daily-spend-bars').innerHTML;
  assert.equal(get('daily-spend').hidden, false);
  // Anchored on the class attribute's end quote so the per-column children
  // (daily-bar-value, -fill, -label) are not counted as columns.
  assert.equal((html.match(/class="daily-bar(?: is-empty)?"/g) || []).length, 3,
    'one column per day in the range');
  assert.ok(html.includes('is-empty'), 'a day with no cost is drawn as an empty column');
  // The tallest day fills the column; the half day is half of it.
  assert.ok(html.includes('height:100.0%'), 'the largest day fills its column');
  assert.ok(html.includes('height:50.0%'), 'a half-size day draws at half height');
  assert.ok(get('daily-spend-note').textContent.includes('1'),
    'the note names how many days have no recorded cost');

  AnalyticsModule.renderDailySpend([]);
  assert.equal(get('daily-spend').hidden, true, 'the section hides with no days');
  assert.equal(get('daily-spend-bars').innerHTML, '', 'hidden section keeps no bars');

  // --- throughput formatting ---
  // Zero is the wire encoding of "nothing was measured", so it must not be
  // printed as a speed. A per-second figure of exactly 0 would claim standstill.
  assert.equal(fmtThroughput(0), '—', 'no measurement yields a dash, not 0');
  assert.equal(fmtThroughput(undefined), '—', 'a missing figure yields a dash');
  assert.equal(fmtThroughput(null), '—', 'a null figure yields a dash');
  assert.equal(fmtThroughput(NaN), '—', 'a non-numeric figure yields a dash');
  // Precision narrows as the number grows, so the column stays readable.
  assert.equal(fmtThroughput(0.5), '0.50');
  assert.equal(fmtThroughput(42.25), '42.3');
  assert.equal(fmtThroughput(1234.5), '1235');

  // --- throughput reaches the model table ---
  AnalyticsModule.renderModelTable([
    { model: 'glm-5.2', provider: 'opencode-go', requests: 2, tokens_per_second: 12, generation_tokens_per_second: 42.25 },
    { model: 'kimi-k2.6', provider: 'opencode-go', requests: 1, tokens_per_second: 0 },
  ]);
  html = get('analytics-model-tbody').innerHTML;
  // Read the cells by column, not by substring: a bare '>0<' also matches the
  // Total Tokens cell of a row that has no throughput at all, so it would pass
  // whether or not the throughput column was correct.
  const rows = [...html.matchAll(/<tr[^>]*>([\s\S]*?)<\/tr>/g)]
    .map(match => [...match[1].matchAll(/<td[^>]*>([\s\S]*?)<\/td>/g)].map(cell => cell[1]));
  assert.equal(rows.length, 2, 'both models are listed');
  assert.ok(rows[0][4].includes('42.3'), 'a measured throughput is shown: ' + rows[0][4]);
  assert.equal(rows[1][4], '—', 'an unmeasured model shows a dash, not zero: ' + rows[1][4]);
  // The column exists in the header too, or the cells above would be misaligned.
  assert.ok(page.includes('data-i18n="th.tokensPerSecond"'), 'the table declares a plain Tok/s column');

  // --- a truncated distribution says so ---
  const many = Array.from({ length: 20 }, (_, i) => ({
    model: 'm' + i, provider: 'opencode-go', requests: 20 - i, total_tokens: 100,
  }));
  AnalyticsModule.renderDistribution('overview-model-distribution', many, 'requests', 'model');
  assert.equal(get('overview-model-distribution-count').textContent,
    t('analytics.showingTop').replace('{n}', String(MODEL_DISTRIBUTION_LIMIT)).replace('{total}', '20'),
    'a capped list states how many of how many');
  assert.equal((get('overview-model-distribution').innerHTML.match(/analytics-distribution-row/g) || []).length,
    MODEL_DISTRIBUTION_LIMIT, 'the list itself is capped');

  // A complete list must NOT claim to be truncated: an unconditional
  // "top N of N" would train the reader to ignore the label.
  AnalyticsModule.renderDistribution('overview-model-distribution', many.slice(0, 5), 'requests', 'model');
  assert.equal(get('overview-model-distribution-count').textContent, '',
    'a complete list carries no truncation label');

  // The provider dimension is never capped: platforms are a short, fixed set and
  // hiding one would misstate where traffic went.
  AnalyticsModule.renderDistribution('overview-provider-distribution',
    many.map((m, i) => ({ ...m, provider: 'p' + i, model: undefined })), 'requests', 'provider');
  assert.equal((get('overview-provider-distribution').innerHTML.match(/analytics-distribution-row/g) || []).length, 20,
    'every platform is listed, however many there are');
  assert.equal(get('overview-provider-distribution-count').textContent, '',
    'an uncapped list carries no truncation label');

  // --- a single recorded day ---
  // One column is a block, not a shape, so the caption carries the figure. The
  // bar is still drawn, or the date axis would have nothing under it.
  AnalyticsModule.renderDailySpend([{ date: '2026-09-22', cost_usd: 4.5 }]);
  html = get('daily-spend-bars').innerHTML;
  assert.equal((html.match(/class="daily-bar(?: is-empty)?"/g) || []).length, 1, 'the single day is still drawn');
  assert.ok(get('daily-spend-bars').classList.contains('is-sparse'), 'a one-day range is marked sparse');
  const single = get('daily-spend-note').textContent;
  assert.ok(single.includes('4.50'), 'the caption states the single day total: ' + single);
  assert.ok(single.includes('09-22'), 'the caption names the date: ' + single);

  // The sparse marker must clear when the range is not sparse, or a later
  // render would keep styling that no longer applies.
  AnalyticsModule.renderDailySpend([{ date: '2026-09-21', cost_usd: 1 }, { date: '2026-09-22', cost_usd: 2 }]);
  assert.ok(!get('daily-spend-bars').classList.contains('is-sparse'), 'a multi-day range is not sparse');
  const multi = get('daily-spend-note').textContent;
  assert.ok(!multi.includes('4.50'), 'the single-day caption does not survive a re-render: ' + multi);

  // --- the header total ---
  // A day with an unknown-cost request still has a known subtotal; the total
  // must not collapse to a dash because the aggregate was handed no request
  // count (fmtAggregateCost treats unknown >= requests as all-unknown).
  AnalyticsModule.renderDailySpend([
    { date: '2026-09-21', cost_usd: 1, requests: 3 },
    { date: '2026-09-22', cost_usd: 2, requests: 2, unknown_cost_requests: 1 },
  ]);
  const total = get('daily-spend-total').textContent;
  assert.ok(total.startsWith('$3.00'), 'the total is the known sum, not a dash: ' + total);
  assert.ok(total.includes(costCoverageNote({unknown_cost_requests: 1})), 'the total carries the coverage caveat: ' + total);
  // All days unknown: the dash is right, and the caveat says why.
  AnalyticsModule.renderDailySpend([{ date: '2026-09-22', cost_usd: 0, requests: 2, unknown_cost_requests: 2 }]);
  assert.ok(get('daily-spend-total').textContent.startsWith('—'), 'a fully unknown window shows no total');
  AnalyticsModule.renderDailySpend([]);
  assert.equal(get('daily-spend-total').textContent, '', 'clearing the chart clears the total');

  // The detail dialog retains the whole-request average separately from the
  // primary source generation speed. 2000 output tokens over 4s is 500 tok/s.
  const tpsRow = record => {
    html = get('modal-body').innerHTML;
    // Match the whole row, so the assertion sees the label and its value
    // together rather than a bare number that could come from any other field.
    const m = html.match(new RegExp('<div class="detail-row"><span class="detail-label">' +
      t('analytics.throughput') + '</span><span class="detail-value"[^>]*>([^<]*)<'));
    return m ? m[1] : null;
  };
  showHistoryDetail({ id:'r1', provider:'opencode-go', model:'glm-5.2', scenario:'default',
    details_known:true, success:true, streaming:true, duration_ms:4000, output_tokens:2000,
    attempt:1, start_time:'2026-09-07T02:00:00Z' });
  assert.equal(tpsRow(), '500.0 tok/s', 'the dialog retains the whole-request average with units');
  // Unknown outcome, unmeasured output or a failed request means no rate: the
  // row is absent rather than zero, which would read as a stalled request. The
  // assertion is on the row's presence, not on its text - a zeroed rate renders
  // as "—" and would pass a substring check while still being wrong.
  showHistoryDetail({ id:'r2', provider:'opencode-go', model:'glm-5.2', scenario:'default',
    details_known:true, success:true, streaming:true, duration_ms:4000, output_tokens:0,
    attempt:1, start_time:'2026-09-07T02:00:00Z' });
  assert.equal(tpsRow(), null, 'no measured output yields no rate row');
  showHistoryDetail({ id:'r3', provider:'opencode-go', model:'glm-5.2', scenario:'default',
    details_known:true, success:false, streaming:true, duration_ms:4000, output_tokens:2000,
    attempt:1, start_time:'2026-09-07T02:00:00Z' });
  assert.equal(tpsRow(), null, 'a failed request yields no rate row');
  showHistoryDetail({ id:'r4', provider:'opencode-go', model:'glm-5.2', scenario:'default',
    details_known:false, success:false, streaming:false, duration_ms:0, output_tokens:0,
    attempt:0, start_time:'2026-09-07T02:00:00Z' });
  assert.equal(tpsRow(), null, 'an unknown record is not given a rate');

  // --- price table provenance ---  // A live table and the build-time snapshot price a request identically, so
  // the panel must say which is in use; that distinction is its only purpose.
  AnalyticsModule.renderPriceTables({ tables: {
    'commandcode': { rules: 70, seed_rules: 70, live: true, refreshed_at: new Date().toISOString() },
    'cline-pass': { rules: 15, seed_rules: 15, live: false },
    'workbuddy': { rules: 5, seed_rules: 5, live: false, reference_only: true },
  }});
  assert.equal(get('price-tables').hidden, false, 'the panel shows when tables are reported');
  html = get('price-tables-tbody').innerHTML;
  assert.ok(html.includes(t('analytics.priceLive')), 'a refreshed table reads as live');
  assert.ok(html.includes(t('analytics.priceSeed')), 'an unrefreshed table reads as the snapshot');
  assert.equal((html.match(/price-live/g) || []).length, 1, 'only the refreshed platform is marked live');
  assert.equal((html.match(/price-seed/g) || []).length, 2, 'unrefreshed tables retain snapshot styling');
  const referenceRow = html.match(/<tr data-provider="workbuddy">([\s\S]*?)<\/tr>/)[1];
  assert.ok(referenceRow.includes(t('analytics.priceReference')), 'reference rates are labelled explicitly');
  assert.ok(referenceRow.includes(t('analytics.priceReferenceHint')), 'reference rates must not imply account charges');

  // A live flag without a timestamp is not live: there would be no age to show,
  // and claiming liveness without one is the failure the panel exists to catch.
  AnalyticsModule.renderPriceTables({ tables: { 'commandcode': { rules: 70, live: true } } });
  html = get('price-tables-tbody').innerHTML;
  assert.ok(!html.includes('price-live'), 'liveness without a refresh time is not claimed');

  AnalyticsModule.renderPriceTables(null);
  assert.equal(get('price-tables').hidden, true, 'the panel hides when no tables are reported');
}
` + platformBehaviorRunScript
