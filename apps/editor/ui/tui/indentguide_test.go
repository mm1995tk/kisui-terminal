package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

func guideRows(t *testing.T, src string, on bool) []string {
	b := core.NewBuffer()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	tb := core.NewTab(b)
	a := appWithTabs(t, nil, tb)
	inside(a).Cfg.Editor.IndentGuides = on
	rows := a.drawLines(tb, 40, len(b.Lines))
	gw := core.GutterWidth(b)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = strings.TrimRight(string([]rune(ansi.Strip(r))[gw:]), " ")
	}
	return out
}

func TestIndentGuides(t *testing.T) {
	src := "func x() {\n    if ok {\n\n        f()\n    }\n}"
	got := guideRows(t, src, true)
	want := []string{
		"func x() {",
		"│   if ok {",
		"│   │",
		"│   │   f()",
		"│   }",
		"}",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestIndentGuidesTabsAndOff(t *testing.T) {
	src := "a {\n\tb {\n\t\tc\n\t}\n}"
	got := guideRows(t, src, true)
	if got[2] != "│   │   c" {
		t.Errorf("tab row = %q", got[2])
	}
	if off := guideRows(t, src, false); strings.Contains(strings.Join(off, ""), "│") {
		t.Errorf("guides drawn while disabled: %q", off)
	}
}

// The base side of a diff (the left pane of a split diff, the deleted lines of
// a unified one) gets indent guides as the buffer's side does.
func TestIndentGuidesOnDiffBase(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.go")
	os.WriteFile(file, []byte("func f() {\n    a()\n    b()\n}\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("func f() {\n    a()\n}\n"), 0o644)
	a := mustNew(dir, file)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	inside(a).Desk.Diff().On = true
	inside(a).Desk.Diff().Base = core.BaseHead
	a.core.ApplyChanges(core.LoadChanges(inside(a).Desk.Diff().Gen, *inside(a).Root, core.BaseHead, nil).(core.ChangesLoadedMsg))
	tb := a.core.CurText()
	o := a.core.EditorOpts(tb, true).PaneOpts
	o.IndentGuides = true

	inside(a).Desk.Diff().Split = true
	panes := a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), o)
	if len(panes) != 2 {
		t.Fatalf("split diff has %d panes", len(panes))
	}
	left, right := panes[0], panes[1]
	want := right.Lines[1].Guides // "    a()" on the buffer's side
	if len(want) == 0 {
		t.Fatalf("no guides on the right: %+v", right.Lines[1])
	}
	for _, row := range []int{1, 2} { // "    a()" and the deleted "    b()"
		if got := left.Lines[row].Guides; !slices.Equal(got, want) {
			t.Errorf("left row %d guides = %v, want %v", row, got, want)
		}
	}
	if got := left.Lines[0].Guides; len(got) != 0 {
		t.Errorf("left row 0 guides = %v, want none", got)
	}

	inside(a).Desk.Diff().Split = false
	panes = a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), o)
	if got := panes[0].Lines[2].Guides; !slices.Equal(got, want) { // the deleted "    b()"
		t.Errorf("unified deleted line guides = %v, want %v", got, want)
	}

	o.IndentGuides = false
	inside(a).Desk.Diff().Split = true
	panes = a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), o)
	if got := panes[0].Lines[1].Guides; len(got) != 0 {
		t.Errorf("guides while disabled: %v", got)
	}
}

// A guide on a colored line (an added or a deleted line of a diff) stands out
// from that line about as much as a guide on the editor background does (it
// goes the same part of the way from the background to the text), instead of
// keeping the guide color, which is nearly the green of an added line.
func TestIndentGuideColorOnColoredLines(t *testing.T) {
	dist := func(a, b string) int {
		x, y := theme.HexRGB(a), theme.HexRGB(b)
		d := 0
		for i := range 3 {
			d += max(x[i]-y[i], y[i]-x[i])
		}
		return d
	}
	if got := theme.GuideColor(theme.CEditorBg); got != theme.CIndentGuide {
		t.Errorf("guide on the editor background = %s, want %s", got, theme.CIndentGuide)
	}
	want := dist(theme.CIndentGuide, theme.CEditorBg)
	for _, bg := range []string{theme.CAddBg, theme.CDelBg, theme.CCurLine} {
		if d := dist(theme.GuideColor(bg), bg); d < want*4/5 || d > want*6/5 {
			t.Errorf("guide on %s = %s, %d from it, want about %d", bg, theme.GuideColor(bg), d, want)
		}
	}

	// the added line of a diff draws its guide in that color
	a, _ := gitDiffApp(t)
	tb := a.core.CurText()
	tb.Buf.Lines[3] = []rune("    x") // the added line, indented
	dv := a.core.DiffFor(tb)
	o := a.core.EditorOpts(tb, false)
	o.IndentGuides = true
	panes := a.core.BuildDiffPanes(tb, dv, a.dvGeom(a.layout()), o.PaneOpts)
	p := panes[len(panes)-1]
	var added core.PaneLine
	for _, ln := range p.Lines {
		if ln.No == 3 {
			added = ln
		}
	}
	if len(added.Guides) == 0 {
		t.Fatalf("added line has no guides: %+v", added)
	}
	line := draw.Text(textOf(4, core.SideNew, added), 60, 1, nil)[0]
	rgb := theme.HexRGB(theme.GuideColor(theme.CAddBg))
	if fg := fmt.Sprintf("38;2;%d;%d;%d;", rgb[0], rgb[1], rgb[2]); !strings.Contains(line, fg+"48;2;") || !strings.Contains(ansi.Strip(line), "│") {
		t.Errorf("added line does not draw its guide in %s: %q", theme.GuideColor(theme.CAddBg), line)
	}
}

