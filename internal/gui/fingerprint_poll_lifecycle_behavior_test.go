package gui

import "testing"

// A fingerprint run polls /api/fingerprint/result every 1.5s while it is
// running. The poll was never cancelled when the reader switched tabs or hid
// the page, so a running job kept the timer (and its requests) alive in the
// background. It is now stopped by cancelTabRequests('fingerprint'), and the
// status read on return resumes it for a job that is still running.
func TestFingerprintPollStopsAwayAndResumesOnReturn(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const timers = new Map();
  let nextId = 1;
  const intervals = [];
  globalThis.setInterval = (fn, ms) => { const id = nextId++; timers.set(id, fn); intervals.push(ms); return id; };
  globalThis.clearInterval = id => { timers.delete(id); };
  const select = document.getElementById('fp-model');
  select.value = 'm1';

  FingerprintModule.startPolling('m1');
  assert.ok(FingerprintModule.pollTimer != null, 'polling starts for a running job');
  assert.equal(intervals[intervals.length - 1], 1500, 'the result poll runs every 1.5s');

  // Switching away from the fingerprint tab cancels it.
  activeTab = 'fingerprint';
  cancelTabRequests('fingerprint');
  assert.equal(FingerprintModule.pollTimer, null, 'leaving the tab must stop the poll');
  assert.equal(timers.size, 0, 'no interval is left armed');

  // The job finished while away: the status read on return must not restart it.
  fetch = async raw => {
    const url = new URL(raw, 'http://synthetic.invalid');
    if (url.pathname === '/api/fingerprint/status') {
      return {ok: true, json: async () => ({recent: [{model: 'm1', status: 'done'}]})};
    }
    return {ok: true, json: async () => ({})};
  };
  FingerprintModule.current = null;
  await FingerprintModule.loadStatus();
  assert.equal(FingerprintModule.pollTimer, null, 'a finished job must not restart polling');

  // Still running: returning resumes the poll.
  fetch = async raw => {
    const url = new URL(raw, 'http://synthetic.invalid');
    if (url.pathname === '/api/fingerprint/status') {
      return {ok: true, json: async () => ({recent: [{model: 'm1', status: 'running'}]})};
    }
    return {ok: true, json: async () => ({})};
  };
  FingerprintModule.current = null;
  await FingerprintModule.loadStatus();
  assert.ok(FingerprintModule.pollTimer != null, 'a still-running job resumes polling on return');
  assert.equal(FingerprintModule.pollModel, 'm1');
  FingerprintModule.stopPolling();
}
`+platformBehaviorRunScript)
}
