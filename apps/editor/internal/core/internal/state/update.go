package state

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// Update takes a keys.Event or an Event (or one of the front end's notices:
// KeyReleased, ReleasesReported, RestartReported, Sizes, Layout), brings the state up to date (transients,
// split, last tab, LSP, selection) and returns the Effects of the message and
// the ones every round owes (auto-save, preview, lexing).
func (a *State) Update(msg any) []event.Effect {
	a.desk.SettleTexts()
	if a.embedded == nil {
		return a.round(a.handle(msg))
	}
	_, _, ver := a.Field().Text()
	effs := a.handle(msg)
	a.Field().typed(msg, ver)
	return a.round(effs)
}

// Apply is Update for a change that is not a message: fn changes the state
// (the TUI's mouse handling and terminal events), and the round's bookkeeping follows
// as after any message.
func (a *State) Apply(fn func() []event.Effect) []event.Effect {
	a.desk.SettleTexts()
	return a.round(fn())
}

// round brings the state up to date after a message and adds the Effects
// every round owes to effs.
func (a *State) round(effs []event.Effect) []event.Effect {
	a.desk.Settle()
	a.closeTextPopups()
	a.FindBox().tab()
	a.desk.SyncHeads()
	a.desk.Lock(a.link.Agent().Tour() != nil) // the stops are lines of the files as they were when the agent wrote it
	a.files().LeaveReadOnly()
	a.files().Did(a.desk.TakeRefused())
	a.status.Settle(sideDoc(&a.desk))
	a.ask.Settle(a.status.Msg(), a.editKeys.InSpaceTree())
	a.lang.Sync(a.desk.All())
	a.link.TellSelection(&a.desk)
	if a.clip.on && !a.clip.aim.set {
		a.clip.aim = a.aim()
	}
	return event.Batch(effs, a.settleSaves(), a.saves().Schedule(), a.PreviewMedia().Sync(), LexTabs(&a.desk), a.language().Did(a.lang.Semantic(a.desk.All())))
}

// sideDoc is the text of d that the cursor is in, nil when it is in none.
func sideDoc(d *desk.State) *buffer.Doc {
	if t := d.Side(); t.IsText() {
		return t.Buf.Doc
	}
	return nil
}

func (a *State) handle(msg any) []event.Effect {
	switch msg := msg.(type) {
	case event.Event:
		return a.HandleEvent(msg)
	case event.ReleasesReported:
		a.releases = msg.On
	case event.RestartReported:
		a.restarts = msg.On
	case event.KeyReleased:
		if a.clip.hold(msg) {
			return nil
		}
		a.editKeys.Released(msg.Key)
		a.lineFlip.released(msg.Key)
	case keys.Event:
		return a.handleInput(msg)
	case frame.Sizes:
		a.Regions().SetSizes(msg)
	case frame.Layout:
		a.Regions().SetLayout(msg)
	}
	return nil
}

// handleInput takes a keys.Event from whichever front end made it.
func (a *State) handleInput(in keys.Event) []event.Effect {
	if a.clip.hold(in) {
		return nil
	}
	switch msg := in.(type) {
	case keys.Key:
		a.desk.Previews().DropSel()
		a.editKeys.Pressed(msg) // another key ends the scroll
		a.lineFlip.otherKey(msg, a.releases)
		a.lang.Popups().Hover().StaleMouse() // a pending mouse hover is stale once the user types
		// Fast typing can deliver several runes in one message; Helix-style
		// commands need them one at a time.
		if utf8.RuneCountInString(msg.Text) > 1 {
			var cmds [][]event.Effect
			for _, r := range msg.Text {
				one := keys.Key{
					Code:        r,
					Text:        string(r),
					Mod:         msg.Mod,
					ShiftedCode: 0,
					BaseCode:    0,
					Repeat:      false,
				}
				if !a.clip.hold(one) {
					cmds = append(cmds, a.HandleKey(one))
				}
			}
			return event.Batch(cmds...)
		}
		return a.HandleKey(msg)
	case keys.Paste:
		a.lang.Popups().Hover().StaleMouse()
		return a.HandlePaste(msg)
	}
	return nil
}

