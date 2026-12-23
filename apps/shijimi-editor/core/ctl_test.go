package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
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

func ctlCall(a *Core, r ctl.Request) ctl.Response {
	ch := make(chan CtlAnswer, 1)
	for _, e := range a.handleCtl(CtlCall{Req: r, Reply: ch}) {
		if rc, ok := e.(ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire(tt)
}

func TestCtlDiffTurnsOnGitDiffMode(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	if r := ctlCall(a, ctl.Request{
		Cmd:   "diff",
		Path:  f,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Fatalf("diff: %+v", r)
	}
	if !a.Gd.On || a.CurText() == nil || a.CurText().Buf.Path != f {
		t.Errorf("on=%v cur=%v", a.Gd.On, a.CurText())
	}
}

func TestCtlExec(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.md")
	os.WriteFile(f, []byte("# a\n"), 0o644)
	a := newCoreAt(dir, f)

	r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  "nosuch",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	})
	if r.OK || r.Error != "ex.unknowncmd(nosuch)" {
		t.Errorf("unknown: %+v", r)
	}
	for _, line := range []string{":q", ":q!", ":wq", ":bc!", "qa"} {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  line,
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK || r.Error == "" {
			t.Errorf("%s should be refused: %+v", line, r)
		}
	}
	for _, line := range []string{":o", ":pr", ":pr foo", ":theme", ":symbol", ":action", ":grep", ":replace"} {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  line,
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK || a.Pal.Open {
			t.Errorf("%s should need a human: %+v open=%v", line, r, a.Pal.Open)
		}
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  "  ",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Errorf("empty: %+v", r)
	}
	a.CurText().Buf.Dirty = true
	for range 2 {
		if r := ctlCall(a, ctl.Request{
			Cmd:   "exec",
			Line:  ":bc",
			Op:    "",
			Path:  "",
			Text:  "",
			Stops: nil,
		}); r.OK {
			t.Errorf("bc with unsaved changes: %+v", r)
		}
	}
	if len(a.Tabs) != 1 || a.closing.tab {
		t.Errorf("tab lost or confirmClose left on: tabs=%d confirm=%v", len(a.Tabs), a.closing.tab)
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "exec",
		Line:  ":reload",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Errorf("reload with unsaved changes: %+v", r)
	}
}

func TestReviewToRoot(t *testing.T) {
	core := Core{
		Root:   "/repo/sub",
		GitTop: "/repo",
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
		Tabs:           nil,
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
	if got := a.ReviewToRoot("sub/pkg/f.go"); got != "pkg/f.go" {
		t.Errorf("with gitTop: %q", got)
	}
	a.GitTop = ""
	if got := a.ReviewToRoot("pkg/f.go"); got != "pkg/f.go" {
		t.Errorf("without gitTop: %q", got)
	}
}

func TestCtlOpenOpensTheFileAndFocusesTheEditor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "b.txt")
	os.WriteFile(f, []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	a.Focus = FocusExplorer
	if r := ctlCall(a, ctl.Request{
		Cmd:   "open",
		Path:  f,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Fatalf("open: %+v", r)
	}
	if a.CurText() == nil || a.CurText().Buf.Path != f || a.Focus != FocusEditor {
		t.Errorf("cur=%v focus=%v", a.CurText(), a.Focus)
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "open",
		Path:  "b.txt",
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Error("a relative path must be refused")
	}
}

func TestCtlChangesKeyActsOnlyWhenTheGUIShowsTheList(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "s",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Error("refused outside diff mode")
	}
	a.Gd.On, a.Gd.Base = true, BaseHead
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "s",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Error("refused when the shj shows the list itself")
	}
	a.GUI.SetChanges(true)
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "space",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK || !a.GUI.changesSpace {
		t.Errorf("space: %+v", r)
	}
	// The next key is the Space's, with the keys of any editor.
	f := filepath.Join(a.Root, "t.txt")
	os.WriteFile(f, []byte("x\n"), 0o644)
	if !a.OpenFile(f) {
		t.Fatal("open")
	}
	before := a.CurText().Buf.Cur
	a.HandleKey(keys.Key{
		Code:        'w',
		Text:        "w",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if !a.GUI.changesSpace || a.Helix.Pending != "space w" {
		t.Errorf("after w: changesSpace=%v pending=%q", a.GUI.changesSpace, a.Helix.Pending)
	}
	if !a.GUI.changesSpace {
		t.Error("Space w waits for one more key")
	}
	a.HandleKey(keys.Key{
		Code:        'l',
		Text:        "l",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if a.GUI.changesSpace || a.Helix.Pending != "" || a.CurText().Buf.Cur != before || a.CurText().dirty() {
		t.Errorf("after l: changesSpace=%v pending=%q", a.GUI.changesSpace, a.Helix.Pending)
	}
	a.Helix.Pending = ""
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "r",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Errorf("r: %+v", r)
	}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "j",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); r.OK {
		t.Error("a key the GUI handles itself must be refused")
	}
}

func TestSpaceGCAsksTheGUIChanges(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	calls := 0
	a.GUI.SetFocusChanges(func() error { calls++; return nil })
	a.Gd.On, a.Gd.Base = true, BaseHead
	a.GUI.SetChanges(true)
	a.SpaceMode("g", "c")
	a.focusChangesList()
	if calls != 2 || a.Focus == FocusChanges {
		t.Errorf("calls=%d focus=%v", calls, a.Focus)
	}
	// The diff mode against a pull request keeps the shj's own list.
	a.Gd.Base = BasePR
	a.SpaceMode("g", "c")
	if calls != 2 || a.Focus != FocusChanges {
		t.Errorf("PR: calls=%d focus=%v", calls, a.Focus)
	}
}

func TestChangesOfThePRGoToTheGUIOnlyWhenItAnswersChangesPR(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.Gd.On, a.Gd.Base = true, BasePR
	a.GUI.SetChanges(true)
	if !a.ChangesListShown() || a.ChangesListInGUI() {
		t.Error("a kisui without changesPR: the shj shows the PR list itself")
	}
	if d, _ := a.ChangesReport(); d != nil {
		t.Errorf("reported to a kisui without changesPR: %+v", d)
	}
	a.GUI.SetChangesPR(true)
	if a.ChangesListShown() || !a.ChangesListInGUI() {
		t.Error("changesPR: the GUI has the PR list")
	}
	d, _ := a.ChangesReport()
	if d == nil || d.Base != ctl.BasePR {
		t.Fatalf("PR report: %+v", d)
	}
	a.Gd.Files = []*diff.File{{
		NewPath: "a.txt",
		OldPath: "",
		Status:  "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}, {
		NewPath: "b.txt",
		OldPath: "",
		Status:  "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}}
	a.Gd.Rv.Viewed = map[string]bool{"a.txt": true}
	d, _ = a.ChangesReport()
	if len(d.Files) != 2 || !d.Files[0].Viewed || d.Files[1].Viewed {
		t.Errorf("PR report viewed: %+v", d.Files)
	}
	a.Gd.Base = BaseHead
	if d, _ := a.ChangesReport(); d == nil || d.Base != "" || d.Files[0].Viewed {
		t.Errorf("HEAD report: %+v", d)
	}
}

func TestCtlDiffKeepsThePRMode(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n"), 0o644)
	a := newCoreAt(dir, "")
	a.GUI.SetChanges(true)
	a.GUI.SetChangesPR(true)
	a.Gd.On, a.Gd.Base = true, BasePR
	// A file of the list opens with the PR mode kept.
	in := filepath.Join(a.GitTopDir(), "a.txt")
	a.Gd.ByAbs = map[string]*diff.File{in: {
		NewPath: "a.txt",
		Status:  "modified",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}}
	if r := ctlCall(a, ctl.Request{
		Cmd:   "diff",
		Path:  in,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK || !a.Gd.On || a.Gd.Base != BasePR {
		t.Fatalf("from the list: %+v on=%v base=%q", r, a.Gd.On, a.Gd.Base)
	}
	// shj diff (no path) is a diff against HEAD.
	a.Gd.ByAbs = nil
	if r := ctlCall(a, ctl.Request{
		Cmd:   "diff",
		Op:    "",
		Path:  "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK || a.Gd.Base != BaseHead {
		t.Fatalf("shj diff: %+v base=%q", r, a.Gd.Base)
	}
	a.Gd.On, a.Gd.Base = true, BasePR
	if r := ctlCall(a, ctl.Request{
		Cmd:   "changes-key",
		Line:  "space",
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); !r.OK {
		t.Errorf("changes-key space in PR mode: %+v", r)
	}
}
