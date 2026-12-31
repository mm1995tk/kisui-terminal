package state

import (
	"fmt"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The coding agents that talk to the editor (internal/core/internal/flow/agentlink): what
// follows from what they show and ask for in the files, the focus, the palette and the
// status line, and when the keys of a tour are the tour's. Their ":" commands are in ctl.go.

// linkDid does what the outcomes of the agents ask of the editor.
func (a *State) linkDid(outcomes []agentlink.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case agentlink.Run:
			effs = append(effs, async(func() Event { return AgentReply{Reply: o.Do()} })...)
		case agentlink.After:
			effs = append(effs, StartTimer{After: o.Wait, Fire: AgentReply{Reply: o.Then}})
		case agentlink.InDesk:
			a.deskDid(o.Outs)
		case agentlink.Placed:
			// The popups that hang from the cursor, and a completion that would replace
			// up to it, belong to where it was.
			a.lang.PlaceLeft()
			a.snip.End()
		case agentlink.Focus:
			effs = append(effs, a.SetFocus(regions.FocusEditor)...)
		case agentlink.Pick:
			effs = append(effs, a.pal.Pick(msg.T(dict.Dict.MarkListTitle), a.markItems(o.Marks), func(i int) []Effect {
				return a.linkDid(a.link.OpenMark(&a.desk, a.regions.Sizes(), a.desk.Cur(), o.Marks[i]))
			})...)
		case agentlink.Paste:
			if !a.regions.Layout().TermInPane {
				a.SetTerm(true)
				a.SetFocus(regions.FocusTerminal)
			}
			a.out.ui.TermPaste(o.Text)
		case agentlink.Accepted:
			a.explorer.RefreshIn(2) // the agent writes the file after its answer
		case agentlink.Save:
			effs = append(effs, a.linkDid(o.Then(a.saveTab(o.Tab)))...)
		case agentlink.Tell:
			effs = append(effs, ReplyIDE{To: o.To, Reply: o.Reply})
		case agentlink.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// SendContext tells an agent the place in the file that the person is at.
func (a *State) SendContext() []Effect { return a.linkDid(a.link.SendContext(&a.desk, &a.lang)) }

// markItems is ms as the palette lists them.
func (a *State) markItems(ms []agent.PlacedMark) []palette.Item {
	items := make([]palette.Item, len(ms))
	for i, m := range ms {
		at := fmt.Sprintf("%s:%d ", a.Rel(m.Path), m.At+1)
		about := view.AboutFile(cells.Visible(a.Rel(m.Path)), "")
		about.Lead = utf8.RuneCountInString(at)
		items[i] = palette.Item{
			Label:  msg.S(at + cells.Visible(m.Note)),
			About:  about,
			Detail: msg.S(""),
		}
	}
	return items
}

// stepMark moves to the next mark (by = 1) or the previous one (by = -1) after the cursor
// of from.
func (a *State) stepMark(from *desk.Tab, by int) []Effect {
	return a.linkDid(a.link.StepMark(&a.desk, a.regions.Sizes(), from, by))
}

// markHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (a *State) markHint() msg.Msg {
	if a.regions.Focus() != regions.FocusEditor || !a.link.OnMark(&a.desk) {
		return msg.S("")
	}
	return msg.T(dict.Dict.MarkHint)
}

// tourHasKeys reports whether the tour takes n, p, q and ? now: a tour is
// shown and the editor has the keys in Normal mode, with no key sequence
// begun and the find box closed.
func (a *State) tourHasKeys() bool {
	return a.link.Agent().Tour() != nil && a.regions.Focus() == regions.FocusEditor && a.desk.CurText() != nil &&
		a.editKeys.Mode() == editkeys.Normal && !a.editKeys.Begun() && !a.find.Open()
}

// refusedByTour reports whether there is a tour, which allows no edits, and
// tells the person so. What opens a file and edits it at once asks this first:
// the lock of round has not come to that file yet.
func (a *State) refusedByTour() bool {
	if a.link.Agent().Tour() == nil {
		return false
	}
	a.status.Fail(msg.Err(dict.Dict.ReadOnlyInTour))
	return true
}

// agentOperations is the operations on what the agents show and are told.
var agentOperations = operations{
	"send_to_agent":     (*State).SendContext,
	"goto_next_mark":    func(a *State) []Effect { return a.stepMark(a.desk.CurText(), 1) },
	"goto_prev_mark":    func(a *State) []Effect { return a.stepMark(a.desk.CurText(), -1) },
	"remove_mark":       func(a *State) []Effect { return a.linkDid(a.link.RemoveMark(&a.desk)) },
	"remove_file_marks": func(a *State) []Effect { return a.linkDid(a.link.RemoveFileMarks(&a.desk)) },
	"mark_picker":       func(a *State) []Effect { return a.linkDid(a.link.PickMark(&a.desk)) },
}
