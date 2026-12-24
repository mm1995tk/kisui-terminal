package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

func TestStaleFileShowsMarks(t *testing.T) {
	a, file := prApp(t)
	a.Update(tea.WindowSizeMsg{Width: 220, Height: 40})
	a.areas.sideW = 40
	a.core.Review.Threads = []*core.PrThread{
		{
			ID:       "T1",
			Path:     "a.txt",
			Lines:    core.PrLineRange(core.PrHead, 0, 10),
			Comments: []core.PrComment{{Author: "rev", Body: "hmm", Created: time.Time{}}},
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			ID:       "T2",
			Path:     "a.txt",
			File:     true,
			Comments: []core.PrComment{{Author: "rev", Body: "file", Created: time.Time{}}},
			Lines:    core.PrLines{},
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	a.core.Review.Viewed = map[string]bool{"b.txt": true}
	view := ansi.Strip(a.render())
	for _, s := range []string{"● ファイルへのコメント 1", "viewed 1/2", "●2"} {
		if !strings.Contains(view, s) {
			t.Errorf("clean: view lacks %q", s)
		}
	}
	dv := a.core.DiffFor(a.core.CurText())
	if mark := a.core.CommentMark(a.core.CurText()); mark == nil || mark(dv.NewIdx[9], false) == "" || mark(dv.NewIdx[8], false) != "" {
		t.Error("no marker on line 10")
	}
	orig, _ := os.ReadFile(file)
	os.WriteFile(file, append(orig, []byte("more\n")...), 0o644)
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BasePR, a.core.Gd.Pr).(core.ChangesLoadedMsg))
	view = ansi.Strip(a.render())
	for _, s := range []string{"a.txt ✎", "✎ 手元で変更あり（PR の最新コミットと違う）", "● コメント 2（行には表示しません。Space v t で一覧）"} {
		if !strings.Contains(view, s) {
			t.Errorf("stale: view lacks %q", s)
		}
	}
	if a.core.CommentMark(a.core.CurText()) != nil {
		t.Error("markers drawn on a stale file")
	}
}

