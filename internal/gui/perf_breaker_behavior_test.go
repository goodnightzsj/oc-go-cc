package gui

import "testing"

// The Performance page is where a reader looks at a model's health; a breaker
// that is open (or half-open, recovering) is the live state behind that
// grade. It appears only for those two states - a closed breaker is the norm.
func TestPerformanceRowShowsOpenBreakerBesideTheGrade(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const html = () => document.getElementById('perf-tbody').innerHTML;
  PerfModule.data = [
    {provider:'workbuddy', model:'global:deepseek-v4.1-flash', count:10, success:9, failed:1, avg_ms:100, p50_ms:100, p90_ms:100, p99_ms:100},
    {provider:'cline-pass', model:'cline-pass/deepseek-v4.1-flash', count:5, success:5, failed:0, avg_ms:100, p50_ms:100, p90_ms:100, p99_ms:100},
    {provider:'opencode-go', model:'deepseek-v4-flash', count:4, success:4, failed:0, avg_ms:100, p50_ms:100, p90_ms:100, p99_ms:100},
  ];
  lastCircuitBreakers = {
    'workbuddy/global:deepseek-v4.1-flash': 'open',
    'cline-pass/cline-pass/deepseek-v4.1-flash': 'half_open',
    'opencode-go/deepseek-v4-flash': 'closed',
  };
  PerfModule.render();
  const row = model => html().split('<tr ').find(part => part.includes('>' + model + '<'));
  assert.ok(row('global:deepseek-v4.1-flash').includes('perf-breaker is-open'), 'open breaker is marked');
  assert.ok(row('cline-pass/deepseek-v4.1-flash').includes('perf-breaker is-half'), 'half-open breaker is marked');
  assert.ok(!row('deepseek-v4-flash').includes('perf-breaker'), 'a closed breaker is the silent norm');
  // No breaker map yet -> no marks, not an error.
  lastCircuitBreakers = null;
  PerfModule.render();
  assert.ok(!html().includes('perf-breaker'), 'no map, no marks');
}
`+platformBehaviorRunScript)
}