// The guide of the block of the cursor is drawn in its own, brighter color, and
// only that one.
func TestBlockGuideColor(t *testing.T) {
	b := core.NewBuffer()
	b.Lines = nil
	for l := range strings.SplitSeq("a {\n    b {\n        c\n\n    }\n}", "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	tb := core.NewTab(b)
	b.Cur.Row, b.Cur.Col = 1, 6 // on the inner {
	a := appWithTabs(t, nil, tb)
	inside(a).Cfg.Editor.IndentGuides = true
	rows := a.drawLines(tb, 40, len(b.Lines))
	fg := func(hex string) string {
		c := theme.HexRGB(hex)
		return fmt.Sprintf("38;2;%d;%d;%d;", c[0], c[1], c[2])
	}
	// the line numbers may have the same color, so the │ has to be in it
	drawsGuide := func(row, fg string) bool {
		for cell := range strings.SplitSeq(row, "\x1b[m") {
			if strings.Contains(cell, fg) && strings.Contains(cell, "│") {
				return true
			}
		}
		return false
	}
	bright, plain := fg(theme.CIndentGuideCur), fg(theme.CIndentGuide)
	for i, want := range []bool{false, false, true, true, false, false} { // the blank line too
		if got := drawsGuide(rows[i], bright); got != want {
			t.Errorf("row %d has a bright guide = %v, want %v: %q", i, got, want, rows[i])
		}
	}
	if !drawsGuide(rows[2], plain) {
		t.Errorf("the outer guide is not in the plain color: %q", rows[2])
	}
}

// In a unified diff a deleted line inside the block of the cursor has the bright
// guide too, so the guide is not cut there; one after the block has none.
func TestBlockGuideOnDeletedLines(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git がありません")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	file := filepath.Join(dir, "a.go")
	os.WriteFile(file, []byte("func f() {\n    a()\n    b()\n    c()\n}\n    d()\n\n"), 0o644)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	os.WriteFile(file, []byte("func f() {\n    a()\n    c()\n}\n\n"), 0o644)
	a := mustNew(dir, file)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	inside(a).Desk.Diff().On = true
	inside(a).Desk.Diff().Base = core.BaseHead
	inside(a).Desk.Diff().Split = false
	a.core.ApplyChanges(core.LoadChanges(inside(a).Desk.Diff().Gen, *inside(a).Root, core.BaseHead, nil).(core.ChangesLoadedMsg))
	tb := a.core.CurText()
	tb.Buf.Cur.Row, tb.Buf.Cur.Col = 1, 4
	o := a.core.EditorOpts(tb, true).PaneOpts
	o.IndentGuides = true
	lines := a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), o)[0].Lines
	want := map[string]bool{"    a()": true, "    b()": true, "    c()": true, "    d()": false}
	for _, ln := range lines {
		text := ""
		for _, sp := range ln.Spans {
			text += sp.Text
		}
		w, ok := want[text]
		if ok && (len(ln.Bright) > 0) != w {
			t.Errorf("%q bright = %v, want %v", text, ln.Bright, w)
		}
		delete(want, text)
	}
	if len(want) > 0 {
		t.Errorf("lines not shown: %v", want)
	}

	// scrolled so that the deleted line is the first one shown
	dv := a.core.DiffFor(tb)
	g := a.dvGeom(a.layout())
	g.H = 1
	dv.SetTop(tb.Buf, dv.NewRow(1)+1, g.H) // one row below "    a()"
	ln := a.core.BuildDiffPanes(tb, dv, g, o)[0].Lines[0]
	if !ln.HasMark(core.MarkDeleted) {
		t.Fatalf("the view does not start at the deleted line: %+v", ln)
	}
	if len(ln.Bright) == 0 {
		t.Error("the deleted line at the top of the view has no bright guide")
	}
}
