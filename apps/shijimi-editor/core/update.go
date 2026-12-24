package core

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
)

// Update takes a keys.Event or an Event (or one of the front end's notices:
// KeyReleased, ReleasesReported, Sizes, Layout), brings the state up to date (transients,
// split, last tab, LSP, selection) and returns the Effects of the message and
// the ones every round owes (auto-save, preview, lexing).
func (a *Core) Update(msg any) []Effect {
	a.settleViews()
	return a.round(a.handle(msg))
}

// Apply is Update for a change that is not a message: fn changes the state
// (the TUI's mouse handling and terminal events), and the round's bookkeeping follows
// as after any message.
func (a *Core) Apply(fn func() []Effect) []Effect {
	a.settleViews()
	return a.round(fn())
}

// round brings the state up to date after a message and adds the Effects
// every round owes to effs.
func (a *Core) round(effs []Effect) []Effect {
	a.KeepTransients()
	a.settlePanes()
	a.syncHeads()
	a.leaveReadOnly()
	a.tellRefused()
	a.SyncLSP()
	a.NotifySelection()
	return Batch(effs, a.ScheduleAutoSave(), a.SyncPreview(), a.LexTabs(), a.SemanticTabs())
}

func (a *Core) handle(msg any) []Effect {
	switch msg := msg.(type) {
	case Event:
		return a.HandleEvent(msg)
	case ReleasesReported:
		a.releases = msg.On
	case KeyReleased:
		a.Helix.Hold.Released(msg.Key)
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
func (a *Core) handleInput(in keys.Event) []Effect {
	switch msg := in.(type) {
	case keys.Key:
		a.Previews.DropSel()
		a.Helix.Hold.Pressed(msg) // another key ends the scroll
		a.lineFlipOtherKey(msg)
		a.LspUI.Hover.StaleMouse() // a pending mouse hover is stale once the user types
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
		a.LspUI.Hover.StaleMouse()
		return a.HandlePaste(msg)
	}
	return nil
}

// HandleKey is the entry for every key press: it closes what a key closes (the
// pointer's popups, the signature help) and hands the key to whatever takes
// it: an open overlay, the command line, the resize mode, or the focused
// region.
func (a *Core) HandleKey(in keys.Key) []Effect {
	key := in.String()
	// The question "discard and close?" is answered by asking to close again, by
	// any key that does it (Space b d, or a key the user bound to :bc). It ends
	// with the first key that neither asks again nor continues a Space sequence.
	a.closing.asked = false
	defer func() {
		if !a.closing.asked && key != "q" && key != "esc" && !a.Helix.InSpaceTree() {
			a.closing.tab = false
		}
	}()
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	if a.LspUI.Sig.Open() && (key == "esc" || !a.sigVisible()) {
		a.LspUI.Sig.Close()
	}
	if a.LspUI.Hover.At != nil {
		// A popup the pointer opened never takes keys: it closes whatever has the
		// focus, and the key goes on to it.
		a.LspUI.Hover.Close()
	}
	if c := a.Review.Card; c != nil && c.ByPointer {
		a.Review.CloseCard() // the same for a comment card the pointer opened
	}
	if key != "ctrl+q" {
		a.closing.quit = false
	}
	if a.keyHelp != a.activeArea() {
		// The `?` list of a place that no longer has the keys (the pointer moved
		// the focus, a popup came over it) does not come back.
		a.keyHelp = AreaNone
	}

	if a.Trust.Ask != nil {
		return a.handleTrustKey(key)
	}
	if a.Search.Open {
		return a.HandleSearchKey(in)
	}
	if a.Pal.Open {
		return a.paletteInput(in)
	}
	if a.Review.Composer != nil {
		return a.HandleComposerKey(in)
	}
	if a.Confirm != nil {
		return a.handleConfirmKey(key)
	}
	if a.Proposals.Len() > 0 {
		return a.handleProposalKey(in)
	}
	if a.Agent.Context != nil {
		return a.HandleContextKey(in)
	}
	if a.Cmd.Open {
		return a.onSide(func(t *Tab) []Effect { return a.handleCmdlineKey(t, in) })
	}
	if a.InResizeMode() {
		if ResizeExitKey(key) {
			a.layout.ResizeMode = false
			a.Status.Clear()
		} else {
			a.Status.Info("resize.hint")
		}
		a.port.ResizeKey(key)
		return nil
	}
	if a.GUI.changesSpace {
		// The Space the GUI pressed in its CHANGES list: this key follows it, whatever has the focus here.
		a.GUI.changesSpace = false
		if key == "esc" {
			a.Helix.Pending = ""
			return nil
		}
		if !a.Helix.InSpaceTree() {
			a.Helix.Pending = " "
		}
		cmd := a.spaceKey(key)
		// A group of the Space tree waits for one more key, which follows the same way.
		a.GUI.changesSpace = a.Helix.InSpaceTree()
		return cmd
	}
	if a.Review.Card != nil {
		if cmd, handled := a.handleCardKey(in); handled {
			return cmd
		}
	}
	if p := a.Agent.Point.Cur(); p != nil && p.Bubble && a.Focus != FocusTerminal {
		// The bubble of a pointing closes at a key that does not go to the
		// terminal (where the person may be talking to the agent): Esc only
		// closes it, any other key closes it and goes on.
		a.Agent.Point.CloseBubble()
		if key == "esc" {
			return nil
		}
	}
	if a.LspUI.Hover.Text != "" {
		if d := hoverScrollKey(key); d != 0 {
			a.LspUI.Hover.ScrollBy(d)
			return nil
		}
		switch key {
		case "y":
			return a.CopyHover()
		case "tab":
			a.LspUI.Hover.NextSection()
			return nil
		case "z":
			a.LspUI.Hover.ToggleZoom()
			return nil
		}
		a.LspUI.Hover.Text = ""
		if key == "esc" {
			return nil
		}
	}
	if a.LspUI.Comp != nil {
		if cmd, handled := a.handleCompletionKey(in); handled {
			return cmd
		}
	}
	if a.snip.Key(key, a.typedInto()) {
		a.Follow = true
		return nil
	}

	if a.Focus == FocusTerminal {
		// The shell owns the keyboard; only these two stay global. Ctrl+J is not
		// one of them: many terminals send Shift+Enter as LF, which arrives as
		// ctrl+j, and the program in the shell takes it as a newline.
		switch key {
		case "ctrl+q":
			return a.Quit()
		case "ctrl+`":
			return a.ToggleTerm()
		}
		a.port.TermKey(in)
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

	switch a.Focus {
	case FocusExplorer:
		return a.HandleExplorerKey(in)
	case FocusChanges:
		return a.handleChangesKey(in)
	case FocusEditor, FocusTerminal:
		// the editor's keys, after the switch
	}
	t := a.Cur()
	if t == nil {
		if a.GUI.treeHidden {
			// The keys stay in the editor with no tab to show: the Space leader works
			// here as it does in the tree.
			if a.Helix.InSpaceTree() {
				return a.spaceKey(key)
			}
			if key == "space" {
				a.Helix.Pending = " "
				return nil
			}
		}
		if key == "esc" || key == "tab" || key == "space" {
			a.SetSide(true)
			return a.SetFocus(FocusExplorer)
		}
		return nil
	}
	switch t.Kind() {
	case TabImage:
		if a.Helix.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "q", "esc":
			return a.CloseTab(true)
		case "space":
			a.Helix.Pending = " "
		}
		return nil
	case TabText:
		// the editor's keys, after the switch
	}
	if a.tourHasKeys() {
		// n, p, q and ? are the tour's while it lasts (the editor's n and p come
		// back when it ends); any other key goes on to the editor.
		if cmd, handled := a.areaKey(AreaTour, key); handled {
			return cmd
		}
	}
	return a.onSide(func(t *Tab) []Effect { return a.dispatchEditorKey(t, in) })
}

// dispatchEditorKey hands a key to the editor: the find bar, or the keys of the mode.
func (a *Core) dispatchEditorKey(t *Tab, in keys.Key) []Effect {
	if a.Find.Open {
		return a.handleFindKey(t, in)
	}
	return a.HandleHelixKey(t, in)
}
