package gui

import "testing"

// A request served by a later candidate has always looked identical to one
// the primary served. The row now carries a Fallback badge when attempt or
// candidate position is above 1, and an unknown-outcome row never claims one.
func TestHistoryRowMarksFallbackAttempts(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const row = id => document.getElementById('history-tbody').innerHTML
    .split('<tr ').find(part => part.includes('data-id="' + id + '"'));
  allHistory = [
    {id:'primary', start_time:'2026-12-23T01:00:00Z', model:'m', provider:'workbuddy', success:true, outcome_known:true, details_known:true, attempt:1, candidate_position:1, duration_ms:10},
    {id:'attempt2', start_time:'2026-12-23T01:00:00Z', model:'m', provider:'workbuddy', success:true, outcome_known:true, details_known:true, attempt:2, candidate_position:1, duration_ms:10},
    {id:'later-candidate', start_time:'2026-12-23T01:00:00Z', model:'m', provider:'workbuddy', success:false, outcome_known:true, details_known:true, attempt:1, candidate_position:3, duration_ms:10},
    {id:'unknown', start_time:'2026-12-23T01:00:00Z', model:'m', provider:'workbuddy', outcome_known:false, attempt:0, candidate_position:0},
  ];
  renderHistory();
  assert.ok(!row('primary').includes('badge-fallback'), 'a first-candidate row carries no fallback badge');
  assert.ok(row('attempt2').includes('badge-fallback'), 'a second execution is a fallback');
  assert.ok(row('attempt2').includes(t('history.fallbackBadge')));
  assert.ok(row('attempt2').includes(t('detail.attempt') + ' 2'), 'the tooltip names the execution number');
  assert.ok(row('later-candidate').includes('badge-fallback'), 'a later chain slot is a fallback');
  assert.ok(row('later-candidate').includes(t('detail.candidatePosition') + ' 3'), 'the tooltip names the chain slot');
  assert.ok(!row('unknown').includes('badge-fallback'), 'an unknown-outcome row must not claim a fallback');
  // Both locales define the wording.
  for (const lang of ['en','zh']) {
    currentLang = lang;
    assert.notEqual(t('history.fallbackBadge'), 'history.fallbackBadge');
    assert.notEqual(t('history.fallbackBadgeHint'), 'history.fallbackBadgeHint');
  }
}
`+platformBehaviorRunScript)
}
