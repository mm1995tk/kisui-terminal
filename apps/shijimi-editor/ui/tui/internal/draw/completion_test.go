package draw

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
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
	tab := core.Tab{
		Buf:       core.NewBuffer(),
		Kind:      0,
		Hl:        nil,
		Lang:      nil,
		AutoVer:   0,
		Transient: false,
		Img:       nil,
		Dv:        nil,
		Md:        core.MdPreview{Mode: 0, W: 0, Top: 0},
	}
	tb := &tab
	completionPopup := core.CompletionPopup{Tab: tb, All: items, Items: items, Sel: 12}
	c := &completionPopup
	ov := c.Overlay(20)
	if ov.Kind != screen.OverlayCompletion || ov.At == nil || len(ov.Items) != 10 || ov.Active != 9 || i18n.Text(ov.Items[ov.Active].Label) != "m" || i18n.Text(ov.Items[0].Kind) != "func" {
		t.Errorf("overlay = %+v", ov)
	}
	if got := len(Completion(ov)); got != 10 {
		t.Errorf("drawn %d rows", got)
	}
}
