package gui

import "testing"

// X-axis labels must not overlap at any granularity. The stride used to be a
// fixed five labels regardless of how wide each label is, so the hourly chart
// ("12/15, 12 AM UTC", ~86px each) drew overlapping text while the daily one
// ("12-15") was fine.
func TestChartAxisLabelsDoNotOverlap(t *testing.T) {
	runPlatformBehavior(t, chartAxisBehaviorScript)
}

const chartAxisBehaviorScript = platformBehaviorDOMScript + `
async function checks() {
  const get = id => document.getElementById(id);
  const container = get('analytics-request-trend');
  Object.defineProperty(container, 'clientWidth', { configurable: true, get: () => 594, set: () => {} });

  const CHAR_W = 6.2;
  const labelsOf = html => {
    const out = [];
    // X labels are the ones on the bottom row (y = height - 7 = 229); the y
    // axis labels sit at each grid line with text-anchor="end".
    const re = /<text class="usage-axis-label" x="([^"]+)" y="229" text-anchor="([a-z]+)">([^<]*)<\/text>/g;
    let m;
    while ((m = re.exec(html)) !== null) {
      const x = Number(m[1]), anchor = m[2], text = m[3], w = text.length * CHAR_W;
      const left = anchor === 'start' ? x : anchor === 'end' ? x - w : x - w / 2;
      out.push({x, t: text, left, right: left + w});
    }
    return out;
  };

  // 7 days at hourly granularity: 168 points, long labels.
  const hourly = [];
  for (let i = 0; i < 168; i++) {
    const d = new Date(Date.UTC(2026, 11, 15, i));
    hourly.push({date: d.toISOString().slice(0, 13) + ':00:00Z', requests: (i % 5), error_requests: 0,
      input_tokens: 100, output_tokens: 10, cache_read_tokens: 5, cache_creation_tokens: 1, cost_usd: 0.01});
  }
  AnalyticsModule.renderRequestTrend(hourly, 'analytics-request-trend');
  const hourLabels = labelsOf(container.innerHTML);
  assert.ok(hourLabels.length >= 2 && hourLabels.length <= 8, 'hourly chart should show a handful of labels, got ' + hourLabels.length);
  for (let i = 1; i < hourLabels.length; i++) {
    assert.ok(hourLabels[i].left >= hourLabels[i - 1].right,
      'hourly x labels overlap: "' + hourLabels[i - 1].t + '" ends at ' + hourLabels[i - 1].right.toFixed(1) + ', "' + hourLabels[i].t + '" starts at ' + hourLabels[i].left.toFixed(1));
  }
  // Every label stays inside the drawing box.
  const vbW = Number(container.innerHTML.match(/viewBox="0 0 (\d+)/)[1]);
  for (const l of hourLabels) {
    assert.ok(l.left >= 0 && l.right <= vbW, 'label "' + l.t + '" spills outside the chart: ' + l.left.toFixed(1) + '..' + l.right.toFixed(1) + ' of ' + vbW);
  }
  // The last tick is still labelled (today), and it anchors to the plot edge
  // so its centred text cannot run past the right edge.
  assert.ok(hourLabels[hourLabels.length - 1].t.includes('UTC'), 'hourly axis must keep long-form UTC labels');
  assert.ok(container.innerHTML.includes('text-anchor="end">' + hourLabels[hourLabels.length - 1].t), 'the last tick must anchor to the right plot edge');

  // 7 daily points still get all seven labels.
  const daily = hourly.filter((_, i) => i % 24 === 0).map((p, i) => ({...p, date: '2026-12-' + String(15 + i)}));
  AnalyticsModule.renderRequestTrend(daily, 'analytics-request-trend');
  const dayLabels = labelsOf(container.innerHTML);
  assert.equal(dayLabels.length, 7, 'a 7-day chart keeps all seven date labels');
}
` + platformBehaviorRunScript
