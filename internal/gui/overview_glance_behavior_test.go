package gui

import (
	"strings"
	"testing"
)

// The overview's glance band is always live, whatever the 7/30/90 window: the
// pulse buckets the recent feed's start times into one-minute slots for the
// last half hour, and a row that is still running shows its running time.
func TestOverviewGlancePulseAndLiveRows(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = Date.UTC(2026, 11, 23, 1, 30, 0);
  Date.now = () => now;
  const minute = 60000;
  const items = [
    {id:'a', start_time:new Date(now - 20*1000).toISOString(), start_unix_ms:now - 20*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
    {id:'b', start_time:new Date(now - 50*1000).toISOString(), start_unix_ms:now - 50*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
    {id:'c', start_time:new Date(now - 5*minute).toISOString(), start_unix_ms:now - 5*minute, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
    {id:'d', start_time:new Date(now - 70*minute).toISOString(), start_unix_ms:now - 70*minute, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
    {id:'live', start_time:new Date(now - 12*1000).toISOString(), start_unix_ms:now - 12*1000, provider:'workbuddy', model:'m2', success:false, outcome_known:false, total_tokens:0},
  ];
  renderOverviewPulse(items);
  const svg = get('glance-pulse-plot').innerHTML;
  assert.ok(svg.includes('<svg'), 'pulse drew an svg');
  assert.equal((svg.match(/<rect /g) || []).length, 30, 'one bar per minute of the half hour');
  assert.equal((svg.match(/<title>/g) || []).length, 30, 'each bar names its minute and count');
  // Two requests in the newest minute, one five minutes back; the 70-minute
  // row is outside the window and must not count.
  assert.equal((svg.match(/pulse-bar is-now/g) || []).length, 1, 'the newest minute is highlighted');
  const counts = get('glance-pulse-counts').innerHTML;
  assert.ok(counts.includes('>3<'), 'last-minute count = 3 (two answered + one live)');
  assert.ok(get('glance-pulse-plot').getAttribute('aria-label').includes(t('glance.pulseLabel')));
  // An empty feed says so rather than drawing zero bars as data.
  renderOverviewPulse([]);
  assert.ok(get('glance-pulse-plot').innerHTML.includes(t('glance.pulseEmpty')));
  // Live rows carry a running clock that the ticker advances without a poll.
  renderRecentRequests(items);
  const list = get('recent-requests-list').innerHTML;
  assert.ok(list.includes('recent-row is-live'), 'an unknown-outcome row is live');
  assert.ok(list.includes('data-started="' + (now - 12*1000) + '"'));
  // The running time appears once, in the time column of the row; the
  // ticker advances that cell without a poll.
  const row = {dataset:{started:String(now - 12*1000)}, classList:{contains: name => name === 'is-live'}, querySelector: sel => sel === '.recent-time' ? time : null};
  const time = {textContent:''};
  const oldQuery = get('recent-requests-list').querySelectorAll;
  get('recent-requests-list').querySelectorAll = sel => sel.includes('.recent-row') ? [row] : [];
  Date.now = () => now + 3000;
  updateLiveElapsed();
  get('recent-requests-list').querySelectorAll = oldQuery;
  assert.ok(time.textContent.includes('15'), 'ticker advanced the time cell: ' + time.textContent);
  assert.equal((list.match(/recent-elapsed/g) || []).length, 0, 'no second elapsed span beside the time column');
  // A settled row's relative stamp ages through the same ticker; the rows
  // themselves are not rewritten by a poll whose data did not change.
  Date.now = () => now;
  const before = fmtRelativeTime(new Date(now - 50*1000).toISOString());
  const settled = {dataset:{started:String(now - 50*1000)}, classList:{contains: () => false}, querySelector: sel => sel === '.recent-time' ? settledTime : null};
  const settledTime = {textContent: before};
  const oldQuery2 = get('recent-requests-list').querySelectorAll;
  get('recent-requests-list').querySelectorAll = sel => sel.includes('.recent-row') ? [settled] : [];
  Date.now = () => now + 120000;
  updateLiveElapsed();
  get('recent-requests-list').querySelectorAll = oldQuery2;
  // The ticker formats from the stored start time at the new clock; the
  // assertion pins the exact stamp so a missing update cannot pass silently.
  assert.equal(settledTime.textContent, fmtRelativeTime(new Date(now - 50*1000).toISOString()), 'settled stamp is the relative time at the advanced clock');
  assert.ok(settledTime.textContent !== before, 'settled stamp actually moved');
}
`+platformBehaviorRunScript)
}

// When the compare=1 summary carries the server's per-minute histogram, the
// pulse must use it rather than counting the eight-row recent feed: the feed
// cannot see a minute with more arrivals than it holds.
func TestOverviewPulsePrefersTheServerHistogram(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = Date.UTC(2026, 11, 23, 1, 30, 0);
  Date.now = () => now;
  const minute = 60000;
  const minuteLabel = ms => new Date(ms).toISOString().slice(0, 16) + ':00Z';
  // 40 arrivals in the minute in progress, 5 three minutes back; the feed
  // holds only a handful of rows and must not be what the bars count.
  const activity = [
    {minute: minuteLabel(now), count: 40},
    {minute: minuteLabel(now - 3 * minute), count: 5},
  ];
  const items = [
    {id:'a', start_time:new Date(now - 20*1000).toISOString(), start_unix_ms:now - 20*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
  ];
  renderOverviewPulse(items, activity);
  const counts = get('glance-pulse-counts').innerHTML;
  assert.ok(counts.includes('<strong>40</strong>'), 'the last-minute figure is the histogram count, not the feed length: ' + counts);
  assert.ok(counts.includes('<strong>45</strong>'), 'the 30-minute sum adds the histogram: ' + counts);
  assert.ok(counts.includes(t('glance.pulsePeak').replace('{n}', '40')), 'peak comes from the histogram');
  const svg = get('glance-pulse-plot').innerHTML;
  assert.equal((svg.match(/<rect /g) || []).length, 30, 'still one bar per minute');
  assert.equal((svg.match(/pulse-bar is-now/g) || []).length, 1, 'newest minute highlighted');
  // Falling back to the feed when no histogram is present keeps the old shape.
  renderOverviewPulse(items, null);
  assert.ok(get('glance-pulse-counts').innerHTML.includes('<strong>1</strong>'), 'feed fallback still counts seeded rows');
  // An empty histogram says so rather than drawing zeros as data.
  renderOverviewPulse([], []);
  assert.ok(get('glance-pulse-plot').innerHTML.includes(t('glance.pulseEmpty')));
  // A histogram with counts draws even when the feed list is absent: the
  // histogram is the authority, not the feed.
  renderOverviewPulse(null, activity);
  assert.ok(get('glance-pulse-plot').innerHTML.includes('<svg'), 'histogram draws without a recent feed');
  assert.ok(get('glance-pulse-counts').innerHTML.includes('<strong>45</strong>'));
}
`+platformBehaviorRunScript)
}

// The recent feed uses the same fallback rule as the History row: a request
// served by a later candidate carries the marker, and a primary one does not.
func TestRecentFeedMarksFallbackAttempts(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const list = () => document.getElementById('recent-requests-list').innerHTML;
  const now = Date.now();
  renderRecentRequests([
    {id:'p', start_time:new Date(now - 5000).toISOString(), start_unix_ms:now - 5000, provider:'workbuddy', model:'m', success:true, outcome_known:true, total_tokens:10, attempt:1, candidate_position:1},
    {id:'f', start_time:new Date(now - 6000).toISOString(), start_unix_ms:now - 6000, provider:'workbuddy', model:'m', success:true, outcome_known:true, total_tokens:10, attempt:2, candidate_position:1},
    {id:'c', start_time:new Date(now - 7000).toISOString(), start_unix_ms:now - 7000, provider:'workbuddy', model:'m', success:false, outcome_known:true, total_tokens:10, attempt:1, candidate_position:3},
    {id:'u', start_time:new Date(now - 8000).toISOString(), start_unix_ms:now - 8000, provider:'workbuddy', model:'m', outcome_known:false},
  ]);
  const html = list();
  const part = id => html.split('<li ').find(p => p.includes('data-id="' + id + '"'));
  assert.ok(!part('p').includes('recent-fallback'), 'first candidate carries no mark');
  assert.ok(part('f').includes('recent-fallback'), 'second execution is marked');
  assert.ok(part('c').includes('recent-fallback'), 'later chain slot is marked');
  assert.ok(!part('u').includes('recent-fallback'), 'unknown outcome is not marked');
  assert.ok(part('f').includes(t('detail.attempt') + ' 2'), 'tooltip names the execution number');
}
`+platformBehaviorRunScript)
}

// The pulse section used to carry aria-live on itself while its plot and
// counts were rebuilt on every 3s overview poll, so a screen reader kept
// re-announcing the same half-hour histogram. The section is now quiet; the
// counts row is the one live region and its markup is only rewritten when the
// numbers change.
func TestGlancePulseLiveRegionDoesNotRewrapOnEveryPoll(t *testing.T) {
	page := readEmbeddedAsset(t, "assets/index.html")
	at := strings.Index(page, `id="glance-pulse"`)
	if at < 0 {
		t.Fatal("glance-pulse section is missing")
	}
	open := strings.LastIndex(page[:at], "<")
	close := strings.Index(page[at:], ">") + at
	if tag := page[open : close+1]; strings.Contains(tag, "aria-live") {
		t.Errorf("the rebuilt pulse section must not be a live region: %s", tag)
	}
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = Date.UTC(2026, 11, 23, 1, 30, 0);
  Date.now = () => now;
  const counts = get('glance-pulse-counts');
  let writes = 0;
  let html = '';
  Object.defineProperty(counts, 'innerHTML', {
    get: () => html,
    set: v => { writes++; html = String(v); },
  });
  const items = [
    {id:'a', start_time:new Date(now - 20*1000).toISOString(), start_unix_ms:now - 20*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true},
    {id:'b', start_time:new Date(now - 5*60000).toISOString(), start_unix_ms:now - 5*60000, provider:'workbuddy', model:'m1', success:true, outcome_known:true},
  ];
  renderOverviewPulse(items);
  assert.equal(writes, 1, 'first draw writes the counts row');
  // Same data, same minute: an unchanged poll must not touch the live region.
  renderOverviewPulse(items);
  renderOverviewPulse(items);
  assert.equal(writes, 1, 'identical polls must not rewrite the live counts row');
  // A new arrival changes the numbers and therefore the markup.
  items.push({id:'c', start_time:new Date(now - 10*1000).toISOString(), start_unix_ms:now - 10*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true});
  renderOverviewPulse(items);
  assert.equal(writes, 2, 'changed numbers rewrite the row');
  assert.ok(html.includes('<strong>3</strong>'), 'the new last-minute count is shown');
}
`+platformBehaviorRunScript)
}

