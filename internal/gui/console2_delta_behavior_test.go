package gui

import "testing"

// The overview KPI deltas compare the current window with the previous window
// the summary endpoint reports under compare=1. A missing or empty baseline
// must leave the caption blank so a first-time window never reads as a collapse.
func TestOverviewDeltasFollowThePreviousWindow(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const current = {
    total_requests: 120, known_requests: 120, success_rate: 0.95,
    input_tokens: 50, output_tokens: 10, cache_read_tokens: 40, cache_creation_tokens: 0,
    est_cost_usd: 2, unknown_cost_requests: 0,
  };
  const previous = {
    total_requests: 100, known_requests: 100, success_rate: 0.90,
    input_tokens: 30, output_tokens: 10, cache_read_tokens: 60, cache_creation_tokens: 0,
    est_cost_usd: 1.5, unknown_cost_requests: 0,
  };
  for (const lang of ['en', 'zh']) {
    currentLang = lang;
    renderOverviewUsage({summary: current, previous, today: current, retained: current}, [], {});
    const prefix = t('overview.vsPrevious');
    assert.equal(get('m-total-delta').textContent, prefix + ' +20.0%');
    assert.ok(get('m-total-delta').className.includes(' up'), 'a rise in requests is directional, not good/bad');
    assert.equal(get('m-tokens-delta').textContent, prefix + ' 0.0%');
    assert.equal(get('m-success-delta').textContent, prefix + ' +5.0 ' + t('overview.pointsUnit'));
    assert.ok(get('m-success-delta').className.includes('is-good'), 'a higher success rate is good');
    assert.equal(get('m-cost-delta').textContent, prefix + ' +33.3%');

    // No previous window (the endpoint was called without compare=1): blank.
    renderOverviewUsage({summary: current, today: current, retained: current}, [], {});
    for (const id of ['m-total-delta','m-tokens-delta','m-success-delta','m-cost-delta']) {
      assert.equal(get(id).textContent, '', 'missing baseline must not invent a delta: ' + id);
    }
    // An empty baseline must not read as a 100% rise.
    renderOverviewUsage({summary: current, previous: {...previous, total_requests: 0}, today: current, retained: current}, [], {});
    assert.equal(get('m-total-delta').textContent, '', 'empty baseline is not a delta');
    clearOverviewUsage();
    assert.equal(get('m-total-delta').textContent, '');
  }
}
`+platformBehaviorRunScript)
}

// The command palette must reach every tab, including the fingerprint tab.
func TestCommandPaletteCoversFingerprint(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const raw = String(page);
  const actions = [...raw.matchAll(/data-action="([^"]+)"/g)].map(m => m[1]);
  assert.ok(actions.includes('goto-fingerprint'), 'palette is missing goto-fingerprint: ' + actions.join(','));
  assert.ok(actions.includes('goto-analytics'));
  assert.ok(raw.includes('data-tab="fingerprint"'), 'fingerprint nav target missing');
  for (const key of ['cmd.gotoFingerprint','search.short','overview.vsPrevious','overview.pointsUnit','cmd.shortcuts','shortcuts.title']) {
    assert.notEqual(t(key), key, 'translation missing: ' + key);
  }
  assert.ok(actions.includes('shortcuts'), 'palette is missing the keyboard shortcut sheet');
  assert.ok(raw.includes('id="shortcuts-modal"'), 'shortcuts dialog markup missing');
  executeCommand('shortcuts');
  assert.ok(get('shortcuts-modal').classList.contains('visible'), 'shortcuts action must open the sheet');
}
`+platformBehaviorRunScript)
}
