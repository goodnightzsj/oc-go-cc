package gui

import "testing"

// The inactive tab panels are display:none by CSS, so sighted readers never see
// them; a screen reader could still walk into their controls because nothing
// carried a semantic hidden state. activateTab now marks every panel
// aria-hidden="true" except the shown one ("false", never absent, so a switch
// back clears it).
func TestTabPanelsMarkHiddenTabsForAssistiveTech(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const makeClassList = () => {
    const set = new Set();
    return {
      add(...n) { n.forEach(x => set.add(x)); }, remove(...n) { n.forEach(x => set.delete(x)); },
      toggle(name, force) { const on = force === undefined ? !set.has(name) : !!force; on ? set.add(name) : set.delete(name); return on; },
      contains(name) { return set.has(name); },
    };
  };
  // The markup ships the initial state: overview visible, the rest hidden.
  const panels = [...page.matchAll(/<div class="tab-content[^"]*" id="tab-([^"]+)"( aria-hidden="[^"]+")?>/g)];
  const byTab = new Map(panels.map(([, tab, attr]) => [tab, (attr || '').includes('false') ? 'false' : attr ? 'true' : null]));
  assert.equal(byTab.size, 8, 'every tab panel declares its hidden state');
  assert.equal(byTab.get('overview'), 'false', 'the boot panel is exposed');
  for (const [tab, state] of byTab) {
    if (tab !== 'overview') assert.equal(state, 'true', 'inactive panel starts hidden: ' + tab);
  }

  const get = id => document.getElementById(id);
  const tabs = [...byTab.keys()].map(tab => {
    const el = {dataset: {tab}, classList: makeClassList(), attributes: {},
      setAttribute(k, v) { this.attributes[k] = String(v); }, getAttribute(k) { return this.attributes[k] || null; },
      scrollIntoView() {}};
    get('nav-' + tab).dataset.tab = tab;
    return el;
  });
  const panelOf = tab => ({classList: makeClassList(), attributes: {},
    setAttribute(k, v) { this.attributes[k] = String(v); }, getAttribute(k) { return this.attributes[k] || null; }});
  const panelEls = [...byTab.keys()].map(tab => { const el = panelOf(tab); el.id = 'tab-' + tab; return el; });
  const panelsById = new Map(panelEls.map(el => [el.id, el]));
  const oldGet = document.getElementById;
  document.getElementById = id => panelsById.get(id) || oldGet(id);
  const oldQuery = document.querySelectorAll;
  document.querySelectorAll = sel => sel === '.tab' ? tabs
    : sel === '.tab-content' ? panelEls
    : sel === '.chart-tip' ? [] : oldQuery(sel);
  refreshVisibleTab = () => {};
  activateTab('history');
  for (const el of panelEls) {
    const name = el.id.slice(4);
    assert.equal(el.getAttribute('aria-hidden'), name === 'history' ? 'false' : 'true', 'only the active panel is exposed: ' + name);
    assert.equal(el.classList.contains('active'), name === 'history', 'class and aria state agree: ' + name);
  }
  activateTab('settings');
  for (const el of panelEls) {
    const name = el.id.slice(4);
    assert.equal(el.getAttribute('aria-hidden'), name === 'settings' ? 'false' : 'true', 'the previous panel is hidden again: ' + name);
  }
  document.querySelectorAll = oldQuery;
}
`+platformBehaviorRunScript)
}