// The recent feed is rebuilt from the 3s overview poll. Writing an identical
// list back threw away keyboard focus on a recent-row button (rows are
// role=button tabbable). An unchanged poll must leave the DOM alone.
func TestRecentFeedSkipsIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = Date.UTC(2026, 11, 23, 1, 30, 0);
  Date.now = () => now;
  const list = get('recent-requests-list');
  const items = [
    {id:'a', start_time:new Date(now - 20*1000).toISOString(), start_unix_ms:now - 20*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:10},
  ];
  renderRecentRequests(items);
  const writes = {n:0};
  let html = list.innerHTML;
  Object.defineProperty(list, 'innerHTML', {
    get: () => html,
    set: v => { writes.n++; html = String(v); },
  });
  renderRecentRequests(items);
  renderRecentRequests([...items]);
  assert.equal(writes.n, 0, 'identical poll must not rewrite the feed (would drop row focus)');
  renderRecentRequests([...items, {id:'b', start_time:new Date(now - 10*1000).toISOString(), start_unix_ms:now - 10*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true, total_tokens:5}]);
  assert.equal(writes.n, 1, 'a new row rewrites the feed');
  assert.equal(list.innerHTML, html);
}
`+platformBehaviorRunScript)
}

// The pulse plot is an SVG rebuilt on every 3s overview poll; an identical
// histogram must leave it alone, and the aria-label is only rewritten when
// its text actually changes.
func TestPulsePlotSkipsIdenticalRewrite(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = Date.UTC(2026, 11, 23, 1, 30, 0);
  Date.now = () => now;
  const minute = 60000;
  const minuteLabel = ms => new Date(ms).toISOString().slice(0, 16) + ':00Z';
  const activity = [{minute: minuteLabel(now), count: 4}, {minute: minuteLabel(now - 3 * minute), count: 1}];
  const items = [
    {id:'a', start_time:new Date(now - 20*1000).toISOString(), start_unix_ms:now - 20*1000, provider:'workbuddy', model:'m1', success:true, outcome_known:true},
  ];
  const plot = get('glance-pulse-plot');
  let writes = 0;
  let html = plot.innerHTML;
  Object.defineProperty(plot, 'innerHTML', {configurable: true, get: () => html, set: v => { writes++; html = String(v); }});
  let labelWrites = 0;
  let label = plot.getAttribute('aria-label') || '';
  const oldSet = plot.setAttribute.bind(plot);
  plot.setAttribute = (k, v) => { if (k === 'aria-label') labelWrites++; oldSet(k, v); label = String(v); };
  renderOverviewPulse(items, activity);
  assert.equal(writes, 1, 'first draw writes the pulse svg');
  assert.equal(labelWrites, 1, 'first draw writes the aria-label');
  renderOverviewPulse(items, activity);
  renderOverviewPulse(items, activity);
  assert.equal(writes, 1, 'an identical pulse histogram must not rewrite the svg');
  assert.equal(labelWrites, 1, 'an unchanged aria-label is not rewritten');
  // Same minute but a new arrival: bars change, so the svg is redrawn.
  renderOverviewPulse(items, [{minute: minuteLabel(now), count: 5}, {minute: minuteLabel(now - 3 * minute), count: 1}]);
  assert.equal(writes, 2, 'a changed histogram redraws the svg');
  // An empty histogram shows the empty state once and stays put on repeats.
  renderOverviewPulse([], []);
  const afterEmpty = writes;
  renderOverviewPulse([], []);
  assert.equal(writes, afterEmpty, 'an identical empty state is not rewritten');
}
`+platformBehaviorRunScript)
}