func TestCommentOnLines(t *testing.T) {
	a, _ := prApp(t)
	b := a.core.CurText().Buf
	// far from the change: GitHub would refuse it
	b.Cur = core.Pos{Row: 0, Col: 0}
	a.core.ReviewKey("c")
	if a.core.Review.Composer != nil || !a.core.Status.Err {
		t.Fatal("comment outside the hunk was accepted")
	}
	// lines 9..11 selected (Helix x on 9, then extended)
	anchor := core.Pos{Row: 8, Col: 0}
	b.Anchor, b.Cur = &anchor, core.Pos{Row: 11, Col: 0}
	a.core.ReviewKey("c")
	if a.core.Review.Composer == nil {
		t.Fatalf("no editor: %s", a.core.Status.Msg)
	}
	a.core.Review.Composer.Ta.InsertString("前置き")
	a.core.HandleComposerKey(core.Key{
		Code:        's',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if v := a.core.Review.Composer.Ta.Value(); !strings.HasPrefix(v, "前置き\n```suggestion\nlinei\nchanged\nlinek\n```") {
		t.Errorf("suggestion block: %q", v)
	}
	a.core.Review.Composer.Ta.SetValue("見てください")
	a.core.HandleComposerKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if a.core.Review.Composer != nil || len(a.core.Review.Pending) != 1 {
		t.Fatal("comment not added")
	}
	th := a.core.Review.Pending[0]
	if th.Path != "a.txt" || th.Lines != core.PrLineRange(core.PrHead, 9, 11) || th.Comments[0].Body != "見てください" {
		t.Errorf("thread = %+v", th)
	}
	if st := ansi.Strip(a.renderStatus()); !strings.Contains(st, "未送信コメント 1 件") {
		t.Errorf("status: %q", st)
	}
	// the marker shows on the last line, and Space v t opens the card
	b.Anchor, b.Cur = nil, core.Pos{Row: 10, Col: 0}
	a.core.ReviewKey("t")
	if a.core.Review.Card == nil || a.core.Review.Card.Thread != th {
		t.Fatal("card not opened")
	}
	if !strings.Contains(ansi.Strip(a.render()), "見てください") {
		t.Error("card not drawn")
	}
	// x deletes a comment that was not sent
	a.core.HandleKey(textKey("x"))
	if a.core.Review.Card != nil || len(a.core.Review.Pending) != 0 {
		t.Error("x did not delete the pending comment")
	}
}

func TestSpaceVMenu(t *testing.T) {
	a, _ := prApp(t)
	a.core.CurText().Buf.Cur = core.Pos{Row: 9, Col: 0}
	press(a, " ")
	if !strings.Contains(ansi.Strip(a.render()), "Review (PR)") {
		t.Error("Space menu lacks v")
	}
	press(a, "v")
	if a.core.Helix.Pending != "space v" || !strings.Contains(ansi.Strip(a.render()), "Approve and submit") {
		t.Fatalf("pending=%q", a.core.Helix.Pending)
	}
	press(a, "C")
	if a.core.Review.Composer == nil || !strings.Contains(tr(a.core.Review.Composer.Title), "Comment on the file: a.txt") {
		t.Fatal("Space v C did not open the editor")
	}
	a.core.Review.Composer.Ta.SetValue("全体")
	a.core.HandleKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if len(a.core.Review.Pending) != 1 || !a.core.Review.Pending[0].File {
		t.Fatal("file comment not added")
	}
	// outside a pull request, the guide has no Space v and the key does nothing
	a.core.OpenDiff(core.BaseHead)
	press(a, " ")
	if strings.Contains(ansi.Strip(a.render()), "Review (PR)") {
		t.Error("Space menu shows v outside a pull request")
	}
	press(a, "v")
	if a.core.Helix.Pending != "" {
		t.Errorf("pending=%q", a.core.Helix.Pending)
	}
}

func TestApplySuggestion(t *testing.T) {
	a, file := prApp(t)
	thread := core.PrThread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    core.PrLineRange(core.PrHead, 10, 11),
		Comments: []core.PrComment{{Author: "r", Body: "```suggestion\nfixed\n```", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	a.core.Review.Threads = []*core.PrThread{th}
	prCard := core.PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.core.Review.Card = &prCard
	if !strings.Contains(ansi.Strip(a.render()), "s apply suggestion") {
		t.Error("hint lacks s")
	}
	a.core.HandleKey(textKey("s"))
	data, _ := os.ReadFile(file)
	if !strings.Contains(string(data), "linei\nfixed\nlinel\n") {
		t.Errorf("file = %q", data)
	}
	if a.core.Review.Card != nil {
		t.Error("card still open")
	}
	// the file now differs from the pull request: no more suggestions
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BasePR, a.core.Gd.Pr).(core.ChangesLoadedMsg))
	prCard2 := core.PrCard{
		Thread:    th,
		Path:      "a.txt",
		ByPointer: false,
		At:        nil,
	}
	a.core.Review.Card = &prCard2
	a.core.HandleKey(textKey("s"))
	if !a.core.Status.Err {
		t.Error("suggestion applied to a stale file")
	}
}

func TestMarkerClickOpensCard(t *testing.T) {
	a, _ := prApp(t)
	thread := core.PrThread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    core.PrLineRange(core.PrHead, 0, 10),
		Comments: []core.PrComment{{Author: "r", Body: "x", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	a.core.Review.Threads = []*core.PrThread{th}
	a.render()
	l := a.layout()
	g := a.dvGeom(l)
	tb := a.core.CurText()
	dv := a.core.DiffFor(tb)
	y := g.Top + dv.NewIdx[9] - dv.Start(tb.Buf.ScrollRow)
	a.HandleMouse(a.locate(g.RightX, y, mouse.Event{
		Button: mouse.Left,
		Action: mouse.Press,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Review.Card == nil || a.core.Review.Card.Thread != th {
		t.Fatal("click on the marker did not open the card")
	}
	a.HandleMouse(a.locate(g.RightX+30, g.Top, mouse.Event{
		Button: mouse.Left,
		Action: mouse.Press,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Review.Card != nil {
		t.Error("click elsewhere did not close the card")
	}
}

func TestSwitchToPR(t *testing.T) {
	a, _ := gitDiffApp(t) // a.txt is modified and not committed
	info := core.PrInfo{
		Number:      9,
		HeadRefName: "other",
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	if cmd := a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     9,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	}); cmd != nil || a.core.Confirm == nil {
		t.Fatal("no question about stashing")
	}
	if !strings.Contains(ansi.Strip(a.renderStatus()), "未コミットの変更を stash して切り替えますか？ (y/n)") {
		t.Error("question not shown")
	}
	press(a, "q") // other keys leave the question open
	if a.core.Confirm == nil {
		t.Fatal("question closed by another key")
	}
	press(a, "n")
	if a.core.Confirm != nil || a.core.Gd.Base == core.BasePR {
		t.Fatal("n did not cancel")
	}
	a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     9,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	})
	if cmd := a.core.HandleKey(textKey("y")); cmd == nil || a.core.Confirm != nil {
		t.Fatal("y did not start the checkout")
	}
	// unsaved buffers stop the switch before anything runs
	a.core.CurText().Buf.Insert("x")
	if cmd := a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     9,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	}); cmd != nil || a.core.Confirm != nil || !a.core.Status.Err {
		t.Error("switched with unsaved buffers")
	}
}

func TestSyncWith(t *testing.T) {
	a, _ := prApp(t)
	head := gitOut(t, a.core.Root, "rev-parse", "HEAD")
	base := gitOut(t, a.core.Root, "rev-parse", "main")
	if s := coretest.SyncWith(a.core.Root, head); !s.Known || s.Ahead != 0 || s.Behind != 0 {
		t.Errorf("same: %+v", s)
	}
	if s := coretest.SyncWith(a.core.Root, base); s.Ahead != 1 || s.Behind != 0 {
		t.Errorf("local ahead: %+v", s)
	}
	a.core.Review.Sync = coretest.SyncWith(a.core.Root, base)
	if !strings.Contains(ansi.Strip(a.renderStatus()), "push していないコミットが 1 個あります") {
		t.Error("status lacks the note")
	}
	// r with only the pull request ahead pulls; otherwise it reloads
	a.core.Review.Sync = core.PrSync{
		Known:      true,
		Behind:     1,
		Ahead:      0,
		NotFetched: false,
	}
	a.core.ReloadPR()
	if !strings.Contains(tr(a.core.Status.Msg), "git pull") {
		t.Errorf("r: %q", a.core.Status.Msg)
	}
	a.core.Review.Sync = core.PrSync{
		Known:      true,
		Ahead:      1,
		Behind:     1,
		NotFetched: false,
	}
	a.core.ReloadPR()
	if strings.Contains(tr(a.core.Status.Msg), "git pull") {
		t.Error("r pulled a diverged branch")
	}
}

func TestComposerNewlineAndPreview(t *testing.T) {
	a, _ := prApp(t)
	a.core.Review.Compose(core.MsgS("t"), "", nil, nil)
	a.core.Review.Composer.Ta.InsertString("# 見出し")
	a.core.HandleComposerKey(core.Key{
		Code:        KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.core.Review.Composer.Ta.InsertString("本文")
	a.core.HandleComposerKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModShift,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if v := a.core.Review.Composer.Ta.Value(); v != "# 見出し\n本文\n" {
		t.Errorf("value %q", v)
	}
	if a.core.Review.Composer == nil {
		t.Fatal("Enter sent the comment")
	}
	view := ansi.Strip(a.render())
	if !strings.Contains(view, "Preview") || !strings.Contains(view, "本文") {
		t.Error("preview not drawn")
	}
	if _, _, ok := a.caretPos(a.layout()); !ok {
		t.Error("no caret for the IME")
	}
}

func TestResizeDragWithoutButton(t *testing.T) {
	a := resizeApp(t)
	l := a.layout()
	a.HandleMouse(a.locate(l.sideW, 5, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(40, 5, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(40, 5, mouse.Event{
		Action: mouse.Release,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.layout().sideW != 40 || a.areas.resizing != core.ResizeNone {
		t.Fatalf("side drag: %d", a.layout().sideW)
	}
}

func TestResizeDragInDiffMode(t *testing.T) {
	a, _ := prApp(t)
	l := a.layout()
	a.HandleMouse(a.locate(l.sideW, 5, mouse.Event{
		Action: mouse.Press,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(40, 5, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(40, 5, mouse.Event{
		Action: mouse.Release,
		Button: mouse.Left,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.layout().sideW != 40 {
		t.Fatalf("side drag in diff mode: %d", a.layout().sideW)
	}
}

// markerCell returns the screen cell of the marker of buffer line row.
func markerCell(a *App, row int) (x, y int) {
	a.render()
	g := a.dvGeom(a.layout())
	tb := a.core.CurText()
	dv := a.core.DiffFor(tb)
	return g.RightX, g.Top + dv.NewIdx[row] - dv.Start(tb.Buf.ScrollRow)
}

func TestPointerCardTakesNoKeys(t *testing.T) {
	a, _ := prApp(t)
	a.core.Cfg.Editor.MouseHover = true
	thread := core.PrThread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    core.PrLineRange(core.PrHead, 0, 10),
		Comments: []core.PrComment{{Author: "r", Body: "x", Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	th := &thread
	a.core.Review.Threads = []*core.PrThread{th}
	x, y := markerCell(a, 9)
	a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Review.Card == nil || !a.core.Review.Card.ByPointer {
		t.Fatal("resting on the marker did not show the card")
	}
	// a key closes it and goes to the editor: x selects the line, nothing is sent
	cmd := a.core.HandleKey(textKey("x"))
	if a.core.Review.Card != nil || cmd != nil {
		t.Errorf("x went to the card: card=%v cmd=%v", a.core.Review.Card != nil, cmd != nil)
	}
	if _, _, ok := a.core.CurText().Buf.Selection(); !ok {
		t.Error("x did not reach the editor")
	}
	// leaving the marker closes it
	a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	a.HandleMouse(a.locate(x+60, y-5, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Review.Card != nil {
		t.Error("card stayed after the pointer left")
	}
	// without mouse hover, resting opens nothing
	a.core.Cfg.Editor.MouseHover = false
	a.HandleMouse(a.locate(x, y, mouse.Event{
		Action: mouse.Motion,
		Button: mouse.None,
		Region: 0,
		Row:    0,
		Col:    0,
		Shift:  false,
		Alt:    false,
		Ctrl:   false,
		Clicks: 0,
	}))
	if a.core.Review.Card != nil {
		t.Error("card opened with mouse hover off")
	}
}

func TestPendingCommentsSurviveHeadBase(t *testing.T) {
	a, _ := prApp(t)
	pr := a.core.Gd.Pr
	a.core.Review.Pending = []*core.PrThread{{
		Path:     "a.txt",
		Lines:    core.PrLineRange(core.PrHead, 0, 10),
		Pending:  true,
		Comments: []core.PrComment{{Body: "x", Author: "", Created: time.Time{}}},
		ID:       "",
		File:     false,
		Resolved: false,
		Outdated: false,
	}}
	a.core.OpenDiff(core.BaseHead)
	a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     7,
		Pr:      pr,
		Refresh: false,
		Right:   "",
	})
	if len(a.core.Review.Pending) != 1 {
		t.Fatal("Space g h then Space g p lost the comment")
	}
	// another pull request asks first
	info := core.PrInfo{
		Number:      8,
		HeadRefName: "feature",
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	other := &info
	a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     8,
		Pr:      other,
		Refresh: false,
		Right:   "",
	})
	if a.core.Confirm == nil || !strings.Contains(tr(a.core.Confirm.Prompt), "PR #7 の未送信コメントが 1 件あります") {
		t.Fatal("no question before dropping comments")
	}
	press(a, "n")
	if len(a.core.Review.Pending) != 1 || a.core.Gd.Pr.Number != 7 {
		t.Error("n dropped the comments")
	}
	a.core.HandlePRFound(core.PrFoundMsg{
		Seq:     a.core.Gd.PrSeq,
		Num:     8,
		Pr:      other,
		Refresh: false,
		Right:   "",
	})
	press(a, "y")
	if len(a.core.Review.Pending) != 0 || a.core.Gd.Pr.Number != 8 {
		t.Errorf("y: pending=%d pr=%d", len(a.core.Review.Pending), a.core.Gd.Pr.Number)
	}
}

func TestCommentOnNewFileInOnePane(t *testing.T) {
	a, _ := prApp(t)
	b := filepath.Join(a.core.GitTopDir(), "b.txt")
	if !a.core.OpenFile(b) {
		t.Fatal("b.txt not opened")
	}
	tb := a.core.CurText()
	dv := a.core.DiffFor(tb)
	if dv == nil || !dv.Single {
		t.Fatalf("new file against a PR is not one pane: %+v", dv)
	}
	if in := func(row int) bool { return dv.InHunk(core.PrLineRange(core.PrHead, 0, row+1)) }; !in(0) || !in(1) || in(len(dv.NewIdx)) {
		t.Error("inHunk of a one-pane file")
	}
	tb.Buf.Anchor, tb.Buf.Cur = nil, core.Pos{Row: 1, Col: 0}
	a.core.ReviewKey("c")
	if a.core.Review.Composer == nil {
		t.Fatalf("no editor: %s", a.core.Status.Msg)
	}
	a.core.Review.Composer.Ta.SetValue("新規ファイルへ")
	a.core.HandleComposerKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if len(a.core.Review.Pending) != 1 {
		t.Fatal("comment not added")
	}
	if th := a.core.Review.Pending[0]; th.Path != "b.txt" || th.Lines != core.PrLineRange(core.PrHead, 0, 2) {
		t.Errorf("thread = %+v", th)
	}
	if got := a.core.Review.MarkedAt("b.txt", core.PrLineRange(core.PrHead, 0, 2)); len(got) != 1 {
		t.Errorf("thread not found on line 2: %v", got)
	}
}

func TestComposerOverlay(t *testing.T) {
	a, _ := prApp(t)
	a.core.Review.Compose(core.MsgS("title"), "", []string{"x"}, nil)
	a.core.Review.Composer.Ta.SetValue("# 見出し\n本文")
	ov := a.core.ComposerOverlay(30, 5)
	if ov.Kind != core.OverlayReviewCard || tr(ov.Title) != "title" || ov.Compose.Text != "# 見出し\n本文" {
		t.Fatalf("overlay = %+v", ov)
	}
	if ov.Compose.Cursor != (core.Pos{Row: 1, Col: 2}) || ov.Compose.PreviewLabel.IsZero() || len(ov.Lines) == 0 || len(ov.Lines) > 4 {
		t.Errorf("compose = %+v, %d preview rows", ov.Compose, len(ov.Lines))
	}
	if tr(ov.Hint) != i18n.T("rv.hint.inputsugg") {
		t.Errorf("hint = %q", ov.Hint)
	}
	if ov = a.core.ComposerOverlay(30, 0); !ov.Compose.PreviewLabel.IsZero() || len(ov.Lines) != 0 {
		t.Errorf("no room for a preview: %+v", ov)
	}
}

func TestCheckoutPRStashes(t *testing.T) {
	a, _ := gitDiffApp(t)
	info := core.PrInfo{
		Number:      9,
		HeadRefName: "other",
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	msg := cmdOf(a, a.core.CheckoutPR(pr, true, core.RightWork))().(core.PrCheckedOutMsg)
	if msg.Err == nil {
		t.Skip("gh pr checkout worked here; nothing to check")
	}
	// the checkout failed on the same branch: the stash is popped again
	if got := gitOut(t, a.core.Root, "stash", "list"); got != "" {
		t.Errorf("stash list = %q", got)
	}
	if got := gitOut(t, a.core.Root, "status", "--porcelain"); !strings.Contains(got, "a.txt") || !strings.Contains(got, "new.txt") {
		t.Errorf("changes not restored: %q", got)
	}
	a.core.HandlePRCheckedOut(msg)
	if !a.core.Status.Err || a.core.Gd.Base == core.BasePR {
		t.Error("failed checkout opened the pull request")
	}
}

func TestReviewPRURLCommands(t *testing.T) {
	a, _ := prApp(t)
	a.core.Gd.Pr.URL = "https://github.com/o/r/pull/7"
	oldOpen, oldSSH := openExternal, isRemoteSession
	defer func() { openExternal, isRemoteSession = oldOpen, oldSSH }()
	var opened string
	var openErr error
	openExternal = func(u string) error { opened = u; return openErr }
	remote := false
	isRemoteSession = func() bool { return remote }
	reset := func() {
		opened, a.core.Helix.Register, a.core.Status.Msg, a.core.Status.Err = "", "", core.Msg{Key: "", Args: nil}, false
	}
	const url = "https://github.com/o/r/pull/7"

	reset()
	runCmd(a, cmdOf(a, a.core.ReviewKey("y")))
	if a.core.Helix.Register != url || a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), url) {
		t.Fatalf("copy: clip %q msg %q", a.core.Helix.Register, a.core.Status.Msg)
	}
	reset()
	runCmd(a, cmdOf(a, a.core.ReviewKey("o")))
	if opened != url || a.core.Helix.Register != "" || a.core.Status.Err {
		t.Fatalf("open: opened %q clip %q msg %q", opened, a.core.Helix.Register, a.core.Status.Msg)
	}
	reset()
	remote = true
	runCmd(a, cmdOf(a, a.core.ReviewKey("o")))
	if opened != "" || a.core.Helix.Register != url || a.core.Status.Err || !strings.Contains(tr(a.core.Status.Msg), "SSH") {
		t.Fatalf("ssh: opened %q clip %q msg %q", opened, a.core.Helix.Register, a.core.Status.Msg)
	}
	remote = false
	reset()
	openErr = fmt.Errorf("boom")
	runCmd(a, cmdOf(a, a.core.ReviewKey("o")))
	if a.core.Helix.Register != url || a.core.Status.Err || strings.Contains(tr(a.core.Status.Msg), "boom") {
		t.Fatalf("fallback: clip %q msg %q err %v", a.core.Helix.Register, a.core.Status.Msg, a.core.Status.Err)
	}
	// Not comparing with a PR base: palette commands only say so.
	reset()
	a.core.Gd.Base = core.BaseHead
	runCmd(a, cmdOf(a, a.core.ReviewCommand("y")))
	runCmd(a, cmdOf(a, a.core.ReviewCommand("o")))
	if opened != "" || a.core.Helix.Register != "" || tr(a.core.Status.Msg) != i18n.T("rv.needpr") {
		t.Fatalf("needpr: opened %q clip %q msg %q", opened, a.core.Helix.Register, a.core.Status.Msg)
	}
}

func TestComposerDrawsCaret(t *testing.T) {
	a, _ := prApp(t)
	a.core.Review.Compose(core.MsgS("t"), "", nil, nil)
	a.core.Review.Composer.Ta.SetWidth(20)
	st := draw.InputStyleOn(theme.CPaletteBg)
	caret := func(s string) string { return st.Cursor.Inline(true).Render(s) }
	// empty: on the placeholder's first character
	if rows := draw.ComposerRows(a.core.Review.Composer.Ta); !strings.Contains(rows[0], caret(string([]rune(i18n.T("rv.markdownok"))[0]))) {
		t.Errorf("no caret on the placeholder: %q", rows[0])
	}
	a.core.Review.Composer.Ta.InsertString("日本語")
	if rows := draw.ComposerRows(a.core.Review.Composer.Ta); !strings.Contains(rows[0], caret(" ")) || ansi.Strip(rows[0]) != "日本語 " {
		t.Errorf("no caret after the text: %q", rows[0])
	}
	a.core.HandleComposerKey(core.Key{
		Code:        KeyLeft,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if rows := draw.ComposerRows(a.core.Review.Composer.Ta); !strings.Contains(rows[0], caret("語")) {
		t.Errorf("no caret on 語: %q", rows[0])
	}
}
