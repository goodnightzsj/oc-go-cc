package gui

import "testing"

// The Quick Model Test picker's option text carries the context window and the
// word "ctx"; that word was hard-coded English while the catalog and fallback
// pickers already translate it through catalog.ctx.
func TestTestModelOptionContextLabelIsLocalized(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const select = document.getElementById('test-model');
  const provider = document.getElementById('test-provider');
  TestModule.testModelSelect = select;
  TestModule.testProviderSelect = provider;
  TestModule.catalogModels = [{id: 'm', provider: 'cline-pass', context_window: 128000, input_per_m: 1, output_per_m: 2}];
  for (const lang of ['en', 'zh']) {
    currentLang = lang;
    TestModule.renderModels();
    const text = select.children.map(o => o.textContent).join(' | ');
    assert.ok(text.includes('128K ' + t('catalog.ctx')), lang + ' option must use the localized context word: ' + text);
    assert.ok(!text.includes('128K ctx') || lang === 'en', 'the Chinese option must not keep the English ctx: ' + text);
  }
}
`+platformBehaviorRunScript)
}
