package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

func TestRenderDiffTextShowsWholeFile(t *testing.T) {
	a, _ := gitDiffApp(t)
	for _, split := range []bool{true, false} {
		*coretest.DiffParts(inside(a).Desk.Diff()).Split = split
		view := ansi.Strip(a.render())
		for _, s := range []string{"a.txt", "比較 HEAD ← 作業ツリー", "DIFF", "CHANGES", "new.txt"} {
			if !strings.Contains(view, s) {
				t.Errorf("split=%v: view lacks %q", split, s)
			}
		}
		// the removed line appears (on the base side) and so does the added one
		if !strings.Contains(view, "b") || !strings.Contains(view, "x") {
			t.Errorf("split=%v: missing removed/added line", split)
		}
	}
}

func TestSidebarSplit7to3(t *testing.T) {
	a, _ := gitDiffApp(t)
	if got, want := a.core.Facts().ExplorerH, (a.h-3)*7/10; got != want {
		t.Errorf("explorerH = %d, want %d", got, want)
	}
	inside(a).Desk.Diff().Close()
	if got := a.core.Facts().ExplorerH; got != a.h-1 {
		t.Errorf("explorerH off = %d", got)
	}
}

func TestOpenNewFileAgainstHeadIsOnePane(t *testing.T) {
	a, _ := gitDiffApp(t)
	dv := openNewFile(t, a)
	for i := range dv.Changed() {
		if dv.Changed()[i] {
			t.Errorf("line %d of the new file is marked", i)
		}
	}
	if g := a.dvGeom(a.layout()); g.LeftW != 0 || g.RightX != a.layout().rightX {
		t.Errorf("new file is split: %+v", g)
	}
	for _, k := range core.BarKinds(len(dv.Rows()), len(dv.Rows()), dv.Hunks()) {
		if k != core.MarkAdded {
			t.Errorf("bar cell %v, want added", k)
		}
	}
}

