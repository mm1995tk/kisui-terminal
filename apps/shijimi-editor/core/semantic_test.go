package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/picture"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/syntax"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/jumplist"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/markdown"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/proposal"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/snippet"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/trust"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/ide"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// A server's answer draws its colors over chroma's (the arrival of the reply
// is the only thing core does here; the colors are syntax's).
func TestSemanticReply(t *testing.T) {
	tb := paneTab("var x int")
	tb.Hl = syntax.NewHighlighter("a.go")
	a := newCoreWithText(t, "x\n")
	a.Tabs = append(a.Tabs, tb)
	lexed(a)
	lines := tb.Hl.SemanticAsked(tb.Buf)
	if tb.Hl.SemanticBehind(tb.Buf) {
		t.Error("asked again while a request is under way")
	}
	a.HandleEvent(SemanticMsg{H: tb.Hl, Lines: lines, Ok: true, Roles: lspui.SemanticRoles(lines, []lspdata.SemanticToken{{
		Line:      0,
		StartChar: 4,
		Length:    1,
		Type:      "function",
		Modifiers: nil,
	}})})
	if c := tb.Hl.Colors(tb.Buf); c[0][4] != theme.Current().Syntax.Function || c[0][0] == "" {
		t.Errorf("colors = %q", c)
	}
}

// An image tab has no highlighter; asking for semantic tokens must skip it.
func TestSemanticTabsSkipsImageTab(t *testing.T) {
	core := Core{
		Tabs: []*Tab{NewImageTab(picture.Load("x.png"))},
		sizes: Sizes{
			ScreenW:      0,
			ScreenH:      0,
			EditRows:     0,
			EditorCols:   0,
			TextCols:     0,
			DiffBaseCols: 0,
		},
		layout: Layout{
			SideShown:     false,
			TermShown:     false,
			ExplorerShare: 0,
			ResizeMode:    false,
			TermInPane:    false,
		},
		GUI: GUIFront{
			treeHidden:    false,
			changes:       false,
			changesPR:     false,
			focusExplorer: nil,
			focusChanges:  nil,
			changesSpace:  false,
		},
		keyHelp:        0,
		Root:           "",
		GitTop:         "",
		Cfg:            nil,
		port:           nil,
		releases:       false,
		copyOnOpenFail: "",
		Lsp:            nil,
		Focus:          0,
		Explorer:       nil,
		shared:         nil,
		Pal:            nil,
		symbolServer:   nil,
		Search:         nil,
		jumps:          jumplist.List{},
		Active:         0,
		Branch:         "",
		Gd: gitDiff{State: gitdiff.State{
			On:       false,
			Base:     "",
			Right:    "",
			Head:     "",
			Rev:      "",
			Pr:       nil,
			Split:    false,
			Left:     false,
			Files:    nil,
			Rows:     nil,
			ByAbs:    nil,
			Sel:      0,
			SelDir:   "",
			Closed:   nil,
			Scroll:   0,
			Loading:  false,
			Err:      msg.Msg{Key: "", Args: nil},
			Gen:      0,
			Ticks:    0,
			PrSeq:    0,
			Stale:    nil,
			StaleAll: false,
			Drift: HeadDrift{Ref: "", PR: false, Sync: prhost.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			}},
			Rv: gitdiff.Review{
				Num:     0,
				Threads: nil,
				Pending: nil,
				Viewed:  nil,
				Sync: prhost.Sync{
					Known:      false,
					Ahead:      0,
					Behind:     0,
					NotFetched: false,
				},
				Seq: 0,
			},
		}},
		onLeft:   false,
		Confirm:  nil,
		Trust:    folderTrust{State: trust.State{Restricted: false, Ask: nil}, pr: waitingPR{open: nil, seq: 0}},
		Card:     nil,
		Composer: nil,
		Helix: HelixState{
			keymap:         helixKeymap{normal: nil, sel: nil, insert: nil},
			Mode:           0,
			Pending:        "",
			count:          0,
			lastSearch:     "",
			searchBackward: false,
			dot:            dotRepeat{last: nil, rec: nil, replaying: false},
		},
		Cmd: CmdLine{
			Open:  false,
			kind:  "",
			input: widget.InputField{Width: 0, Placeholder: msg.Msg{Key: "", Args: nil}, Pos: 0},
			from:  buffer.Pos{Row: 0, Col: 0},
		},
		Find:  FindBar{Open: false, Input: widget.InputField{Width: 0, Placeholder: msg.Msg{Key: "", Args: nil}, Pos: 0}, origin: buffer.Pos{Row: 0, Col: 0}},
		snip:  snippet.State{},
		LspUI: lspui.NewState(),
		Agent: agent.State{
			Point:   agent.Pointing{},
			Tour:    nil,
			Marks:   agent.Marks{},
			Context: nil,
		},
		copied:    titleCopied{path: "", seq: 0},
		noteFit:   noteFit{tab: nil, marks: 0, shown: false},
		IDE:       IDELink{server: nil, sel: ide.SelectionTracker{}, asked: nil},
		Proposals: proposal.State{},
		Clipboard: "",
		Status:    StatusMsg{Msg: msg.Msg{Key: "", Args: nil}, Err: false},
		closing:   closeAsk{quit: false, tab: false, asked: false},
		Follow:    false,
		dragging:  false,
		Hold: holdScroll{
			Buf:  nil,
			dir:  0,
			ext:  false,
			code: 0,
			Keep: false,
		},
		HoldSeq:  0,
		LineFlip: false,
		single:   false,
		Panes: PaneSplit{
			Split:     false,
			Pane:      0,
			Other:     nil,
			Prev:      nil,
			otherPrev: nil,
		},
		seenTab:  nil,
		Commands: nil,
		Previews: markdown.State{
			Mermaid: nil,
			Images:  nil,
			Gen:     0,
			Sel: markdown.Sel{
				On:       false,
				Dragging: false,
				A:        TextPos{Row: 0, Col: 0},
				B:        TextPos{Row: 0, Col: 0},
			},
		},
	}
	a := &core
	if got := a.SemanticTabs(); got != nil {
		t.Errorf("SemanticTabs() = %v, want nil", got)
	}
}
