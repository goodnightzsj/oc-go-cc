package gui

import "testing"

// The Performance page grades attempt success and latency. It used to paint
// every row below 99% red (a 93% row read like an outage while its health dot
// said ok), paint every multi-second LLM latency red, and show a P50/P90/P99
// glossary with no figures. These checks pin the softer bands, the neutral
// latency figures, and the sample-weighted percentile strip.
func TestPerformanceGradesAndPercentileStrip(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const cls = pct => successLevel(pct).text;
  const dot = pct => successLevel(pct).dot;
  assert.equal(cls(100), 'success-rate');
  assert.equal(cls(99.5), 'success-rate');
  assert.equal(cls(97), 'warn-rate', '95-99% is a blip, amber not red');
  assert.equal(cls(92), 'warn-rate', '90-95% is amber, matching its health dot');
  assert.equal(dot(92), 'warn', 'a red cell must not carry an ok dot');
  assert.equal(cls(85), 'error-rate', 'below 90% stays red');
  assert.equal(cls(30), 'error-rate');

  const rows = [
    {provider:'opencode-go', model:'a', count:60, success:60, failed:0, avg_ms:40000, p50_ms:30000, p90_ms:90000, p99_ms:200000},
    {provider:'opencode-go', model:'b', count:40, success:36, failed:4, avg_ms:20000, p50_ms:10000, p90_ms:40000, p99_ms:80000},
    {provider:'opencode-go', model:'c', count:0, success:0, failed:0, avg_ms:null, p50_ms:null, p90_ms:null, p99_ms:null},
  ];
  PerfModule.data = rows;
  PerfModule.sortField = 'count';
  PerfModule.render();
  const html = get('perf-tbody').innerHTML;
  assert.equal(html.includes('latency-slow'), false, 'a 40 s average must not be painted as an alarm');
  assert.equal(html.includes('latency-medium'), false, 'no latency band classes remain');
  assert.ok(html.includes('40.0 s'), 'latencies are rendered as durations: ' + html);
  assert.ok(html.includes('30.0 s'));

  // Sample-weighted percentile of the per-model percentiles: 60 of 100 samples
  // sit at model a, so the 50th percentile is a's p50 and the 90th a's p90.
  assert.equal(PerfModule.weightedPercentile(rows, 'p50_ms'), 30000);
  assert.equal(PerfModule.weightedPercentile(rows, 'p90_ms'), 90000);
  assert.equal(PerfModule.weightedPercentile(rows, 'p99_ms'), 200000);
  assert.equal(PerfModule.weightedPercentile([], 'p50_ms'), null);
  assert.equal(PerfModule.weightedPercentile([{count:5, p50_ms:null}], 'p50_ms'), null, 'rows with no measured value are skipped');

  const guide = get('perf-guide');
  assert.equal(guide.hidden, false);
  assert.ok(guide.innerHTML.includes('P50') && guide.innerHTML.includes('30.0 s'), 'the strip shows the P50 figure');
  assert.ok(guide.innerHTML.includes('90.0 s'), 'the strip shows the P90 figure');
  assert.ok(guide.innerHTML.includes('200.0 s'), 'the strip shows the P99 figure');
  const summary = get('perf-summary');
  assert.ok(summary.innerHTML.includes('warn-rate'), 'a 96% overall rate is amber, not green/red');
  assert.ok(summary.innerHTML.includes('32.0 s'), 'weighted average is a duration');

  PerfModule.renderSummary([]);
  assert.equal(guide.hidden, true, 'an empty table hides the percentile strip');
  assert.equal(get('perf-summary').hidden, true);
}
`+platformBehaviorRunScript)
}