// HandleKey is the entry for every key press: it closes what a key closes (the
// pointer's popups, the signature help) and hands the key to whatever takes
// it: what takes every key while it is open (taker), or the focused region.
func (a *State) HandleKey(in keys.Key) []event.Effect {
	key := in.String()
	a.status.Clear()
	if a.lang.Popups().Sig().Open() && (key == "esc" || !a.lang.SignatureShown(&a.desk)) {
		a.lang.Popups().Sig().Close()
	}
	if a.lang.Popups().Hover().ByPointer() {
		// A popup the pointer opened never takes keys: it closes whatever has the
		// focus, and the key goes on to it.
		a.lang.Popups().Hover().Close()
	}
	a.pulls.Review().ClosePointerCard() // the same for a comment card the pointer opened
	if a.regions.Help() != a.activeArea() {
		// The `?` list of a place that no longer has the keys (the pointer moved
		// the focus, a popup came over it) does not come back.
		a.regions.CloseHelp()
	}

	if a.embedded != nil && a.Field().key(in) {
		return nil
	}
	if effs, handled := a.keyTo(a.taker(), in); handled {
		return effs
	}
	at := a.keysAt()
	if at == placeTerminal {
		return a.terminalKey(in)
	}
	if at == placeCard {
		if cmd, handled := a.handleCardKey(in); handled {
			return cmd
		}
		at = a.keysAt() // the key closed the card and goes on
	}
	if p := a.link.Agent().Point().Cur(); p != nil && p.Bubble {
		// The bubble of a pointing closes at a key that does not go to the
		// terminal (where the person may be talking to the agent): Esc only
		// closes it, any other key closes it and goes on.
		a.link.Agent().Point().CloseBubble()
		if key == "esc" {
			return nil
		}
	}
	if at == placeText {
		if outs, handled := a.lang.Popups().Hover().Key(key); handled {
			return a.language().PopupsDid(outs)
		}
		if outs, handled := a.lang.CompletionKey(&a.desk, key); handled {
			return a.language().PopupsDid(outs)
		}
		if a.snip.Key(key, a.textKeys().typedInto()) {
			a.desk.Follow()
			return nil
		}
	}

	if a.single && singleBlocked(key) {
		return nil
	}
	switch key {
	case "ctrl+q":
		return a.Leaving().Quit()
	case "ctrl+s", "super+s":
		return shown(a.saves().Save())
	case "ctrl+`":
		a.stage().ToggleTerm()
		return nil
	}

	switch at {
	case placeTree:
		return a.HandleExplorerKey(in)
	case placeChanges:
		return a.handleChangesKey(in)
	case placeTerminal, placeCard:
		// they had the key above
	case placeText:
		// the editor's keys, after the switch
	}
	t := a.desk.Cur()
	if t == nil {
		// The first screen: its keys are those of the Space tree.
		if a.editKeys.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "space":
			a.editKeys.EnterSpace("")
		case "esc", "tab":
			a.stage().ToSide(regions.FocusExplorer)
		}
		return nil
	}
	switch t.Kind() {
	case desk.TabImage:
		if a.editKeys.InSpaceTree() {
			return a.spaceKey(key)
		}
		switch key {
		case "q", "esc":
			return a.Closing().Close(true)
		case "space":
			a.editKeys.EnterSpace("")
		}
		return nil
	case desk.TabText:
		// the editor's keys, after the switch
	}
	if a.tourHasKeys() {
		// n, p, q and ? are the tour's while it lasts (the editor's n and p come
		// back when it ends); any other key goes on to the editor.
		if key == "p" && a.link.Agent().Tour().At == 0 {
			a.edits().RefusedByTour() // there is no stop before: the person means to paste
		}
		if cmd, handled := a.areaKey(regions.AreaTour, key); handled {
			return cmd
		}
	}
	return a.onSide(func(t *desk.Tab) []event.Effect { return a.HandleEditKey(t, in) })
}

// terminalKey is a key while the terminal has the keys. The shell owns the keyboard; only
// these two stay global. Ctrl+J is not one of them: many terminals send Shift+Enter as LF,
// which arrives as ctrl+j, and the program in the shell takes it as a newline.
func (a *State) terminalKey(in keys.Key) []event.Effect {
	switch in.String() {
	case "ctrl+q":
		return a.Leaving().Quit()
	case "ctrl+`":
		a.stage().ToggleTerm()
		return nil
	}
	a.out.ui.TermKey(in)
	return nil
}
