package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
)

// leftDiffApp is gitDiffApp with a.txt (HEAD "a b c d e", working tree
// "a c d x e") shown side by side in Helix mode.
func leftDiffApp(t *testing.T) *App {
	t.Helper()
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
	return a
}

func TestLeftSideSelectsAndCopies(t *testing.T) {
	a := leftDiffApp(t)
	right := a.core.Facts().Cur.Text()
	rightCur := right.Buf.Cur
	keys(a, "space", "w", "h")
	l := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left
	if l == nil {
		t.Fatal("Space w h did not put the cursor on the left side")
	}
	keys(a, "j", "x", "y") // the line "b", which the working tree deleted
	if got := inside(a).EditKeys.Register(); got != "b\n" {
		t.Errorf("copied %q, want \"b\\n\"", got)
	}
	if right.Buf.Cur != rightCur {
		t.Errorf("the right cursor moved to %v", right.Buf.Cur)
	}
	if !dicttest.In(a.core.StatusOf().Position.String(), dict.Dict.Selected) {
		t.Errorf("the status line does not tell the left selection: %v", a.core.StatusOf().Position)
	}
}

func TestLeftSideCannotBeEdited(t *testing.T) {
	a := leftDiffApp(t)
	file := fileText(a)
	before := string(file)
	keys(a, "space", "w", "h")
	l := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left
	keys(a, "j", "x", "d") // delete the line
	if inside(a).Status.Msg().IsZero() || !inside(a).Status.Bad() {
		t.Errorf("a refused delete shows no error: %v", inside(a).Status.Msg())
	}
	keys(a, "i", "z", "esc") // type into it
	if got := string(l.Buf.Lines[1]); got != "b" {
		t.Errorf("the base line is now %q", got)
	}
	if l.Buf.Dirty || a.core.Facts().Cur.Text().Buf.Dirty {
		t.Error("an edit went through")
	}
	if got := string(fileText(a)); got != before {
		t.Errorf("the file changed: %q", got)
	}
}

func fileText(a *App) []byte {
	b, _ := os.ReadFile(a.core.Facts().Cur.Text().Buf.Path)
	return b
}

func TestLeftSideBackToRight(t *testing.T) {
	a := leftDiffApp(t)
	keys(a, "space", "w", "h")
	keys(a, "j")
	keys(a, "space", "w", "l")
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left != nil {
		t.Fatal("Space w l kept the cursor on the left")
	}
	keys(a, "j")
	if got := a.core.Facts().Cur.Text().Buf.Cur.Row; got != 1 {
		t.Errorf("j after going back moved the right cursor to row %d, want 1", got)
	}
	keys(a, "space", "w", "w")
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left == nil {
		t.Error("Space w w did not switch to the left")
	}
}

func TestLeftSideNeedsSplit(t *testing.T) {
	a := leftDiffApp(t)
	inside(a).Desk.Diff().Command("unified")
	keys(a, "space", "w", "h")
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left != nil {
		t.Error("the unified diff has a left side")
	}
	dv := openNewFile(t, a)
	inside(a).Desk.Diff().Command("split")
	keys(a, "space", "w", "h")
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left != nil || dv.Left != nil {
		t.Error("a new file has a left side")
	}
}

