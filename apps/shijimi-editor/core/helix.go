package core

import (
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/helix"
)

// The modal editing (core/internal/feature/helix) in the editor: what it is
// told, and what the editor does about what a key asked for.

// HandleHelixKey implements Helix-style modal editing for text tabs.
func (a *Core) HandleHelixKey(in keys.Key) []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if a.FullPreview(t) {
		a.Helix.Mode = ModeNormal // e.g. after switching back to this tab from insert mode
		if !a.fullPreviewKey(in.String()) {
			a.Helix.Forget()
			a.Status.InfoText(msg.T("app.fullpreview"))
			return nil
		}
	}
	return a.edited(a.Helix.Key(in, a.shownText(t.Buf)))
}

// fullPreviewKey reports whether a key may run while the Markdown preview
// fills the editor area.
func (a *Core) fullPreviewKey(key string) bool {
	if a.Helix.InSpaceTree() {
		return a.spaceKeyAllowed(key) // the tree hides the rows that would edit the hidden buffer
	}
	return a.Helix.WithoutText(key)
}

// shownText is b as the keys of the editor need to know it.
func (a *Core) shownText(b *buffer.Buffer) helix.Shown {
	return helix.Shown{
		Buf:      b,
		Rows:     a.EditRows(),
		Page:     a.PageSize(),
		LineAt:   func(row int) int { return a.screenLine(b, row) },
		Releases: a.releases,
	}
}

// PageSize is how many rows a page scroll moves.
func (a *Core) PageSize() int { return max(1, a.EditRows()-2) }

// edited does what the outcomes of the modal editing ask of the editor.
func (a *Core) edited(outcomes []helix.Outcome) []Effect {
	var effs []Effect
	for len(outcomes) > 0 {
		o := outcomes[0]
		outcomes = outcomes[1:]
		switch o := o.(type) {
		case helix.Follow:
			a.Follow = o.Cursor
		case helix.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, o.Bad
		case helix.Leap:
			a.pushJumpFrom(o.From)
		case helix.Copied:
			a.CopyText(o.Text)
		case helix.Do:
			effs = append(effs, a.helixCommand(o.What)...)
		case helix.Leaf:
			effs = append(effs, spaceCommands[o.Name](a)...)
		case helix.Ex:
			effs = append(effs, a.ExecCommand(o.Line)...)
		case helix.SpaceKey:
			effs = append(effs, a.spaceKey(o.Key)...)
		case helix.Prompt:
			effs = append(effs, a.openCmdLine(o.Kind)...)
		case helix.Typed:
			asked := a.afterTyping(a.CurText(), o.Rune)
			if !o.Many { // with several cursors no popup opens; what is open or asked for still ends
				effs = append(effs, asked...)
			}
		case helix.Erased:
			a.LspUI.CompletionErased()
		case helix.EndCompletion:
			a.LspUI.Comp = nil
		case helix.Record:
			a.Helix.Record(o)
		case helix.PlayOn:
			// a loop, not a call for each step: there are as many as keys typed
			var on helix.Shown // a step may have closed the file: with none shown, PlayOn ends the repeat
			if t := a.CurText(); t != nil {
				on = a.shownText(t.Buf)
			}
			outcomes = append(a.Helix.PlayOn(on), outcomes...)
		case helix.HalfPage:
			a.halfPage(o)
		case helix.ScrollLine:
			effs = append(effs, a.edited(a.Helix.Hold.Scrolled(a.scrollLine(o)))...)
		case helix.NextLine:
			effs = append(effs, StartTimer{After: o.After, Fire: HoldScrollTick{Seq: o.Seq}})
		}
	}
	return effs
}

// helixCommand runs a command that a key of the modal editing asked for.
func (a *Core) helixCommand(c helix.Command) []Effect {
	switch c {
	case helix.Hover:
		return a.hover()
	case helix.Definition:
		return a.gotoDefinition()
	case helix.References:
		return a.references()
	case helix.Complete:
		return a.completion()
	case helix.Rename:
		return a.rename()
	case helix.NextDiagnostic:
		return a.gotoDiagnostic(1)
	case helix.PrevDiagnostic:
		return a.gotoDiagnostic(-1)
	case helix.NextMark:
		return a.gotoMark(1)
	case helix.PrevMark:
		return a.gotoMark(-1)
	case helix.JumpBackward:
		return a.jumpMove(-1)
	case helix.JumpForward:
		return a.jumpMove(1)
	case helix.LastFile:
		a.SwitchLast()
	case helix.ToggleComment:
		a.toggleComment()
	case helix.ScrollLeft:
		a.scrollHalfScreen(a.Cur(), -1)
	case helix.ScrollRight:
		a.scrollHalfScreen(a.Cur(), 1)
	case helix.FlipLineNumbers:
		a.flipLineNumbers()
	case helix.Find:
		return a.OpenFind()
	case helix.PasteClipboard:
		if s := a.pasteText(); s != "" {
			a.Cur().Buf.InsertBlock(s)
		}
	}
	return nil
}

// loadKeymap builds the keymap from the configuration and reports problems
// in the status line.
func (a *Core) loadKeymap() {
	w := a.Helix.Bind(a.Cfg.Keys, isSpaceCommand)
	if len(w) == 0 {
		return
	}
	m := w[0]
	if len(w) > 1 {
		m = m.Add(msg.T("keys.more", len(w)-1))
	}
	a.Status.Fail(msg.ErrOf(m))
}

// BufferPicker lists open tabs (Helix "Space b").
func (a *Core) BufferPicker() []Effect {
	tabs := slices.Clone(a.Tabs.All())
	items := make([]PaletteItem, len(tabs))
	for i, t := range tabs {
		label := t.Title()
		if t.dirty() {
			label += " ●"
		}
		items[i] = PaletteItem{
			Label:  msg.S(label),
			Detail: msg.S(cells.Visible(a.Rel(t.Path()))),
		}
	}
	return a.Pal.Pick(msg.T("helix.buffers"), items, func(i int) []Effect {
		a.pushJump()
		a.showInPane(tabs[i])
		return a.SetFocus(FocusEditor)
	})
}
