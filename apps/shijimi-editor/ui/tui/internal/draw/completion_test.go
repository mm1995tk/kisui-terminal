package draw

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
)

func TestCompletionOverlay(t *testing.T) {
	items := make([]core.CompletionItem, 15)
	for i := range items {
		items[i] = core.CompletionItem{
			Label:            string(rune('a' + i)),
			Kind:             3,
			Detail:           "",
			InsertText:       "",
			FilterText:       "",
			SortText:         "",
			TextEdit:         nil,
			InsertTextFormat: 0,
		}
	}
	tb := core.NewTab(core.NewBuffer())
	completionPopup := core.CompletionPopup{Buf: tb.Buf, All: items, Items: items, Sel: 12}
	c := &completionPopup
	ov := c.Overlay(20)
	if ov.Kind != core.OverlayCompletion || ov.At == nil || len(ov.Items) != 10 || ov.Active != 9 || i18n.Text(ov.Items[ov.Active].Label) != "m" || i18n.Text(ov.Items[0].Kind) != "func" {
		t.Errorf("overlay = %+v", ov)
	}
	if got := len(Completion(ov)); got != 10 {
		t.Errorf("drawn %d rows", got)
	}
}
