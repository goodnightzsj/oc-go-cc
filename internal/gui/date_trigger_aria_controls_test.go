package gui

import (
	"strings"
	"testing"
)

// Both date-range triggers open a dialog popover; aria-expanded alone does not
// say which popover it is, so each now names its dialog with aria-controls.
func TestDateRangeTriggersNameTheirPopover(t *testing.T) {
	page, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{
		`id="history-date-trigger" aria-haspopup="dialog" aria-expanded="false" aria-controls="history-date-popover"`,
		`id="analytics-date-trigger" aria-haspopup="dialog" aria-expanded="false" aria-controls="analytics-date-popover"`,
	} {
		if !strings.Contains(string(page), marker) {
			t.Errorf("index.html missing trigger/popover link: %s", marker)
		}
	}
}
