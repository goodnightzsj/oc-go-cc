package gui

import "testing"

// Editing a Settings field without saving and then reloading or closing the
// tab loses the edit; the beforeunload guard asks the browser to confirm only
// while the form actually has unsaved changes (the same flag the "N unsaved
// fields" label is built from).
func TestSettingsBeforeUnloadGuardFollowsUnsavedEdits(t *testing.T) {
	runPlatformBehavior(t, navigationBehaviorDOMScript+`context.windowListeners=windowListeners;
async function checks() {
  const get = id => document.getElementById(id);
  const config = {host:'127.0.0.1',port:3456,commandcode:{timeout_ms:1000}};
  fetch = async () => ({ok:true,json:async()=>config});
  await loadProxyConfig();
  updateConfigChangeCount();
  const guard = (windowListeners.beforeunload || [])[0];
  assert.ok(guard, 'the beforeunload guard is registered once');
  let prevented = false;
  let event = {preventDefault() { prevented = true; }, returnValue: 'x'};
  guard(event);
  assert.equal(unsavedConfigChanges, false, 'a loaded, untouched form is not dirty');
  assert.equal(prevented, false, 'a clean form does not warn');
  assert.equal(event.returnValue, 'x', 'a clean form leaves returnValue alone');

  get('cfg-commandcode-timeout').value = '2000';
  updateConfigChangeCount();
  assert.equal(unsavedConfigChanges, true, 'an edited field is an unsaved change');
  prevented = false;
  event = {preventDefault() { prevented = true; }, returnValue: 'x'};
  guard(event);
  assert.equal(prevented, true, 'unsaved edits arm the guard');
  assert.equal(event.returnValue, '', 'the browser shows its leave confirmation');

  // Clearing the edit disarms it again.
  get('cfg-commandcode-timeout').value = '1000';
  updateConfigChangeCount();
  prevented = false;
  event = {preventDefault() { prevented = true; }, returnValue: 'x'};
  guard(event);
  assert.equal(prevented, false, 'a clean form stops warning after the edits are cleared');
}
`+platformBehaviorRunScript)
}
