package gui

import "testing"

// The palette's Export CSV command stays reachable while an export is in
// flight. The export is now a single streamed download from the server, so the
// guard's job is to keep a second click from starting a second request.
func TestHistoryExportIsSingleFlight(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
context.Blob = require('node:buffer').Blob;
async function checks() {
  const calls = [];
  let release;
  let clicks = 0;
  let blobRef;
  URL.createObjectURL = blob => { blobRef = blob; return 'blob:unused'; };
  URL.revokeObjectURL = () => {};
  document.createElement = () => ({click(){clicks++}});
  fetch = raw => {
    calls.push(raw);
    return new Promise(resolve => { release = () => resolve({
      ok:true, status:200, headers:{get:()=> 'text/csv; charset=utf-8'},
      text:async()=> '\uFEFFid\n1\n',
    }); });
  };
  const btn = document.getElementById('history-export');
  const first = exportHistoryCSV();
  assert.equal(btn.disabled, true, 'the export button is disabled while the download is starting');
  const second = exportHistoryCSV();
  assert.equal(calls.length, 1, 'a second export must not start while one is in flight');
  release();
  await first;
  await second;
  assert.equal(calls.length, 1, 'the second call must not run after the first finished');
  assert.equal(clicks, 1, 'one download is triggered');
  assert.equal(btn.disabled, false, 'the button is re-enabled afterwards');
  assert.equal(historyExporting, false, 'the single-flight flag is cleared');
  // A failed response is reported and the button still recovers.
  fetch = () => Promise.resolve({ok:false, status:503, headers:{get:()=>null}});
  await exportHistoryCSV();
  assert.equal(btn.disabled, false, 'a failed export must not leave the button disabled');
  assert.equal(historyExporting, false);
}
`+platformBehaviorRunScript)
}
