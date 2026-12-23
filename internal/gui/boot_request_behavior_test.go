package gui

import "testing"

// The DevTools screenshot that started this: on a slow (production) link a
// page load showed red, 0 B aborted rows for /api/history, /api/analytics/*,
// /api/perf/aggregate and /api/summary. startPolling() ran refreshAll()
// synchronously at script evaluation - before the boot microtask had read the
// hash, seeded the active site and applied the saved view state - so those
// requests went out with the pre-boot tab/platform and were aborted the moment
// activateTab() ran. This pins the boot contract: the first requests a page
// load makes belong to the tab being opened, nothing is aborted, and nothing is
// requested twice.
func TestBootRequestsOnlyWhatTheVisibleTabNeeds(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  const path = url => url.pathname;
  const seen = requests.map(path);
  const count = name => seen.filter(p => p === name).length;
  // Overview is the boot tab (no hash in the harness): its three reads, plus
  // the global process status, runtime switches and catalog age. Nothing for
  // another tab's data.
  // The overview's compare=1 summary is read twice on purpose: once for the
  // live glance band (recent feed + pulse), which the server answers before
  // the wide windowed scan, and once for the KPIs, trend and latency. Both
  // reads answer the same query and the server caches the aggregates.
  assert.equal(count('/api/analytics/summary'), 2, 'overview boot reads the summary once for the glance band and once for the KPIs');
  for (const own of ['/api/analytics/tokens/trend', '/api/perf/aggregate']) {
    assert.equal(count(own), 1, 'overview boot must read ' + own + ' exactly once');
  }
  for (const other of ['/api/history', '/api/history/summary', '/api/history/channels',
    '/api/fingerprint/status', '/api/fingerprint/result', '/api/catalog/models',
    '/api/cline-pass/channels', '/api/perf/models']) {
    assert.equal(count(other), 0, 'overview boot must not read another tab\'s ' + other);
  }
  for (const shared of ['/api/sites', '/api/proxy/config', '/api/metrics', '/api/config', '/api/catalog/lock']) {
    assert.ok(count(shared) <= 1, 'boot requested ' + shared + ' ' + count(shared) + ' times');
  }
  // Nothing may be abandoned before it answered: an aborted in-flight request
  // is the red 0 B row the screenshot showed. (A signal aborted after the
  // answer landed is the caller's ordinary cleanup, not a failure.)
  const abandoned = requests.filter(url => url.signal?.aborted && !url.done);
  assert.equal(JSON.stringify(abandoned.map(String)), '[]', 'boot abandoned in-flight requests');
}
`+platformBehaviorRunScript)
}

// Restoring a saved platform dispatches change on every platform select,
// overview-provider included. On a deep link to another tab that change used
// to start the overview's three reads before activateTab had switched away;
// they were aborted as soon as the tab activated. The restore itself must not
// start any tab read.
func TestViewStateRestoreStartsNoTabRead(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`
async function checks() {
  await bootView();
  const before = requests.length;
  for (const id of VIEW_CONTROLS.platform) {
    document.getElementById(id).options = [{value:'', disabled:false}, {value:'commandcode', disabled:false}, {value:'opencode-go', disabled:false}];
  }
  activeTab = 'overview';
  applyViewState(new URLSearchParams('platform=opencode-go'));
  await settleView();
  const during = requests.slice(before).map(u => u.pathname);
  assert.equal(JSON.stringify(during), '[]', 'view-state restore started requests: ' + during.join(','));
  assert.equal(document.getElementById('overview-provider').value, 'opencode-go', 'restore must still move the platform select');
}
`+platformBehaviorRunScript)
}
