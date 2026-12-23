package core

import (
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
)

// HandlePaste sends a bracketed paste to whatever has the keyboard, the same
// way HandleKey routes keys. Overlays that take no text ignore it.
func (a *Core) HandlePaste(in keys.Paste) []Effect {
	if a.Trust.Ask != nil {
		// nothing happens until the question is answered (handleTrustKey)
		return nil
	}
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	switch {
	case a.Search.Open:
		return a.searchInput(in)
	case a.Pal.Open:
		return a.paletteInput(in)
	case a.Composer != nil:
		a.Composer.Ta.InsertString(in.Content)
		return nil
	case a.Confirm != nil:
		return nil
	case a.Proposals.Len() > 0, a.Agent.Context != nil, a.InResizeMode():
		return nil
	case a.Cmd.Open:
		return a.cmdlineInput(in)
	case a.Focus == FocusTerminal:
		s := strings.ReplaceAll(strings.ReplaceAll(in.Content, "\r\n", "\r"), "\n", "\r")
		a.port.TermPaste(s)
		return nil
	case a.Focus != FocusEditor:
		return nil
	}
	t := a.CurText()
	if t == nil {
		return nil
	}
	if a.Find.Open {
		return a.findInputUpdate(in)
	}
	if a.Helix.Mode != ModeInsert {
		return nil
	}
	if a.FullPreview(t) {
		a.Status.InfoText(msg.T("app.fullpreview"))
		return nil
	}
	s := strings.ReplaceAll(in.Content, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	a.LspUI.Comp = nil
	a.Follow = true
	t.Buf.ForEachCursor(func() { t.Buf.InsertBlock(s) })
	return nil
}

// Typed returns the text a key press types, or "" for keys that type nothing
// (named keys and Ctrl/Alt combinations).
func Typed(msg keys.Key) string {
	if msg.Mod.Has(keys.ModCtrl) || msg.Mod.Has(keys.ModAlt) {
		return ""
	}
	return msg.Text
}

// lineInputUpdate passes a key or a paste to a one-line field. Ctrl+V pastes
// from the clipboard (the field itself does not read it).
func (a *Core) lineInputUpdate(l *widget.InputField, in keys.Event) {
	if k, ok := in.(keys.Key); ok && k.String() == "ctrl+v" {
		if l.Focused() {
			l.Insert(a.pasteText())
		}
		return
	}
	l.Update(in)
}
