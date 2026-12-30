package state

import (
	"context"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The hover popup in the editor: asked for with K, or by resting the pointer on
// a word.

// hover asks the language server about the word under the cursor.
func (a *State) hover(t *Tab) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	// The place is taken now: the cursor may move before the request runs.
	asked := lspui.AtCursor(t.Buf)
	path, lp := t.Buf.Path, lspdata.PosOf(t.Buf, asked.Pos())
	return a.lspRequest(t, "hoverProvider", func(ctx context.Context, c *lsp.Client, _ *Tab) Event {
		text, err := c.Hover(ctx, path, lp)
		if err != nil {
			return lspErrMsg{err: err}
		}
		return HoverMsg{Text: text, Mouse: nil, Cursor: asked}
	})
}

// hoverBlocked reports whether something that owns the keys is open (palette,
// project search, context menu, command line, find box, resize mode, agent proposal), so
// a popup must not appear over it.
func (a *State) hoverBlocked() bool {
	return a.agent.Context != nil || a.overlayOpen() || a.cmd.Open || a.finding() || a.InResizeMode() || a.proposals.Len() > 0 || a.review.Composer != nil || a.yesNo() != nil
}

// DragHover is the pointer, whose press began on the text of the hover popup
// (HoverPopup.StartSel), at p of it: the selection goes there, and letting go
// (release) copies it.
func (a *State) DragHover(p lspui.HoverPt, release bool) []Effect {
	return a.lspDid(a.lspUI.Hover.DragSel(p, release))
}

// pointerRests is the pointer resting on a cell of the editor, over the
// character at pos (ok: there is one), whose word is word. inBox says it is on
// the open hover popup. It starts the dwell timer for the word, or leaves a
// popup that the pointer is reading or whose word it is still on.
func (a *State) pointerRests(pos buffer.Pos, word lspui.WordSpan, ok, inBox bool) []Effect {
	return a.lspDid(a.lspUI.Hover.Rest(pos, word, ok, inBox))
}

// HoverDwell asks the language server about the word under a resting pointer.
func (a *State) HoverDwell(msg HoverDwell) []Effect {
	if a.focus != FocusEditor || a.hoverBlocked() {
		return nil
	}
	asked, ok := a.lspUI.Hover.Dwelt(msg.Seq, a.shownBuf())
	if !ok {
		return nil
	}
	t := a.Cur()
	if t == nil || t.Kind() != TabText || t.Lang == nil {
		return nil
	}
	c := a.clientWith(t, "hoverProvider")
	if c == nil {
		return nil // no server yet: stay silent, the pointer did not ask for an error
	}
	a.SyncLSP()
	path, lp := t.Buf.Path, lspdata.PosOf(t.Buf, asked.Pos())
	return []Effect{RunLSP{Run: func(ctx context.Context) Event {
		text, err := c.Hover(ctx, path, lp)
		if err != nil {
			return nil
		}
		return HoverMsg{Text: text, Mouse: &asked, Cursor: lspui.AtCursor(nil)}
	}}}
}

// hoverScrollKey maps a key to a hover scroll amount (0 = not a scroll key).
func hoverScrollKey(key string) int {
	switch key {
	case "ctrl+d", "pgdown":
		return 5
	case "ctrl+u", "pgup":
		return -5
	}
	return 0
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ copied lspui.Copied }

func (HoverCopiedFade) isEvent() {}

// copyHoverSection copies section i of the hover popup (the copy icon of a
// heading copies its section). Its icon shows the copy for a moment.
func (a *State) copyHoverSection(i int) []Effect { return a.lspDid(a.lspUI.Hover.Copy(i)) }

// CopyHover copies the current section of the popup (y).
func (a *State) CopyHover() []Effect { return a.copyHoverSection(a.lspUI.Hover.Focus()) }

// openHoverLink opens a link of the popup that was clicked.
func (a *State) openHoverLink(url string) { a.openURL(url) }
