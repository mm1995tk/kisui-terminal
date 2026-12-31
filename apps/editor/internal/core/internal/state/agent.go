package state

import (
	"fmt"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Agents is the coding agents that talk to the editor (internal/core/internal/flow/agentlink):
// what follows from what they show and ask for in the files, the focus, the palette and the
// status line. What they ask through the control socket is in ctl.go.
type Agents struct {
	link    *agentlink.State
	desk    *desk.State
	files   stage.Files
	disk    stage.Disk // an agent may ask to save a file
	tree    *explorer.Tree
	stage   stage.Stage
	lang    *language.State // the selection that an agent is told of has diagnostics
	snippet *snippet.State
	palette *ops.Palette // the list of the marks
	status  *statusline.State
	root    string // the folder that a path is told from
}

// Agents is the coding agents with what follows from what they do.
func (a *State) Agents() Agents {
	return Agents{
		link: &a.link, desk: &a.desk, files: a.files(), disk: a.disk(), tree: a.explorer, stage: a.stage(), lang: &a.lang,
		snippet: &a.snip, palette: a.pal, status: &a.status, root: a.root,
	}
}

// sizes is the sizes of the screen, which what an agent shows is fitted to.
func (x Agents) sizes() frame.Sizes { return x.stage.Regions.Sizes() }

// did does what the outcomes of the agents ask of the editor.
func (x Agents) did(outcomes []agentlink.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case agentlink.Run:
			effs = append(effs, event.Async(func() event.Event { return event.AgentReply{Reply: o.Do()} })...)
		case agentlink.After:
			effs = append(effs, event.StartTimer{After: o.Wait, Fire: event.AgentReply{Reply: o.Then}})
		case agentlink.InDesk:
			x.files.Did(o.Outs)
		case agentlink.Placed:
			// The popups that hang from the cursor, and a completion that would replace
			// up to it, belong to where it was.
			x.lang.PlaceLeft()
			x.snippet.End()
		case agentlink.Focus:
			x.stage.Focus(regions.FocusEditor)
		case agentlink.Pick:
			effs = append(effs, x.palette.Pick(msg.T(dict.Dict.MarkListTitle), markItems(x.root, o.Marks), func(i int) []event.Effect {
				return x.did(x.link.OpenMark(x.desk, x.sizes(), x.desk.Cur(), o.Marks[i]))
			})...)
		case agentlink.Paste:
			x.stage.Paste(o.Text)
		case agentlink.Accepted:
			x.tree.RefreshIn(2) // the agent writes the file after its answer
		case agentlink.Save:
			effs = append(effs, x.did(o.Then(x.disk.Save(o.Tab)))...)
		case agentlink.Tell:
			effs = append(effs, event.ReplyIDE{To: o.To, Reply: o.Reply})
		case agentlink.Notice:
			x.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// decided does what follows from the person's answer to a change that an agent proposes.
func (x Agents) decided(outs []proposal.Outcome) []event.Effect { return x.did(x.link.Decided(outs)) }

// toured does what the outcomes of the tour ask.
func (x Agents) toured(outs []agent.Outcome) []event.Effect {
	return x.did(x.link.TourDid(x.desk, x.sizes(), outs))
}

// SendContext tells an agent the place in the file that the person is at.
func (x Agents) SendContext() []event.Effect {
	return x.did(x.link.SendContext(x.desk, x.lang))
}

// markItems is ms as the palette lists them, with their paths from root.
func markItems(root string, ms []agent.PlacedMark) []palette.Item {
	items := make([]palette.Item, len(ms))
	for i, m := range ms {
		rel := paths.RelTo(root, m.Path)
		at := fmt.Sprintf("%s:%d ", rel, m.At+1)
		about := view.AboutFile(cells.Visible(rel), "")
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
func (x Agents) stepMark(from *desk.Tab, by int) []event.Effect {
	return x.did(x.link.StepMark(x.desk, x.sizes(), from, by))
}

// markHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (x Agents) markHint() msg.Msg {
	if x.stage.Regions.Focus() != regions.FocusEditor || !x.link.OnMark(x.desk) {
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

// agentOperations is the operations on what the agents show and are told.
var agentOperations = operations{
	"send_to_agent":     func(a *State) []event.Effect { return a.Agents().SendContext() },
	"goto_next_mark":    func(a *State) []event.Effect { return a.Agents().stepMark(a.desk.CurText(), 1) },
	"goto_prev_mark":    func(a *State) []event.Effect { return a.Agents().stepMark(a.desk.CurText(), -1) },
	"remove_mark":       func(a *State) []event.Effect { return a.Agents().did(a.link.RemoveMark(&a.desk)) },
	"remove_file_marks": func(a *State) []event.Effect { return a.Agents().did(a.link.RemoveFileMarks(&a.desk)) },
	"mark_picker":       func(a *State) []event.Effect { return a.Agents().did(a.link.PickMark(&a.desk)) },
}
