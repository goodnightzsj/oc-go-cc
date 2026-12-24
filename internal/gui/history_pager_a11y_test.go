package gui

import "testing"

// The pager used to be a bare "Page 2 / 9" text span between Previous and
// Next: no role, no announcement when the page changed, and nothing saying the
// numbers are pages. It now carries role=status and a localized aria-label.
func TestHistoryPagerAnnouncesLocalizedPage(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const info = document.getElementById('history-pageinfo');
  historyTotal = 450; historySize = 50; historyPage = 3;
  for (const lang of ['en','zh']) {
    currentLang = lang;
    renderHistoryPager();
    assert.equal(info.getAttribute('role'), 'status', 'page counter announces changes');
    assert.ok(info.getAttribute('aria-label').includes('3') && info.getAttribute('aria-label').includes('9'),
      'the label names the page and the total: ' + info.getAttribute('aria-label'));
    assert.notEqual(info.getAttribute('aria-label'), 'history.pageLabel', 'label must be translated in ' + lang);
  }
  currentLang = 'en';
  renderHistoryPager();
  assert.equal(info.getAttribute('aria-label'), 'Page 3 of 9');
  currentLang = 'zh';
  renderHistoryPager();
  assert.equal(info.getAttribute('aria-label'), '第 3 页，共 9 页');
}
`+platformBehaviorRunScript)
}
