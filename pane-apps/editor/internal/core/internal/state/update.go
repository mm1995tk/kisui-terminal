package state

import (
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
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
	a.Field().Typed(msg, ver)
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
	a.FindBox().Settle()
	a.desk.SyncHeads()
	a.desk.Lock(a.link.Agent().Tour() != nil) // the stops are lines of the files as they were when the agent wrote it
	a.files().LeaveReadOnly()
	a.files().Did(a.desk.TakeRefused())
	a.status.Settle(a.desk.SideDoc())
	a.ask.Settle(a.status.Msg(), a.editKeys.InSpaceTree())
	a.lang.Sync(a.desk.All())
	a.link.TellSelection(&a.desk)
	a.clip.Aim(a.route().Aim())
	return event.Batch(effs, a.settleSaves(), a.saves().Schedule(), a.PreviewMedia().Sync(), LexTabs(&a.desk), a.language().Did(a.lang.Semantic(a.desk.All())))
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
		if a.clip.Hold(msg) {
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
	if a.clip.Hold(in) {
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
				if !a.clip.Hold(one) {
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
// pointer's popups, the signature help) and hands the key to what
// gets one, in the order of route.Next, until one of them has a use for it.
func (a *State) HandleKey(in keys.Key) []event.Effect {
	a.status.Clear()
	if a.lang.Popups().Sig().Open() && (in.String() == "esc" || !a.lang.SignatureShown(&a.desk)) {
		a.lang.Popups().Sig().Close()
	}
	if a.lang.Popups().Hover().ByPointer() {
		// A popup the pointer opened never takes keys: it closes whatever has the
		// focus, and the key goes on to it.
		a.lang.Popups().Hover().Close()
	}
	a.pulls.Review().ClosePointerCard() // the same for a comment card the pointer opened
	if a.regions.Help() != a.route().Area() {
		// The `?` list of a place that no longer has the keys (the pointer moved
		// the focus, a popup came over it) does not come back.
		a.regions.CloseHelp()
	}

	for to := a.route().Next(route.Nobody); to != route.Nobody; to = a.route().Next(to) {
		if effs, handled := a.give(to, in); handled {
			return effs
		}
	}
	return nil
}