func TestOnePaneHidesSplitHintAndIgnoresHeaderClick(t *testing.T) {
	a, _ := gitDiffApp(t)
	dv := openNewFile(t, a)
	head := func() string {
		return ansi.Strip(diffHeader(a, a.layout()))
	}
	if strings.Contains(head(), "分割 ⇄ 統合") {
		t.Errorf("one pane shows the split hint: %q", head())
	}
	split := inside(a).Desk.Diff().Split()
	l := a.layout()
	a.HandleMouse(a.locate(l.rightX+2, l.top, mouse.Event{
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
	if inside(a).Desk.Diff().Split() != split || !dv.Single() {
		t.Error("clicking the header of a one-pane file switched split")
	}
	*coretest.DiffParts(inside(a).Desk.Diff()).Base = core.BasePR
	if strings.Contains(head(), "分割 ⇄ 統合") {
		t.Errorf("one pane against a PR shows the split hint: %q", head())
	}
}

func TestOpenNewFileAgainstPRIsOnePane(t *testing.T) {
	a, _ := gitDiffApp(t)
	*coretest.DiffParts(inside(a).Desk.Diff()).Base = core.BasePR
	dv := openNewFile(t, a)
	if !dv.Single() {
		t.Error("new file against a PR is not one pane")
	}
	if g := a.dvGeom(a.layout()); g.LeftW != 0 {
		t.Errorf("new file against a PR is split: %+v", g)
	}
}

func TestChangesListClickAndTab(t *testing.T) {
	a, _ := gitDiffApp(t)
	click := func(y int) {
		a.HandleMouse(a.locate(2, y, mouse.Event{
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
	}
	h := 1 + a.core.Facts().ExplorerH // below the header and the file tree
	click(h + 2)                      // second file
	if a.core.Facts().Cur.Text() == nil || filepath.Base(a.core.Facts().Cur.Text().Buf.Path) != "new.txt" {
		t.Errorf("second row opened %v", a.core.Facts().Cur.Text().Buf.Path)
	}
	click(h + 1) // first file
	if filepath.Base(a.core.Facts().Cur.Text().Buf.Path) != "a.txt" {
		t.Errorf("first row opened %v", a.core.Facts().Cur.Text().Buf.Path)
	}
	a.core.SetFocus(core.FocusExplorer)
	a.core.HandleExplorerKey(core.Key{
		Code:        KeyTab,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Regions.Focus() != core.FocusChanges {
		t.Errorf("Tab from the tree: focus=%v", inside(a).Regions.Focus())
	}
	inside(a).Stage.ToggleSide()
	if inside(a).Regions.Focus() == core.FocusChanges {
		t.Errorf("focus stays on the hidden list")
	}
}

func TestSpaceGCFocusesChanges(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.core.SetFocus(core.FocusEditor)
	a.areas.showSide = false
	coretest.SpaceMode(a.core, "g", "c")
	if inside(a).Regions.Focus() != core.FocusChanges || !a.areas.showSide {
		t.Errorf("Space g c in diff mode: focus=%v showSide=%v", inside(a).Regions.Focus(), a.areas.showSide)
	}
	coretest.SpaceMode(a.core, "e")
	if inside(a).Regions.Focus() != core.FocusExplorer {
		t.Errorf("Space e in diff mode: focus=%v", inside(a).Regions.Focus())
	}
	a.core.Diffs().Toggle()
	coretest.SpaceMode(a.core, "g", "c")
	if inside(a).Regions.Focus() != core.FocusExplorer {
		t.Errorf("Space g c outside diff mode: focus=%v", inside(a).Regions.Focus())
	}
}

func TestOpenDiffSwitchesAndCloses(t *testing.T) {
	a, _ := gitDiffApp(t)
	// Space g h with HEAD shown reloads it; Space g q closes the mode
	a.core.Diffs().Open(core.BaseHead)
	if !inside(a).Desk.Diff().On() || inside(a).Desk.Diff().Base() != core.BaseHead {
		t.Fatal("Space g h with HEAD shown did not keep it")
	}
	coretest.SpaceMode(a.core, "g", "q")
	if inside(a).Desk.Diff().On() {
		t.Fatal("Space g q did not close")
	}
	a.core.Diffs().Open(core.BaseHead)
	if !inside(a).Desk.Diff().On() || inside(a).Desk.Diff().Base() != core.BaseHead {
		t.Fatal("Space g h did not open")
	}
	// Space g looks up the pull request first; the mode is unchanged until then
	if cmd := a.core.Diffs().Open(core.BasePR); cmd == nil || inside(a).Desk.Diff().Base() != core.BaseHead {
		t.Fatalf("Space g p: cmd=%v base=%s", cmd, inside(a).Desk.Diff().Base())
	}
	info := core.PrInfo{
		Number:      12,
		Title:       "差分モードを 1 つにする",
		State:       "OPEN",
		BaseRefName: "main",
		HeadRefName: inside(a).Pulls.Branch(),
		ID:          "",
		URL:         "",
		HeadRefOid:  "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	pr.Author.Login = "someone"
	a.core.HandleEvent(coretest.PullReplied(coretest.PRFound{
		Seq:     inside(a).Desk.Diff().PrSeq(),
		Pr:      pr,
		Num:     0,
		Refresh: false,
		Right:   "",
	}))
	if inside(a).Desk.Diff().Base() != core.BasePR || inside(a).Desk.Diff().Pr() != pr {
		t.Fatalf("base=%s pr=%v", inside(a).Desk.Diff().Base(), inside(a).Desk.Diff().Pr())
	}
	view := ansi.Strip(a.render())
	for _, s := range []string{"PR #12", "差分モードを 1 つにする", "OPEN", "@someone", "比較 main（PR の base）← 作業ツリー", "Space g q:close  Space g h:compare with HEAD", "Space g q:close "} {
		if !strings.Contains(view, s) {
			t.Errorf("view lacks %q", s)
		}
	}
	// Space g h switches back to HEAD; Space g p with the PR shown keeps it,
	// and Space g q closes
	a.core.Diffs().Open(core.BaseHead)
	if !inside(a).Desk.Diff().On() || inside(a).Desk.Diff().Base() != core.BaseHead || inside(a).Desk.Diff().Pr() != nil {
		t.Errorf("Space g h did not switch to HEAD: on=%v base=%s", inside(a).Desk.Diff().On(), inside(a).Desk.Diff().Base())
	}
	a.core.HandleEvent(coretest.PullReplied(coretest.PRFound{
		Seq:     inside(a).Desk.Diff().PrSeq(),
		Pr:      pr,
		Num:     0,
		Refresh: false,
		Right:   "",
	}))
	a.core.Diffs().Open(core.BasePR)
	if !inside(a).Desk.Diff().On() || inside(a).Desk.Diff().Base() != core.BasePR {
		t.Errorf("Space g p with the PR shown: on=%v base=%s", inside(a).Desk.Diff().On(), inside(a).Desk.Diff().Base())
	}
	coretest.SpaceMode(a.core, "g", "q")
	if inside(a).Desk.Diff().On() {
		t.Error("Space g q with the PR shown did not close")
	}
}

func TestDiffModeLayout(t *testing.T) {
	a, _ := gitDiffApp(t)
	rows := strings.Split(ansi.Strip(a.render()), "\n")
	if len(rows) != a.h {
		t.Fatalf("%d rows for height %d", len(rows), a.h)
	}
	if !strings.Contains(rows[0], "DIFF") || !strings.Contains(rows[a.h-2], "Space g q:close") || !strings.HasSuffix(rows[0], "Space g q:close ") {
		t.Errorf("header %q / help %q", rows[0], rows[a.h-2])
	}
	l := a.layout()
	if l.top != 1 || l.bodyH != a.h-3 || l.editY != 2 {
		t.Errorf("layout %+v", l)
	}
	inside(a).Desk.Diff().Close()
	if l := a.layout(); l.top != 0 || l.editY != 1 || l.bodyH != a.h-1 {
		t.Errorf("layout off %+v", l)
	}
}

func TestChangeBarClickScrolls(t *testing.T) {
	a, file := gitDiffApp(t)
	var sb strings.Builder
	for i := range 200 {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	os.WriteFile(file, []byte(sb.String()), 0o644)
	gitIn(t, *inside(a).Root, "commit", "-qam", "long")
	tb := a.core.Facts().Cur.Text()
	tb.Buf.Lines = nil
	for i := range 200 {
		tb.Buf.Lines = append(tb.Buf.Lines, []rune(fmt.Sprintf("line %d", i)))
	}
	tb.Buf.Lines[150] = []rune("changed")
	tb.Buf.Version++
	coretest.ReadChanges(a.core, core.BaseHead, core.RightWork, nil)
	file2 := core.DiffFile{
		NewPath: "a.txt",
		Status:  "modified",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}
	inside(a).Desk.Diff().ByAbs()[file] = &file2
	coretest.ForgetDiff(tb)
	l := a.layout()
	g := a.dvGeom(l)
	dv := a.core.DiffSides().DiffFor(tb)
	view := ansi.Strip(a.render())
	if !strings.Contains(view, "▐") {
		t.Errorf("no mark on the bar")
	}
	a.HandleMouse(a.locate(g.BarX, g.Top+g.H-1, mouse.Event{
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
	if s := dv.Start(tb.Buf.ScrollRow); s < len(dv.Rows())-g.H-1 {
		t.Errorf("click at the bottom of the bar scrolled to row %d of %d", s, len(dv.Rows()))
	}
	if tb.Buf.Cur.Row != 0 {
		t.Errorf("the bar moved the cursor to %d", tb.Buf.Cur.Row)
	}
}

func TestInlineMarksAreDrawn(t *testing.T) {
	text := draw.HighlightText("abcdef", nil, theme.CDelBg, []core.DiffSpan{{Start: 2, End: 4}}, theme.CDelWordBg, 10, 0)
	if ansi.Strip(text) != "abcdef    " {
		t.Errorf("text = %q", ansi.Strip(text))
	}
	if strings.Count(text, "\x1b[") < 3 {
		t.Errorf("marked part is not styled apart: %q", text)
	}
	plain := draw.HighlightText("abcdef", nil, theme.CDelBg, nil, theme.CDelWordBg, 10, 0)
	if plain == text {
		t.Errorf("marks did not change the output")
	}
	if got := ansi.Strip(draw.HighlightText("\tx", nil, theme.CDelBg, nil, "", 6, 0)); got != "    x " {
		t.Errorf("tab = %q", got)
	}
}

func TestBarClickOutsideTheBarRows(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.core.Facts().Cur.Text()
	dv := a.core.DiffSides().DiffFor(tb)
	g := a.dvGeom(a.layout())
	tb.Buf.ScrollRow = 2
	dv.BarClick(tb.Buf, g, g.Top-1)
	dv.BarClick(tb.Buf, g, g.Top+g.H)
	if tb.Buf.ScrollRow != 2 {
		t.Errorf("a click outside the bar scrolled to %d", tb.Buf.ScrollRow)
	}
}

func TestSidebarSplitDrag(t *testing.T) {
	a, _ := gitDiffApp(t)
	l := a.layout()
	body := a.core.Facts().BodyH

	if got := a.resizeHit(l, 1, l.top+a.core.Facts().ExplorerH); got != core.ResizeExplorer {
		t.Fatalf("hit = %v", got)
	}
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.HandleMouse(a.locate(1, l.top+a.core.Facts().ExplorerH, mouse.Event{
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
	if inside(a).Regions.Focus() != core.FocusChanges || a.areas.resizing != core.ResizeExplorer {
		t.Fatalf("press: focus %v resizing %v", inside(a).Regions.Focus(), a.areas.resizing)
	}
	a.dragResize(l, 1, l.top+body/2)
	if got := a.core.Facts().ExplorerH; got != body/2 {
		t.Fatalf("drag to half: %d of %d", got, body)
	}

	a.dragResize(l, 1, l.top)
	if got := a.core.Facts().ExplorerH; got != core.MinSideSectionH {
		t.Fatalf("tree min: %d", got)
	}
	a.dragResize(l, 1, l.top+body)
	if got := body - a.core.Facts().ExplorerH; got != core.MinSideSectionH {
		t.Fatalf("changes min: %d", got)
	}

	a.dragResize(l, 1, l.top+body/2)
	before := float64(a.core.Facts().ExplorerH) / float64(body)
	a.h += 20
	if got := float64(a.core.Facts().ExplorerH) / float64(a.core.Facts().BodyH); got < before-0.05 || got > before+0.05 {
		t.Fatalf("ratio %v -> %v", before, got)
	}

	a.areas.resizing = core.ResizeNone
	a.StartResize()
	press(a, "=")
	if got, want := a.core.Facts().ExplorerH, a.core.Facts().BodyH*7/10; got != want {
		t.Fatalf("reset %d, want %d", got, want)
	}
}

func TestOpenChangePutsCursorOnFirstChange(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	var lines []string
	for i := range 80 {
		lines = append(lines, fmt.Sprint(i))
	}
	write := func(name string, ls []string) {
		os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(ls, "\n")+"\n"), 0o644)
	}
	write("mod.txt", lines)
	write("del.txt", lines)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	mod := slices.Clone(lines)
	mod[30], mod[35] = "x", "y"
	write("mod.txt", mod)
	write("del.txt", slices.Delete(slices.Clone(lines), 20, 22))
	a := mustNew(dir, "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	inside(a).Desk.Diff().Show(core.BaseHead, core.RightWork, nil)
	coretest.ReadChanges(a.core, core.BaseHead, core.RightWork, nil)
	open := func(name string) *core.Tab {
		t.Helper()
		f := inside(a).Desk.Diff().ByAbs()[filepath.Join(dir, name)]
		if f == nil {
			t.Fatalf("%s is not in the changes", name)
		}
		a.core.Diffs().OpenChange(f)
		return a.core.Facts().Cur.Text()
	}

	// the cursor is on the first changed line, a few rows below the top
	tb := open("mod.txt")
	a.render() // the scroll stays where it was put
	if tb.Buf.Cur.Row != 30 || tb.Buf.ScrollRow != 27 {
		t.Errorf("mod.txt: cur=%d scroll=%d", tb.Buf.Cur.Row, tb.Buf.ScrollRow)
	}
	// a change that only deletes puts the cursor on the line after it
	if tb := open("del.txt"); tb.Buf.Cur.Row != 20 {
		t.Errorf("del.txt: cur=%d", tb.Buf.Cur.Row)
	}
	// so does a file already open, and what is typed in it stays
	tb.Buf.GotoLine(6)
	tb.Buf.ScrollRow = 0
	tb.Buf.Insert("typed ")
	if open("mod.txt") != tb {
		t.Error("mod.txt opened again")
	}
	a.render()
	if tb.Buf.Cur.Row != 5 || !tb.Buf.Dirty || !strings.HasPrefix(string(tb.Buf.Lines[5]), "typed ") {
		t.Errorf("edited mod.txt: cur=%d dirty=%v", tb.Buf.Cur.Row, tb.Buf.Dirty)
	}
	tb.Buf.Undo()
	tb.Buf.GotoLine(80)
	open("del.txt")
	open("mod.txt")
	a.render()
	if tb.Buf.Cur.Row != 30 || tb.Buf.ScrollRow != 27 {
		t.Errorf("reopened mod.txt: cur=%d scroll=%d", tb.Buf.Cur.Row, tb.Buf.ScrollRow)
	}
}

func TestAddedLineKeepsGreenUnderCursor(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.core.Facts().Cur.Text()
	dv := a.core.DiffSides().DiffFor(tb)
	if dv == nil {
		t.Fatal("no diff view")
	}
	// row 3 of the new file is the added line "x"
	tb.Buf.SetCursor(3, 0, false)
	lines := a.renderText(tb, a.layout())
	rgb := theme.HexRGB(theme.CAddBg)
	want := fmt.Sprintf("48;2;%d;%d;%d", rgb[0], rgb[1], rgb[2])
	var line string
	for _, l := range lines {
		if strings.Contains(ansi.Strip(l), "x") {
			line = l
		}
	}
	if line == "" {
		t.Fatal("added line not rendered")
	}
	if !strings.Contains(line, want) {
		t.Errorf("added line under the cursor lost its background: %q", line)
	}
}

func TestDiffPanes(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.core.Facts().Cur.Text()
	inside(a).Desk.Diff().Command("split")
	dv := a.core.DiffSides().DiffFor(tb)
	g := a.dvGeom(a.layout())
	panes := diffPanes(a.core, tb, dv, g)
	if len(panes) != 2 {
		t.Fatalf("split diff has %d panes", len(panes))
	}
	left, right := panes[0], panes[1]
	if left.Kind != core.KindDiff || right.Kind != core.KindDiff ||
		left.Diff.Side != core.SideOld || right.Diff.Side != core.SideNew {
		t.Errorf("kinds/sides: %+v %+v", left.Diff, right.Diff)
	}
	if len(left.Lines) != len(dv.Rows()) || len(right.Lines) != len(dv.Rows()) {
		t.Fatalf("rows: %d %d, want %d", len(left.Lines), len(right.Lines), len(dv.Rows()))
	}
	// row 1: b is deleted (nothing on the right); row 4: x is added (nothing on the left)
	if l := left.Lines[1]; l.Blank || l.No != 1 || !draw.IsDeletedLine(l) || !right.Lines[1].Blank {
		t.Errorf("deleted row: left %+v right %+v", l, right.Lines[1])
	}
	if r := right.Lines[4]; r.Blank || r.No != 3 || !draw.ChangedLine(r) || !left.Lines[4].Blank {
		t.Errorf("added row: left %+v right %+v", left.Lines[4], r)
	}
	if l := left.Lines[0]; draw.IsDeletedLine(l) || draw.ChangedLine(right.Lines[0]) {
		t.Errorf("context row is marked: %+v %+v", l, right.Lines[0])
	}
	if want := []core.Hunk{{Start: 1, End: 2, Kind: core.MarkDeleted}, {Start: 4, End: 5, Kind: core.MarkAdded}}; !reflect.DeepEqual(right.Diff.Hunks, want) {
		t.Errorf("hunks = %v", right.Diff.Hunks)
	}
	if right.Title.Text != "a.txt" || right.Title.Added != 1 || right.Title.Deleted != 1 {
		t.Errorf("title = %+v", right.Title)
	}

	inside(a).Desk.Diff().Command("unified")
	dv = a.core.DiffSides().DiffFor(tb)
	panes = diffPanes(a.core, tb, dv, a.dvGeom(a.layout()))
	if len(panes) != 1 || panes[0].Diff.Side != core.SideUnified {
		t.Fatalf("unified diff: %+v", panes)
	}
	if l := panes[0].Lines[1]; !draw.IsDeletedLine(l) || l.No != 1 || l.Spans[0].Text != "b" {
		t.Errorf("deleted line = %+v", l)
	}
}

// renderChanges fits the list to h rows and draws it, the way View does.
func (a *App) renderChanges(w, h int, focused bool) []string {
	inside(a).Desk.Diff().Fit(h - 1)
	if focused {
		inside(a).Regions.SetFocus(core.FocusChanges)
	}
	r := a.room(a.layout())
	r.SideRows = a.core.Facts().ExplorerH + h
	switch v := a.core.Screen(r).Side.(type) {
	case core.Tree:
		return draw.Tree(v, w, h, false)
	case core.Split:
		return draw.Tree(v.Second.(core.Tree), w, h, false)
	case core.Text:
		// the side bar has trees only
	}
	return nil
}

func TestChangesTitleShowsBase(t *testing.T) {
	a, _ := gitDiffApp(t)
	a.core.SetFocus(core.FocusChanges)
	if got := ansi.Strip(strings.Join(a.renderChanges(30, 5, true), "\n")); !strings.Contains(got, "CHANGES (2)") || !strings.Contains(got, "DIFF") {
		t.Errorf("HEAD title: %q", got)
	}
	*coretest.DiffParts(inside(a).Desk.Diff()).Base = core.BasePR
	if got := ansi.Strip(a.renderChanges(30, 5, true)[0]); !strings.HasSuffix(strings.TrimSpace(got), "PR") {
		t.Errorf("PR title: %q", got)
	}
}

func TestReloadChangesKeepsEmptyListFromFlickering(t *testing.T) {
	a, _ := gitDiffApp(t)
	*coretest.DiffParts(inside(a).Desk.Diff()).Files, *coretest.DiffParts(inside(a).Desk.Diff()).Rows = nil, nil
	*coretest.DiffParts(inside(a).Desk.Diff()).Loading = false
	view := func() string { return strings.Join(a.renderChanges(40, 6, true), "\n") }
	before := view()
	if !strings.Contains(before, "変更はありません") {
		t.Fatalf("before = %q", before)
	}
	a.core.Diffs().Reload()
	if got := view(); got != before || strings.Contains(got, "読み込み中") {
		t.Errorf("reload changed the view: %q", got)
	}
	a.core.Diffs().Show(core.BaseHead, nil)
	if !strings.Contains(view(), "読み込み中") {
		t.Errorf("showDiff should show loading: %q", view())
	}
}

func TestRefreshPRKeepsEmptyListFromFlickering(t *testing.T) {
	a, _ := gitDiffApp(t)
	info := core.PrInfo{
		Number:      3,
		BaseRefName: "main",
		ID:          "",
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	*coretest.DiffParts(inside(a).Desk.Diff()).Base, *coretest.DiffParts(inside(a).Desk.Diff()).Pr = core.BasePR, pr
	*coretest.DiffParts(inside(a).Desk.Diff()).Files, *coretest.DiffParts(inside(a).Desk.Diff()).Rows = nil, nil
	*coretest.DiffParts(inside(a).Desk.Diff()).Loading = false
	*coretest.DiffParts(inside(a).Desk.Diff()).PrSeq++
	if cmd := a.core.HandleEvent(coretest.PullReplied(coretest.PRFound{
		Seq:     inside(a).Desk.Diff().PrSeq(),
		Num:     3,
		Refresh: true,
		Pr:      pr,
		Right:   "",
	})); cmd == nil {
		t.Fatal("no command")
	}
	got := strings.Join(a.renderChanges(40, 6, true), "\n")
	if strings.Contains(got, "読み込み中") || !strings.Contains(got, "変更はありません") {
		t.Errorf("view = %q", got)
	}
}

// Drawing reads the diff view fit made: it keeps none itself (#284).
func TestDrawingLeavesDiffView(t *testing.T) {
	a, _ := gitDiffApp(t)
	tb := a.core.Facts().Cur.Text()
	coretest.ForgetDiff(tb)
	before := a.renderFrameText()
	if coretest.KeptDiff(tb) != nil {
		t.Fatal("drawing kept a diff view")
	}
	a.fit()
	dv := coretest.KeptDiff(tb)
	if dv == nil {
		t.Fatal("fit made no diff view")
	}
	if after := a.renderFrameText(); after != before {
		t.Errorf("the frame changed with the kept view:\n%s\n---\n%s", before, after)
	}
	if coretest.KeptDiff(tb) != dv {
		t.Error("drawing replaced the diff view")
	}
}

func TestPlainEditorScrollBar(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(file, []byte(strings.Repeat("line\n", 99)), 0o644); err != nil {
		t.Fatal(err)
	}
	a := mustNew(dir, file)
	tb := a.core.Facts().Cur.Text()
	l := layout{
		rightW:  40,
		editH:   10,
		top:     0,
		bodyH:   0,
		sideW:   0,
		rightX:  0,
		fullX:   0,
		fullW:   0,
		split:   false,
		otherX:  0,
		otherW:  0,
		editY:   0,
		panelY:  0,
		panelH:  0,
		statusY: 0,
	}

	if ew := a.editW(tb, l); ew != 39 {
		t.Fatalf("editW = %d, want 39 (the last column is the bar)", ew)
	}
	for _, s := range a.renderText(tb, l) {
		if ansi.StringWidth(s) != l.rightW {
			t.Fatalf("width %d, want %d", ansi.StringWidth(s), l.rightW)
		}
	}

	// the rows on screen are lit, and only those
	tb.Buf.ScrollRow = 50
	bar := scrollBar(len(tb.Buf.Lines), tb.Buf.ScrollRow, l.editH)
	lit := 0
	for i, c := range bar {
		lo, hi := core.BarRange(i, l.editH, len(tb.Buf.Lines))
		want := hi > 50 && lo < 60
		if got := c == theme.BgFg(theme.CEditorFg, theme.CBarView).Reverse(true).Render(" "); got != want {
			t.Errorf("cell %d lit = %v, want %v", i, got, want)
		}
		if want {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("no cell is lit")
	}

	// a click jumps there, and the last cell stops at the end of the file
	a.core.Scroll().PressBar(tb, l.editH, 5)
	if want := core.BarTarget(5, l.editH, len(tb.Buf.Lines)); tb.Buf.ScrollRow != want {
		t.Errorf("click at the middle: ScrollRow = %d, want %d", tb.Buf.ScrollRow, want)
	}
	a.core.Scroll().PressBar(tb, l.editH, l.editH-1)
	if max := core.MaxScrollRow(len(tb.Buf.Lines), l.editH); tb.Buf.ScrollRow > max || tb.Buf.ScrollRow < max-l.editH {
		t.Errorf("click at the end: ScrollRow = %d, want near %d", tb.Buf.ScrollRow, max)
	}
	before := tb.Buf.ScrollRow
	a.core.Scroll().PressBar(tb, l.editH, -1)
	a.core.Scroll().PressBar(tb, l.editH, l.editH)
	if tb.Buf.ScrollRow != before {
		t.Errorf("a click outside the bar scrolled to %d", tb.Buf.ScrollRow)
	}
}

func TestPlainEditorScrollBarClickByMouse(t *testing.T) {
	for _, preview := range []bool{false, true} {
		dir := t.TempDir()
		file := filepath.Join(dir, "x.md")
		if err := os.WriteFile(file, []byte(strings.Repeat("line\n", 99)), 0o644); err != nil {
			t.Fatal(err)
		}
		a := mustNew(dir, file)
		a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		tb := a.core.Facts().Cur.Text()
		if preview {
			tb.Preview().Restore(core.PreviewSplit)
		}
		a.pushSizes()
		l := a.layout()
		barX := l.rightX + a.editW(tb, l)
		y := l.editY + l.editH - 1
		press := func(x int) {
			a.HandleMouse(a.locate(x, y, mouse.Event{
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
			a.HandleMouse(a.locate(x, y, mouse.Event{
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
		}

		tb.Buf.ScrollRow = 0
		press(barX - 1) // the text beside the bar moves the cursor
		if tb.Buf.ScrollRow != 0 || tb.Buf.Cur.Row == 0 {
			t.Errorf("preview %v: a click beside the bar: ScrollRow %d, cursor row %d", preview, tb.Buf.ScrollRow, tb.Buf.Cur.Row)
		}
		tb.Buf.SetCursor(0, 0, false)
		press(barX) // the bar scrolls and leaves the cursor
		if tb.Buf.ScrollRow == 0 || tb.Buf.Cur.Row != 0 {
			t.Errorf("preview %v: a click on the bar: ScrollRow %d, cursor row %d", preview, tb.Buf.ScrollRow, tb.Buf.Cur.Row)
		}
	}
}

// The header names both sides: the pull request's base <- the working tree,
// then <- HEAD (read-only) after Space x, with the help line to match.
func TestCompareBarNamesBothSides(t *testing.T) {
	a, _ := prApp(t)
	view := ansi.Strip(a.render())
	if !strings.Contains(view, "比較 main（PR の base）← 作業ツリー（feature）") {
		t.Errorf("PR <- work: header lacks the sides\n%s", view)
	}
	a.core.Diffs().CycleSides()
	a.core.Apply(func() []core.Effect {
		coretest.ReadChanges(a.core, inside(a).Desk.Diff().Base(), *coretest.DiffParts(inside(a).Desk.Diff()).Right, inside(a).Desk.Diff().Pr())
		return nil
	})
	view = ansi.Strip(a.render())
	for _, s := range []string{"比較 main（PR の base）← HEAD（読み取り専用）", "a.txt  +1 -1  HEAD・読み取り専用", "Space g x:switch what is compared", "CHANGES (2)", "PR←HEAD"} {
		if !strings.Contains(view, s) {
			t.Errorf("PR <- HEAD: view lacks %q\n%s", s, view)
		}
	}
}

// diffHeader is the header of the diff of the current tab, drawn in the place
// of the title row.
func diffHeader(a *App, l layout) string {
	return a.renderPane(a.core.Facts().Cur.Text(), l, true)[0]
}
