package gui

import "testing"

// The last daily-cost column is today's UTC day while the window ends today.
// It is marked as accumulating (and named in the text label) so a lower
// partial-day total is not read as a finished day's spend; a past range has no
// such mark.
func TestDailySpendMarksTheDayStillAccumulating(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const now = new Date();
  const pad = n => String(n).padStart(2, '0');
  const today = now.getUTCFullYear() + '-' + pad(now.getUTCMonth() + 1) + '-' + pad(now.getUTCDate());
  const yesterdayDate = new Date(now.getTime() - 86400000);
  const yesterday = yesterdayDate.getUTCFullYear() + '-' + pad(yesterdayDate.getUTCMonth() + 1) + '-' + pad(yesterdayDate.getUTCDate());
  AnalyticsModule.renderDailySpend([{ date: yesterday, cost_usd: 2 }, { date: today, cost_usd: 0.5, requests: 2 }]);
  const bars = get('daily-spend-bars');
  const todayBars = bars.innerHTML.match(/daily-bar[^"]*is-today/g) || [];
  assert.equal(todayBars.length, 1, 'only the last day (today) is marked');
  assert.ok(bars.innerHTML.includes('is-today'), 'today carries the marker');
  assert.ok(bars.innerHTML.includes(t('analytics.dailySpendToday')), 'the tooltip names the in-progress day');
  assert.ok(bars.innerHTML.includes('*'), 'the visible label marks today without opening the tooltip');

  // A past-ending window has no today column.
  const past = new Date(now.getTime() - 3 * 86400000);
  const pastKey = past.getUTCFullYear() + '-' + pad(past.getUTCMonth() + 1) + '-' + pad(past.getUTCDate());
  AnalyticsModule.renderDailySpend([{ date: yesterday, cost_usd: 2 }, { date: pastKey, cost_usd: 1 }]);
  assert.ok(!get('daily-spend-bars').innerHTML.includes('is-today'), 'a past window has no today mark');
  for (const lang of ['en','zh']) {
    currentLang = lang;
    assert.notEqual(t('analytics.dailySpendToday'), 'analytics.dailySpendToday');
  }
}
`+platformBehaviorRunScript)
}
