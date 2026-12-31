package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The hover popup in the editor: asked for with K, or by resting the pointer on
// a word.

// hoverBlocked reports whether something that owns the keys is open, so a popup must
// not appear over it.
func (a *State) hoverBlocked() bool { return a.taker() != takerNone }

// DragHover is the pointer, whose press began on the text of the hover popup
// (HoverPopup.StartSel), at p of it: the selection goes there, and letting go
// (release) copies it.
func (a *State) DragHover(p lspui.HoverPt, release bool) []Effect {
	return a.language().popupsDid(a.lang.Popups().Hover().DragSel(p, release))
}

// pointerRests is the pointer resting on a cell of the editor, over the
// character at pos (ok: there is one), whose word is word. inBox says it is on
// the open hover popup. It starts the dwell timer for the word, or leaves a
// popup that the pointer is reading or whose word it is still on.
func (a *State) pointerRests(pos buffer.Pos, word lspui.WordSpan, ok, inBox bool) []Effect {
	return a.language().popupsDid(a.lang.Popups().Hover().Rest(pos, word, ok, inBox))
}

// HoverDwell asks the language server about the word under a resting pointer.
func (a *State) HoverDwell(msg HoverDwell) []Effect {
	if a.regions.Focus() != regions.FocusEditor || a.hoverBlocked() {
		return nil
	}
	return a.language().did(a.lang.Dwelt(&a.desk, msg.Seq))
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ copied lspui.Copied }

func (HoverCopiedFade) isEvent() {}

// copyHoverSection copies section i of the hover popup (the copy icon of a
// heading copies its section). Its icon shows the copy for a moment.
func (a *State) copyHoverSection(i int) []Effect {
	return a.language().popupsDid(a.lang.Popups().Hover().Copy(i))
}

// openHoverLink opens a link of the popup that was clicked.
func (a *State) openHoverLink(url string) { a.webPages().open(url) }
