package gui

import "testing"

// While the panel cannot reach the proxy the header pill used to keep a green
// dot and the "Running" wording next to a red stale badge. It now carries
// is-stale until a poll succeeds again.
func TestStatusPillMarksStaleOnPollFailureAndRecovers(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const badge = get('status-badge'), dot = get('status-dot');
  CONN.fails = 0;
  dot.className = 'status-dot running';
  markPollFail();
  assert.equal(badge.classList.contains('is-stale'), false, 'one dropped poll is not stale yet');
  markPollFail();
  assert.equal(badge.classList.contains('is-stale'), true, 'the pill follows the stale badge');
  assert.equal(dot.className, 'status-dot stale');
  markPollOk();
  assert.equal(badge.classList.contains('is-stale'), false, 'a successful poll restores the pill');
}
`+platformBehaviorRunScript)
}
