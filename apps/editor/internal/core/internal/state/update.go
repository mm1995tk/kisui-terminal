package state

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Update takes a keys.Event or an Event (or one of the front end's notices:
// KeyReleased, ReleasesReported, RestartReported, Sizes, Layout), brings the state up to date (transients,
// split, last tab, LSP, selection) and returns the Effects of the message and
// the ones every round owes (auto-save, preview, lexing).
func (a *State) Update(msg any) []Effect {
	a.settleViews()
	if a.embedded == nil {
		return a.round(a.handle(msg))
	}
	_, _, ver := a.FieldText()
	effs := a.handle(msg)
	a.fieldTyped(msg, ver)
	return a.round(effs)
}

// Apply is Update for a change that is not a message: fn changes the state
// (the TUI's mouse handling and terminal events), and the round's bookkeeping follows
// as after any message.
func (a *State) Apply(fn func() []Effect) []Effect {
	a.settleViews()
	return a.round(fn())
}

// round brings the state up to date after a message and adds the Effects
// every round owes to effs.
func (a *State) round(effs []Effect) []Effect {
	a.KeepTransients()
	a.settlePanes()
	a.findTab()
	a.syncHeads()
	a.lockForTour()
	a.leaveReadOnly()
	a.tellRefused()
	a.settleRefusal()
	a.SyncLSP()
	a.NotifySelection()
	return Batch(effs, a.ScheduleAutoSave(), a.SyncPreview(), a.LexTabs(), a.SemanticTabs())
}

func (a *State) handle(msg any) []Effect {
	switch msg := msg.(type) {
	case Event:
		return a.HandleEvent(msg)
	case ReleasesReported:
		a.releases = msg.On
	case RestartReported:
		a.restarts = msg.On
	case KeyReleased:
		a.editKeys.Hold.Released(msg.Key)
		a.lineFlipRelease(msg.Key)
	case keys.Event:
		return a.handleInput(msg)
	case Sizes:
		a.SetSizes(msg)
	case Layout:
		a.SetLayout(msg)
	}
	return nil
}

// handleInput takes a keys.Event from whichever front end made it.
func (a *State) handleInput(in keys.Event) []Effect {
	switch msg := in.(type) {
	case keys.Key:
		a.previews.DropSel()
		a.editKeys.Hold.Pressed(msg) // another key ends the scroll
		a.lineFlipOtherKey(msg)
		a.lspUI.Hover.StaleMouse() // a pending mouse hover is stale once the user types
		// Fast typing can deliver several runes in one message; Helix-style
		// commands need them one at a time.
		if utf8.RuneCountInString(msg.Text) > 1 {
			var cmds [][]Effect
			for _, r := range msg.Text {
				cmds = append(cmds, a.HandleKey(keys.Key{
					Code:        r,
					Text:        string(r),
					Mod:         msg.Mod,
					ShiftedCode: 0,
					BaseCode:    0,
					Repeat:      false,
				}))
			}
			return Batch(cmds...)
		}
		return a.HandleKey(msg)
	case keys.Paste:
		a.lspUI.Hover.StaleMouse()
		return a.HandlePaste(msg)
	}
	return nil
}

// HandleKey is the entry for every key press: it closes what a key closes (the
// pointer's popups, the signature help) and hands the key to whatever takes
// it: an open overlay, the command line, the resize mode, or the focused
// region.
func (a *State) HandleKey(in keys.Key) []Effect {
	key := in.String()
	a.status.Msg = msg.S("")
	if a.lspUI.Sig.Open() && (key == "esc" || !a.sigVisible()) {
		a.lspUI.Sig.Close()
	}
	if a.lspUI.Hover.At != nil {
		// A popup the pointer opened never takes keys: it closes whatever has the
		// focus, and the key goes on to it.
		a.lspUI.Hover.Close()
	}
	if c := a.review.Card; c != nil && c.ByPointer {
		a.review.CloseCard() // the same for a comment card the pointer opened
	}
	if a.keyHelp != a.activeArea() {
		// The `?` list of a place that no longer has the keys (the pointer moved
		// the focus, a popup came over it) does not come back.
		a.keyHelp = AreaNone
	}

	if a.embedded != nil && a.fieldKey(in) {
		return nil
	}
	if a.leaving != nil {
		return a.handleConfirmKey(key)
	}
	if a.trust.Ask != nil {
		return a.handleTrustKey(key)
	}
	if a.search.Open {
		return a.HandleSearchKey(in)
	}
	if a.pal.Open {
		return a.paletteInput(in)
	}
	if a.review.Composer != nil {
		return a.HandleComposerKey(in)
	}
	if a.confirm != nil {
		return a.handleConfirmKey(key)
	}
	if a.proposals.Len() > 0 {
		return a.handleProposalKey(in)
	}
	if a.agent.Context != nil {
		return a.HandleContextKey(in)
	}
	if a.cmd.Open {
		return a.onSide(func(t *Tab) []Effect { return a.handleCmdlineKey(t, in) })
	}
	if a.finding() {
		return a.onSide(func(*Tab) []Effect { return a.handleFindKey(in) })
	}
	if a.InResizeMode() {
		if ResizeExitKey(key) {
			a.layout.ResizeMode = false
			a.status.Clear()
		} else {
			a.status.Info(msg.T(dict.Dict.ResizeHint))
		}
		a.out.ui.ResizeKey(key)
		return nil
	}
	if a.review.Card != nil {
		if cmd, handled := a.handleCardKey(in); handled {
			return cmd
		}
	}
	if p := a.agent.Point.Cur(); p != nil && p.Bubble && a.focus != FocusTerminal {
		// The bubble of a pointing closes at a key that does not go to the
		// terminal (where the person may be talking to the agent): Esc only
		// closes it, any other key closes it and goes on.
		a.agent.Point.CloseBubble()
		if key == "esc" {
			return nil
		}
	}
	if a.lspUI.Hover.Text != "" {
		if d := hoverScrollKey(key); d != 0 {
			a.lspUI.Hover.ScrollBy(d)
			return nil
		}
		switch key {
		case "y":
			return a.CopyHover()
		case "tab":
			a.lspUI.Hover.NextSection()
			return nil
		case "z":
			a.lspUI.Hover.ToggleZoom()
			return nil
		}
		a.lspUI.Hover.Text = ""
		if key == "esc" {
			return nil
		}
	}
	if a.lspUI.Comp != nil {
		if cmd, handled := a.handleCompletionKey(in); handled {
			return cmd
		}
	}
	if a.snip.Key(key, a.typedInto()) {
		a.follow = true
		return nil
	}

	if a.focus == FocusTerminal {
		// The shell owns the keyboard; only these two stay global. Ctrl+J is not
		// one of them: many terminals send Shift+Enter as LF, which arrives as
		// ctrl+j, and the program in the shell takes it as a newline.
		switch key {
		case "ctrl+q":
			return a.Quit()
		case "ctrl+`":
			return a.ToggleTerm()
		}
		a.out.ui.TermKey(in)
		return nil
	}

	if a.single && singleBlocked(key) {
		return nil
	}
	switch key {
	case "ctrl+q":
		return a.Quit()
	case "ctrl+s":
		return a.save()
	case "ctrl+`":
		return a.ToggleTerm()
	}

	switch a.focus {
	case FocusExplorer:
		return a.HandleExplorerKey(in)
	case FocusChanges:
		return a.handleChangesKey(in)
	case FocusEditor, FocusTerminal:
		// the editor's keys, after the switch
	}
	t := a.Cur()
	if t == nil {
		// The first screen: its keys are those of the Space tree.
		if a.editKeys.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "space":
			a.editKeys.Pending = " "
		case "esc", "tab":
			a.SetSide(true)
			return a.SetFocus(FocusExplorer)
		}
		return nil
	}
	switch t.Kind() {
	case TabImage:
		if a.editKeys.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "q", "esc":
			return a.CloseTab(true)
		case "space":
			a.editKeys.Pending = " "
		}
		return nil
	case TabText:
		// the editor's keys, after the switch
	}
	if a.tourHasKeys() {
		// n, p, q and ? are the tour's while it lasts (the editor's n and p come
		// back when it ends); any other key goes on to the editor.
		if key == "p" && a.agent.Tour.At == 0 {
			a.refusedByTour() // there is no stop before: the person means to paste
		}
		if cmd, handled := a.areaKey(AreaTour, key); handled {
			return cmd
		}
	}
	return a.onSide(func(t *Tab) []Effect { return a.HandleEditKey(t, in) })
}
