package agents

import (
	"fmt"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/snippet"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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

// NewAgents is the coding agents with what follows from what they do.
func NewAgents(
	link *agentlink.State, desk *desk.State, files stage.Files, disk stage.Disk, tree *explorer.Tree,
	stage stage.Stage, lang *language.State, snippet *snippet.State, palette *ops.Palette,
	status *statusline.State, root string,
) Agents {
	return Agents{
		link: link, desk: desk, files: files, disk: disk, tree: tree, stage: stage, lang: lang,
		snippet: snippet, palette: palette, status: status, root: root,
	}
}

// sizes is the sizes of the screen, which what an agent shows is fitted to.
func (x Agents) sizes() frame.Sizes { return x.stage.Regions.Sizes() }

// Did does what the outcomes of the agents ask of the editor.
func (x Agents) Did(outcomes []agentlink.Outcome) []event.Effect {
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
				return x.Did(x.link.OpenMark(x.desk, x.sizes(), x.desk.Cur(), o.Marks[i]))
			})...)
		case agentlink.Paste:
			x.stage.Paste(o.Text)
		case agentlink.Accepted:
			x.tree.RefreshIn(2) // the agent writes the file after its answer
		case agentlink.Save:
			effs = append(effs, x.Did(o.Then(x.disk.Save(o.Tab)))...)
		case agentlink.Tell:
			effs = append(effs, event.ReplyIDE{To: o.To, Reply: o.Reply})
		case agentlink.Notice:
			x.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// Decided does what follows from the person's answer to a change that an agent proposes.
func (x Agents) Decided(outs []proposal.Outcome) []event.Effect { return x.Did(x.link.Decided(outs)) }

// Toured does what the outcomes of the tour ask.
func (x Agents) Toured(outs []agent.Outcome) []event.Effect {
	return x.Did(x.link.TourDid(x.desk, x.sizes(), outs))
}

// SendContext tells an agent the place in the file that the person is at.
func (x Agents) SendContext() []event.Effect {
	return x.Did(x.link.SendContext(x.desk, x.lang))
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

// StepMark moves to the next mark (by = 1) or the previous one (by = -1) after the cursor
// of from.
func (x Agents) StepMark(from *desk.Tab, by int) []event.Effect {
	return x.Did(x.link.StepMark(x.desk, x.sizes(), from, by))
}

// MarkHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (x Agents) MarkHint() msg.Msg {
	if x.stage.Regions.Focus() != regions.FocusEditor || !x.link.OnMark(x.desk) {
		return msg.S("")
	}
	return msg.T(dict.Dict.MarkHint)
}
