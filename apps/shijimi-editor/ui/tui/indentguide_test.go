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

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

func guideRows(src string, on bool) []string {
	b := core.NewBuffer()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	rows := draw.RenderEditor(core.NewTab(b), 40, len(b.Lines), core.EditorOpts{
		IndentGuides: on,
		Focused:      false,
		Query:        "",
		CursorColor:  "",
		Relative:     false,
		GutterMark:   nil,
	})
	gw := core.GutterWidth(b)
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = strings.TrimRight(string([]rune(ansi.Strip(r))[gw:]), " ")
	}
	return out
}

func TestIndentGuides(t *testing.T) {
	src := "func x() {\n    if ok {\n\n        f()\n    }\n}"
	got := guideRows(src, true)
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
	got := guideRows(src, true)
	if got[2] != "│   │   c" {
		t.Errorf("tab row = %q", got[2])
	}
	if off := guideRows(src, false); strings.Contains(strings.Join(off, ""), "│") {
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
	a.core.Gd.On = true
	a.core.Gd.Base = core.BaseHead
	a.core.ApplyChanges(core.LoadChanges(a.core.Gd.Gen, a.core.Root, core.BaseHead, nil).(core.ChangesLoadedMsg))
	tb := a.core.CurText()
	o := a.core.EditorOpts(tb, true).PaneOpts
	o.IndentGuides = true

	a.core.Gd.Split = true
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

	a.core.Gd.Split = false
	panes = a.core.BuildDiffPanes(tb, a.core.DiffFor(tb), a.dvGeom(a.layout()), o)
	if got := panes[0].Lines[2].Guides; !slices.Equal(got, want) { // the deleted "    b()"
		t.Errorf("unified deleted line guides = %v, want %v", got, want)
	}

	o.IndentGuides = false
	a.core.Gd.Split = true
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
	var added screen.Line
	for _, ln := range p.Lines {
		if ln.No == 3 {
			added = ln
		}
	}
	if len(added.Guides) == 0 {
		t.Fatalf("added line has no guides: %+v", added)
	}
	line := draw.NewLineDrawer(p, 60, o).Draw(added)
	rgb := theme.HexRGB(theme.GuideColor(theme.CAddBg))
	if fg := fmt.Sprintf("38;2;%d;%d;%d;", rgb[0], rgb[1], rgb[2]); !strings.Contains(line, fg+"48;2;") || !strings.Contains(ansi.Strip(line), "│") {
		t.Errorf("added line does not draw its guide in %s: %q", theme.GuideColor(theme.CAddBg), line)
	}
}