func TestLeftSideMouse(t *testing.T) {
	a := leftDiffApp(t)
	l := a.layout()
	g := a.dvGeom(l)
	dv := a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
	// the display row of the base line "b" (index 1)
	y := g.Top + dv.OldRow(1) - dv.Start(a.core.Facts().Cur.Text().Buf.ScrollRow)
	press := func(x, y int) {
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
	}
	press(l.rightX+core.GutterWidthFor(len(dv.Old())), y)
	lt := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left
	if lt == nil {
		t.Fatal("clicking the left side did not put the cursor there")
	}
	if got := lt.Buf.Cur.Row; got != 1 {
		t.Errorf("the left cursor is on row %d, want 1", got)
	}
	// drag to the next line selects across the two
	a.HandleMouse(a.locate(l.rightX+core.GutterWidthFor(len(dv.Old()))+1, y+1, mouse.Event{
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
	a.HandleMouse(a.locate(l.rightX+core.GutterWidthFor(len(dv.Old()))+1, y+1, mouse.Event{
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
	if got := lt.Buf.SelectedText(); got == "" {
		t.Errorf("dragging on the left selected nothing (cursor %v)", lt.Buf.Cur)
	}
	// clicking the right side moves the cursor back
	press(g.RightX+g.RightW/2, y)
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left != nil {
		t.Error("clicking the right side kept the cursor on the left")
	}
	view := ansi.Strip(a.render())
	if !strings.Contains(view, "a.txt") {
		t.Error("the view does not draw")
	}
}

func TestLeftSideReachesALongDeletion(t *testing.T) {
	a, file := gitDiffApp(t)
	var old, cur []string
	old = append(old, "top")
	for i := range 60 {
		old = append(old, "gone"+string(rune('a'+i%26))+string(rune('a'+i/26)))
	}
	old = append(old, "bottom")
	cur = []string{"top", "bottom"}
	os.WriteFile(file, []byte(strings.Join(old, "\n")+"\n"), 0o644)
	gitIn(t, *inside(a).Root, "add", "a.txt")
	gitIn(t, *inside(a).Root, "commit", "-q", "-m", "long")
	os.WriteFile(file, []byte(strings.Join(cur, "\n")+"\n"), 0o644)
	a.core.Apply(func() []core.Effect {
		coretest.ReadChanges(a.core, core.BaseHead, core.RightWork, nil)
		return nil
	})
	a.core.Diffs().OpenChange(inside(a).Desk.Diff().File())
	inside(a).Desk.Diff().Command("split")
	a.core.Apply(func() []core.Effect { a.core.DiffSides().FocusDiffSide(true); return nil })
	keys(a, "G") // the last base line
	view := ansi.Strip(a.render())
	if !strings.Contains(view, "bottom") {
		t.Errorf("the last base line is not shown after G:\n%s", view)
	}
	keys(a, "g", "g")
	for range 40 {
		keys(a, "j")
	}
	view = ansi.Strip(a.render())
	lt := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left
	if lt == nil {
		t.Fatal("no left side")
	}
	if want := string(lt.Buf.Lines[lt.Buf.Cur.Row]); !strings.Contains(view, want) {
		t.Errorf("the line under the cursor %q is not on screen:\n%s", want, view)
	}
}

func TestLeftSideSpaceYAndP(t *testing.T) {
	a := leftDiffApp(t)
	keys(a, "space", "w", "h")
	keys(a, "j", "x", "space", "y")
	if inside(a).EditKeys.Register() != "b\n" {
		t.Errorf("Space y copied %q, want the left selection", inside(a).EditKeys.Register())
	}
	before := string(fileText(a))
	keys(a, "space", "p")
	if string(fileText(a)) != before || a.core.Facts().Cur.Text().Buf.Dirty {
		t.Error("Space p changed the file from the left side")
	}
}

// A double click selects the word in the side it is on, the left one
// included, and leaves the other side alone.
func TestDoubleClickSelectsWordOnBothSides(t *testing.T) {
	a := leftDiffApp(t)
	l := a.layout()
	g := a.dvGeom(l)
	dv := a.core.DiffSides().DiffFor(a.core.Facts().Cur.Text())
	right := a.core.Facts().Cur.Text()
	press := func(x, y, clicks int) {
		a.HandleMouse(a.locate(x, y, mouse.Event{
			Action: mouse.Press,
			Button: mouse.Left,
			Clicks: clicks,
			Region: 0,
			Row:    0,
			Col:    0,
			Shift:  false,
			Alt:    false,
			Ctrl:   false,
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
	// the base line "b", which the working tree deleted
	y := g.Top + dv.OldRow(1) - dv.Start(right.Buf.ScrollRow)
	x := l.rightX + core.GutterWidthFor(len(dv.Old()))
	press(x, y, 1)
	lt := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left
	if lt == nil {
		t.Fatal("clicking the left side did not put the cursor there")
	}
	if got := lt.Buf.SelectedText(); got != "" {
		t.Fatalf("a single click selected %q", got)
	}
	press(x, y, 2)
	if got := lt.Buf.SelectedText(); got != "b" {
		t.Errorf("a double click on the left selected %q, want %q", got, "b")
	}
	if got := right.Buf.SelectedText(); got != "" {
		t.Errorf("the right side selected %q", got)
	}
	// the right side: the line "c"
	y = g.Top + dv.NewRow(1) - dv.Start(right.Buf.ScrollRow)
	press(g.RightX+core.GutterWidth(right.Buf), y, 1)
	press(g.RightX+core.GutterWidth(right.Buf), y, 2)
	if a.core.Facts().Of(a.core.Facts().Cur.Text()).Left != nil {
		t.Fatal("clicking the right side left the cursor on the left")
	}
	if got := right.Buf.SelectedText(); got != "c" {
		t.Errorf("a double click on the right selected %q, want %q", got, "c")
	}
}

// A double click selects nothing where there is no text under the pointer: in
// the gutter, and on a display row that has no line on the side clicked. The
// other line that the cursor snaps to must not be selected.
func TestDoubleClickOnNoTextSelectsNothing(t *testing.T) {
	a := leftDiffApp(t)
	l := a.layout()
	g := a.dvGeom(l)
	right := a.core.Facts().Cur.Text()
	dv := a.core.DiffSides().DiffFor(right)
	row := func(i int) int { return g.Top + i - dv.Start(right.Buf.ScrollRow) }
	double := func(x, y int) {
		for _, c := range []int{1, 2} {
			a.HandleMouse(a.locate(x, y, mouse.Event{
				Action: mouse.Press,
				Button: mouse.Left,
				Clicks: c,
				Region: 0,
				Row:    0,
				Col:    0,
				Shift:  false,
				Alt:    false,
				Ctrl:   false,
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
	}
	selected := func() string {
		s := right.Buf.SelectedText()
		if lt := a.core.Facts().Of(a.core.Facts().Cur.Text()).Left; lt != nil {
			s += lt.Buf.SelectedText()
		}
		return s
	}
	leftX := l.rightX + core.GutterWidthFor(len(dv.Old()))
	rightX := g.RightX + core.GutterWidth(right.Buf)
	var noOld, noNew = -1, -1
	for i, r := range dv.Rows() {
		if r.New < 0 && noNew < 0 {
			noNew = i
		}
		if !dv.HasOld(i) && noOld < 0 {
			noOld = i
		}
	}
	if noNew < 0 || noOld < 0 {
		t.Fatalf("the fixture has no one-sided rows: %d %d", noNew, noOld)
	}
	double(l.rightX, row(dv.NewRow(1))) // the gutter of the left side
	if got := selected(); got != "" {
		t.Errorf("the left gutter selected %q", got)
	}
	double(g.RightX, row(dv.NewRow(1))) // the gutter of the right side
	if got := selected(); got != "" {
		t.Errorf("the right gutter selected %q", got)
	}
	double(leftX, row(noOld)) // left side, no base line there
	if got := selected(); got != "" {
		t.Errorf("an empty row of the left side selected %q", got)
	}
	double(rightX, row(noNew)) // right side, a deleted line
	if got := selected(); got != "" {
		t.Errorf("an empty row of the right side selected %q", got)
	}
	// unified: a deleted line is not on the right side
	inside(a).Desk.Diff().Command("unified")
	dv = a.core.DiffSides().DiffFor(right)
	g = a.dvGeom(l)
	noNew = -1
	for i, r := range dv.Rows() {
		if r.New < 0 {
			noNew = i
			break
		}
	}
	double(g.RightX+core.GutterWidth(right.Buf), g.Top+noNew-dv.Start(right.Buf.ScrollRow))
	if got := selected(); got != "" {
		t.Errorf("a deleted line in the unified diff selected %q", got)
	}
}
