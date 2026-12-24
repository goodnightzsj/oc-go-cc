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

  // One slow tick must not stack another request behind it: a second tick
  // fired while the first is still awaiting the answer is skipped.
  let calls = 0;
  let release;
  const savedFetch = fetch;
  fetch = raw => {
    const url = new URL(raw, 'http://synthetic.invalid');
    if (url.pathname === '/api/fingerprint/result') {
      calls++;
      return new Promise(resolve => { release = () => resolve({ok: true, json: async () => ({model: 'm1', status: 'done'})}); });
    }
    return savedFetch(raw);
  };
  FingerprintModule.startPolling('m1');
  const tick = timers.get(FingerprintModule.pollTimer);
  const first = tick();
  await Promise.resolve();
  await tick();
  assert.equal(calls, 1, 'a tick while the previous result read is pending must not start a second read');
  release();
  await first;
  assert.equal(FingerprintModule.pollTimer, null, 'a finished result stops the poll');
  assert.equal(FingerprintModule.pollBusy, false, 'the busy flag is cleared after the tick');
}
`+platformBehaviorRunScript)
}
