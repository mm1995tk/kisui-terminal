package editor

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/helix"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
)

// The modal editing (internal/core/internal/feature/helix) in the editor: what it is
// told, and what the editor does about what a key asked for.

// HandleHelixKey implements Helix-style modal editing for text tabs. The key acts
// on t.
func (a *State) HandleHelixKey(t *Tab, in keys.Key) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if a.FullPreview(t) {
		a.Helix.Mode = helix.Normal // e.g. after switching back to this tab from insert mode
		if !a.fullPreviewKey(in.String()) {
			a.Helix.Forget()
			a.Status.InfoText(msg.T("app.fullpreview"))
			return nil
		}
	}
	return a.edited(t, a.Helix.Key(in, a.shownText(t)))
}

// fullPreviewKey reports whether a key may run while the Markdown preview
// fills the editor area.
func (a *State) fullPreviewKey(key string) bool {
	if a.Helix.InSpaceTree() {
		return a.spaceKeyAllowed(key) // the tree hides the rows that would edit the hidden buffer
	}
	return a.Helix.WithoutText(key)
}

// shownText is the text of t as the keys of the editor need to know it.
func (a *State) shownText(t *Tab) helix.Shown {
	return helix.Shown{
		Buf:      t.Buf,
		Rows:     a.EditRows(),
		Page:     a.PageSize(),
		LineAt:   func(row int) int { return a.screenLine(t, t.Buf, row) },
		Releases: a.releases,
	}
}

// PageSize is how many rows a page scroll moves.
func (a *State) PageSize() int { return max(1, a.EditRows()-2) }

// edited does what the outcomes of the modal editing in t ask of the editor.
func (a *State) edited(t *Tab, outcomes []helix.Outcome) []Effect {
	var effs []Effect
	for len(outcomes) > 0 {
		o := outcomes[0]
		outcomes = outcomes[1:]
		t = a.sameSide(t)
		switch o := o.(type) {
		case helix.Follow:
			a.Follow = o.Cursor
		case helix.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, o.Bad
		case helix.Leap:
			a.pushJumpFrom(t, o.From)
		case helix.Copied:
			a.keepYank(t, o.Text, o.At)
			a.copyOnly(o.Text)
		case helix.Yanked:
			a.keepYank(t, o.Text, o.At)
		case helix.Do:
			effs = append(effs, a.helixCommand(t, o.What)...)
		case helix.Leaf:
			effs = append(effs, spaceCommands[o.Name](a)...)
			t = a.Cur()
		case helix.Ex:
			effs = append(effs, a.ExecCommand(o.Line)...)
		case helix.SpaceKey:
			effs = append(effs, a.spaceKey(o.Key)...)
			t = a.Cur()
		case helix.Prompt:
			effs = append(effs, a.openCmdLine(o.Kind)...)
		case helix.Typed:
			asked := a.afterTyping(t, o.Rune)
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
			if t.IsText() {
				on = a.shownText(t)
			}
			outcomes = append(a.Helix.PlayOn(on), outcomes...)
		case helix.HalfPage:
			a.halfPage(t, o)
		case helix.ScrollLine:
			effs = append(effs, a.edited(t, a.Helix.Hold.Scrolled(a.scrollLine(t, o)))...)
		case helix.NextLine:
			effs = append(effs, StartTimer{After: o.After, Fire: HoldScrollTick{Seq: o.Seq}})
		}
	}
	return effs
}

// helixCommand runs a command that a key of the modal editing in t asked for.
func (a *State) helixCommand(t *Tab, c helix.Command) []Effect {
	switch c {
	case helix.Hover:
		return a.hover(t)
	case helix.Definition:
		return a.gotoDefinition(t)
	case helix.References:
		return a.references(t)
	case helix.Complete:
		return a.completion(t)
	case helix.Rename:
		return a.rename(t)
	case helix.NextDiagnostic:
		return a.gotoDiagnostic(t, 1)
	case helix.PrevDiagnostic:
		return a.gotoDiagnostic(t, -1)
	case helix.NextMark:
		return a.gotoMark(t, 1)
	case helix.PrevMark:
		return a.gotoMark(t, -1)
	case helix.JumpBackward:
		return a.jumpMove(t, -1)
	case helix.JumpForward:
		return a.jumpMove(t, 1)
	case helix.LastFile:
		a.SwitchLast(t)
	case helix.ToggleComment:
		a.toggleComment(t)
	case helix.ScrollLeft:
		a.scrollHalfScreen(t, -1)
	case helix.ScrollRight:
		a.scrollHalfScreen(t, 1)
	case helix.FlipLineNumbers:
		a.flipLineNumbers()
	case helix.Find:
		return a.OpenFind(t, false)
	case helix.FindBackward:
		return a.OpenFind(t, true)
	case helix.PasteClipboard:
		if s := a.pasteText(); s != "" {
			t.Buf.InsertBlock(s)
		}
	}
	return nil
}

// loadKeymap builds the keymap from the configuration and reports problems
// in the status line.
func (a *State) loadKeymap() {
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

// aboutTab is what the row of t in the buffer picker is about.
func (a *State) aboutTab(t *Tab) *view.About {
	if t.Path() == "" {
		return nil
	}
	rel := cells.Visible(a.Rel(t.Path()))
	dir := filepath.Dir(rel)
	if dir == "." {
		dir = ""
	}
	return view.AboutFile(rel, dir)
}

// BufferPicker lists open tabs (Helix "Space b"), the one seen last first and the
// current one at the end, so that Enter goes back to the file before.
func (a *State) BufferPicker() []Effect {
	tabs := a.Tabs.Recent()
	items := make([]palette.Item, len(tabs))
	for i, t := range tabs {
		label := t.Title()
		if t.dirty() {
			label += " ●"
		}
		items[i] = palette.Item{
			Label:  msg.S(label),
			Detail: msg.S(cells.Visible(a.Rel(t.Path()))),
			About:  a.aboutTab(t),
		}
	}
	return a.Pal.Pick(msg.T("helix.buffers"), items, func(i int) []Effect {
		a.pushJump()
		a.showInPane(tabs[i])
		return a.SetFocus(FocusEditor)
	})
}
