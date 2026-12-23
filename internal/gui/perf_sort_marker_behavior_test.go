package gui

import "testing"

// The Performance table sorts by count descending from the start, but the
// header only marked the active column after the first click - the initial
// view had no direction arrow at all. Init must mark the default sort.
func TestPerformanceSortMarkerOnInit(t *testing.T) {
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
  const ths = ['model','count','success_rate','avg_ms','p50_ms','p90_ms','p99_ms'].map(field => ({
    dataset: {sort: field}, classList: makeClassList(), attributes: {},
    setAttribute(k, v) { this.attributes[k] = String(v); }, getAttribute(k) { return this.attributes[k] || null; },
    addEventListener() {},
  }));
  const oldQuery = document.querySelectorAll;
  document.querySelectorAll = sel => sel === '.perf-table .sortable' ? ths : oldQuery(sel);
  PerfModule.init();
  document.querySelectorAll = oldQuery;
  const count = ths.find(th => th.dataset.sort === 'count');
  const avg = ths.find(th => th.dataset.sort === 'avg_ms');
  assert.equal(count.classList.contains('desc'), true, 'default count sort is marked descending');
  assert.equal(count.getAttribute('aria-sort'), 'descending');
  assert.equal(avg.classList.contains('desc'), false);
  assert.equal(avg.getAttribute('aria-sort'), 'none');
}
`+platformBehaviorRunScript)
}
