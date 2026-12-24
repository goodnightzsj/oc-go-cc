package gui

import (
	"strings"
	"testing"
)

// The quota tab used to put aria-live on the account-card containers, which
// are rebuilt wholesale on every poll and on every loading-state toggle. A
// screen reader therefore re-announced the entire quota section every 20
// seconds. The one live region is now the status line (#quota-meta); the card
// containers, and the per-platform sections around them, carry no live-region
// attribute of their own.
func TestQuotaPollingContainersAreNotLiveRegions(t *testing.T) {
	page := readEmbeddedAsset(t, "assets/index.html")
	start := strings.Index(page, `id="quota-meta"`)
	if start < 0 {
		t.Fatal("quota-meta status line is missing")
	}
	// Look at the opening tag around the id rather than the whole document.
	tagStart := strings.LastIndex(page[:start], "<")
	tagEnd := strings.Index(page[start:], ">") + start
	tag := page[tagStart : tagEnd+1]
	if !strings.Contains(tag, `role="status"`) || !strings.Contains(tag, `aria-live="polite"`) {
		t.Errorf("quota-meta must be the quota status line, got %s", tag)
	}
	for _, id := range []string{"quota-accounts", "quota-unavailable", "quota-openrouter", "quota-commandcode",
		"quota-cline-pass", "quota-workbuddy", "quota-bedrock"} {
		at := strings.Index(page, `id="`+id+`"`)
		if at < 0 {
			t.Fatalf("%s is missing from index.html", id)
		}
		open := strings.LastIndex(page[:at], "<")
		close := strings.Index(page[at:], ">") + at
		if el := page[open : close+1]; strings.Contains(el, "aria-live") {
			t.Errorf("%s is rebuilt every poll and must not be a live region: %s", id, el)
		}
	}
}
