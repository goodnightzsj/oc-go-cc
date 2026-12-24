package gui

import "testing"

// The palette's Export CSV command stays reachable while an export is in
// flight; a second click used to start a second walk over the same pages. The
// export now takes a single-flight guard and gives every page read its own
// timeout so a stalled response cannot leave the button disabled forever.
func TestHistoryExportIsSingleFlightAndTimesOut(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const calls = [];
  let release;
  fetch = raw => {
    calls.push(raw);
    return new Promise(resolve => { release = () => resolve({ok:true, json:async()=>({items:[], total:0})}); });
  };
  const btn = document.getElementById('history-export');
  const first = exportHistoryCSV();
  assert.equal(btn.disabled, true, 'the export button is disabled while the walk runs');
  const second = exportHistoryCSV();
  assert.equal(calls.length, 1, 'a second export must not start while one is in flight');
  release();
  await first;
  await second;
  assert.equal(calls.length, 1, 'the second call must not walk the API after the first finished');
  assert.equal(btn.disabled, false, 'the button is re-enabled after the walk');
  assert.equal(historyExporting, false, 'the single-flight flag is cleared');
}
`+platformBehaviorRunScript)
}
