package gui

import "testing"

// The History summary band's token split, cost coverage note and breakdown
// rows are built in script from translated strings. toggleLanguage redrew the
// history table and pager but not the summary, so the band kept the old
// language until the next poll (up to 3s) noticed the epoch bump.
func TestLanguageSwitchRedrawsHistorySummary(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  currentLang = 'en';
  const summary = {
    total_requests: 2, success_rows: 2, success_rate: 1,
    total_tokens: 10, input_tokens: 6, output_tokens: 4,
    cache_read_tokens: 0, cache_creation_tokens: 0,
    cost_usd: 0.1, unknown_cost_requests: 1,
    models: [{name: 'm', requests: 2, tokens: 10, cost_usd: 0.1}], providers: [], scenarios: [],
  };
  renderHistorySummary(summary);
  assert.ok(get('history-summary-token-note').textContent.includes(t('analytics.inputTokens')), 'English note first');
  // toggleLanguage touches pieces of every tab; stub the ones this test is
  // not about so they do not need their data.
  PerfModule.render = () => {};
  QuotaModule.render = () => {};
  QuotaModule.renderLocalUsage = () => {};
  FallbackModule.renderChain = () => {};
  FingerprintModule.renderBank = () => {};
  FingerprintModule.render = () => {};
  loadChannelCatalog = () => {};
  syncChannelFilter = () => {};
  applyTranslations = () => {};
  toggleLanguage();
  assert.equal(currentLang, 'zh');
  assert.ok(get('history-summary-token-note').textContent.includes(t('analytics.inputTokens')),
    'the token split switches language immediately: ' + get('history-summary-token-note').textContent);
  assert.ok(get('history-summary-cost-note').textContent.includes(t('analytics.unknownCosts').replace('{n}', '1')),
    'cost coverage notes switch too: ' + get('history-summary-cost-note').textContent);
  // The breakdown rows' "unknown" placeholder is redrawn as well.
  renderHistorySummary({...summary, models: [{name: 'unknown', requests: 1, tokens: 1, cost_usd: 0}]});
  toggleLanguage();
  assert.equal(currentLang, 'en');
  assert.ok(get('history-model-breakdown').innerHTML.includes(t('detail.unknown')),
    'breakdown rows follow the language');
}
`+platformBehaviorRunScript)
}
