package gui

import "testing"

// The request and record ids in the detail dialog carry a copy button: they are
// the values a reader quotes back, and the button copies the value it shows.
func TestHistoryDetailCopiesRequestAndRecordIds(t *testing.T) {
	runPlatformBehavior(t, platformBehaviorDOMScript+`
async function checks() {
  const get = id => document.getElementById(id);
  const record = {id:'rec-123', request_id:'req-abc', model:'m', provider:'workbuddy', success:true, outcome_known:true, details_known:true, start_time:'2026-12-23T01:00:00Z', duration_ms:5};
  showHistoryDetail(record);
  const html = get('modal-body').innerHTML;
  assert.ok(html.includes('data-copy="req-abc"'), 'request id is copyable');
  assert.ok(html.includes('data-copy="rec-123"'), 'record id is copyable');
  assert.ok(html.includes('class="detail-copy"'));
  assert.ok(get('modal-body').listeners.click?.length, 'the dialog body has the delegated copy listener');

  const written = [];
  globalThis.navigator = {clipboard: {writeText: async text => { written.push(text); }}};
  const button = {dataset: {copy: 'req-abc'}, closest: sel => sel === '[data-copy]' ? button : null};
  const listener = get('modal-body').listeners.click[0];
  await listener({target: button});
  for (let i = 0; i < 5; i++) await Promise.resolve();
  assert.equal(JSON.stringify(written), JSON.stringify(['req-abc']), 'the button copies its own value');

  // A record without ids still renders dashes, not an empty copy button.
  showHistoryDetail({...record, id:'', request_id:''});
  assert.ok(!get('modal-body').innerHTML.includes('data-copy='), 'no ids, no copy button');
  for (const lang of ['en','zh']) {
    currentLang = lang;
    assert.notEqual(t('detail.copy'), 'detail.copy');
    assert.notEqual(t('detail.copied'), 'detail.copied');
  }
}
`+platformBehaviorRunScript)
}
