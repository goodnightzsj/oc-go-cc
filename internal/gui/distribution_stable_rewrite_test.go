package gui

import "testing"

// The overview distributions are re-rendered on every 3s poll, and their rows
// are drill-down buttons. An identical poll used to replace the buttons and
// drop keyboard focus; an unchanged answer must leave the DOM untouched.
func TestDistributionSkipsIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const items = [
    {provider:'opencode-go', requests:5, total_tokens:100, cost_usd:1.5, unknown_cost_requests:0},
    {provider:'workbuddy', requests:3, total_tokens:60, cost_usd:0.5, unknown_cost_requests:0},
  ];
  AnalyticsModule.renderDistribution('overview-provider-distribution', items, 'requests', 'provider');
  const root = get('overview-provider-distribution');
  let writes = 0;
  let html = root.innerHTML;
  Object.defineProperty(root, 'innerHTML', {get: () => html, set: v => { writes++; html = String(v); }});
  AnalyticsModule.renderDistribution('overview-provider-distribution', items, 'requests', 'provider');
  AnalyticsModule.renderDistribution('overview-provider-distribution', [...items], 'requests', 'provider');
  assert.equal(writes, 0, 'an identical distribution must not rewrite the rows');
  AnalyticsModule.renderDistribution('overview-provider-distribution', [{...items[0], requests:6}, items[1]], 'requests', 'provider');
  assert.equal(writes, 1, 'a changed figure rewrites the rows');
}
`+platformBehaviorRunScript)
}
