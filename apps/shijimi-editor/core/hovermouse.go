package core

import (
	"context"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
)

// MouseHover reports whether resting the pointer on a word shows its hover.
func (a *Core) MouseHover() bool { return a.Cfg.Editor.MouseHover }

// HoverBlocked reports whether something that owns the keys is open (palette,
// project search, context menu, command line, resize mode, agent proposal), so
// a popup must not appear over it.
func (a *Core) HoverBlocked() bool {
	return a.Agent.Context != nil || a.overlayOpen() || a.Cmd.Open || a.InResizeMode() || a.Proposals.Len() > 0 || a.Review.Composer != nil || a.Confirm != nil
}

// HoverDwell asks the language server about the word under a resting pointer.
func (a *Core) HoverDwell(msg HoverDwell) []Effect {
	if a.Focus != FocusEditor || a.HoverBlocked() {
		return nil
	}
	asked, ok := a.LspUI.Hover.Dwelt(msg.Seq, a.shownBuf())
	if !ok {
		return nil
	}
	t := a.Cur()
	if t == nil || t.Kind() != TabText || t.Lang == nil {
		return nil
	}
	c := a.Lsp.client(t, "hoverProvider")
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
		return HoverMsg{Text: text, Mouse: &asked}
	}}}
}
