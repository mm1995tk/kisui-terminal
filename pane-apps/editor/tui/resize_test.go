package tui_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// The sizes that resizing goes by (the constants of resize.go and panelHeight).
const (
	resizeStep = 2  // the cells that one key moves a border
	minSideW   = 10 // the narrowest side bar
	minPaneW   = 10 // and side of a diff, or of a preview
	minPanelH  = 6  // the lowest terminal panel
)

// resizeApp is an App with the side bar and the terminal panel, and no file open.
func resizeApp(t *testing.T) *testApp {
	t.Helper()
	a := mustNew(t.TempDir(), "")
	a.ShowTerm(true)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return a
}

func TestResizeKeys(t *testing.T) {
	a := resizeApp(t)
	side, panel := a.layout().sideW, a.layout().panelH

	a.StartResize()
	keys(a, "right", "up")
	l := a.layout()
	if l.sideW != side+resizeStep || l.panelH != panel+resizeStep {
		t.Fatalf("side %d->%d panel %d->%d", side, l.sideW, panel, l.panelH)
	}
	// keys do not leak to the editor while resizing, and Esc leaves the mode
	keys(a, "esc")
	if a.core.Facts().Layout.ResizeMode {
		t.Fatal("still in resize mode")
	}
	// the size is kept across close and reopen
	inside(a).Stage.ToggleSide()
	a.settle()
	if a.layout().sideW != 0 {
		t.Fatalf("the side bar is %d wide when it is closed", a.layout().sideW)
	}
	inside(a).Stage.ToggleSide()
	a.settle()
	if a.layout().sideW != side+resizeStep {
		t.Fatalf("size lost: %d", a.layout().sideW)
	}

	a.StartResize()
	keys(a, "=")
	if l := a.layout(); l.sideW != side || l.panelH != panel {
		t.Fatalf("reset: %d %d", l.sideW, l.panelH)
	}
}

func TestResizeClamp(t *testing.T) {
	a := resizeApp(t)
	a.StartResize()
	for range 200 {
		keys(a, "left", "down")
	}
	if l := a.layout(); l.sideW != minSideW || l.panelH != minPanelH {
		t.Fatalf("min: %d %d", l.sideW, l.panelH)
	}
	for range 200 {
		keys(a, "right", "up")
	}
	l := a.layout()
	if l.sideW > 120/2 || l.panelH > 40-8 {
		t.Fatalf("max: %d %d", l.sideW, l.panelH)
	}
	// shrinking the window pulls the stored size back into range
	a.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	l = a.layout()
	if l.rightW < 10 || l.editH < 0 || l.sideW > 40/2 {
		t.Fatalf("small window: %+v", l)
	}
}

// markdownApp is an App of the size w x h with a Markdown file and its preview beside it.
func markdownApp(t *testing.T, w, h int) *testApp {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.md")
	if err := os.WriteFile(file, []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := mustNew(dir, file)
	a.core.Facts().Cur.Text().Preview().Restore(core.PreviewSplit)
	a.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return a
}

func TestResizePreviewRatio(t *testing.T) {
	a := markdownApp(t, 120, 40)
	editor := func() int { return a.textW() + 1 } // with its scroll bar
	def := editor()
	if def != (a.layout().rightW-1)/2 {
		t.Fatalf("default split changed: %d", def)
	}
	a.StartResize()
	keys(a, ">")
	if editor() <= def {
		t.Fatal("editor should grow")
	}
	for range 50 {
		keys(a, "<")
	}
	if w := editor(); w < minPaneW {
		t.Fatalf("editor too narrow: %d", w)
	}
}

// The border beside a preview is dragged with the mouse, and neither side gets too narrow.
func TestResizePreviewDrag(t *testing.T) {
	a := markdownApp(t, 120, 40)
	l := a.layout()
	border := func() int { return l.rightX + a.textW() + 1 }
	a.press(border(), l.editY+3)
	for _, c := range []struct{ to, lo, hi int }{
		{to: l.rightX + 30, lo: l.rightX + 29, hi: l.rightX + 30},
		{to: l.rightX, lo: l.rightX + minPaneW, hi: l.rightX + minPaneW},
		{to: l.rightX + l.rightW, lo: l.rightX + l.rightW/2, hi: l.rightX + l.rightW - 1 - minPaneW},
	} {
		a.drag(c.to, l.editY+3)
		if got := border(); got < c.lo || got > c.hi {
			t.Errorf("dragged to %d: the border is at %d, want %d to %d", c.to, got, c.lo, c.hi)
		}
	}
	a.release(l.rightX+30, l.editY+3)
}

func TestResizeMouseDrag(t *testing.T) {
	a := resizeApp(t)
	l := a.layout()

	a.press(l.sideW, 5)
	a.drag(40, 5)
	a.release(40, 5)
	a.drag(50, 5) // the border was let go
	if a.layout().sideW != 40 {
		t.Fatalf("side drag: %d", a.layout().sideW)
	}

	a.press(60, l.panelY)
	a.drag(60, l.panelY-5)
	a.release(60, l.panelY-5)
	if got := a.layout().panelH; got != l.panelH+5 {
		t.Fatalf("panel drag: %d want %d", got, l.panelH+5)
	}
}

func TestResizeWithCompletionOpen(t *testing.T) {
	a := resizeApp(t)
	inside(a).LspUI.Offer(core.NewBuffer(), core.Pos{Row: 0, Col: 0}, []core.CompletionItem{{
		Label: "a", Detail: "", Kind: 0, InsertText: "", FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 0,
	}})
	panel := a.layout().panelH
	a.StartResize()
	keys(a, "up")
	if a.layout().panelH != panel+resizeStep {
		t.Fatalf("panel %d->%d", panel, a.layout().panelH)
	}
}

// A press while a border is being dragged means that its release was lost: the border
// does not follow the pointer any more.
func TestResizeLostRelease(t *testing.T) {
	a := resizeApp(t)
	l := a.layout()
	a.press(l.sideW, 5)
	a.press(60, 5)
	a.drag(40, 5)
	if got := a.layout().sideW; got != l.sideW {
		t.Fatalf("the border moved from %d to %d", l.sideW, got)
	}
}

func TestDiffSplitResize(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	l := a.layout()
	w := l.rightW - 1 // the change bar
	left := func() int { return a.dvGeom().LeftW }
	if got := left(); got != (w-1)/2 {
		t.Fatalf("default %d", got)
	}
	// the border is dragged from the first row of the diff
	a.press(l.rightX+left(), l.editY)
	a.drag(l.rightX+30, l.editY)
	if got := left(); got < 29 || got > 30 {
		t.Fatalf("drag to 30: %d", got)
	}
	a.drag(l.rightX, l.editY)
	if got := left(); got != minPaneW {
		t.Fatalf("left min: %d", got)
	}
	a.drag(l.rightX+w, l.editY)
	if got := left(); w-1-got < minPaneW {
		t.Fatalf("right min: left %d of %d", got, w)
	}
	a.release(l.rightX+w, l.editY)
	a.StartResize()
	keys(a, "=", "esc")
	if got := left(); got != (w-1)/2 {
		t.Fatalf("reset %d", got)
	}
	// the row above it is the header, where a press switches the split
	a.press(l.rightX+left(), l.top)
	if inside(a).Desk.Diff().Split() {
		t.Fatal("a press on the header does not switch the split")
	}
	a.drag(l.rightX+30, l.top)
	a.release(l.rightX+30, l.top)
	a.click(l.rightX+50, l.top)
	if got := left(); got != (w-1)/2 {
		t.Fatalf("the header row dragged the border to %d", got)
	}
}

func TestResizeKeysFollowFocus(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.ShowTerm(true)
	a.settle()
	if !a.core.Facts().Cur.Split {
		t.Fatal("split is not shown")
	}
	l := a.layout()
	diffLeft := func() int { return a.dvGeom().LeftW }
	side, panel, left, tree := l.sideW, l.panelH, diffLeft(), a.core.Facts().ExplorerH

	// the editor: ← → move the │ of the split diff, ↑ ↓ the terminal
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()
	keys(a, "l", "k")
	if got := diffLeft(); got <= left {
		t.Fatalf("diff left %d -> %d", left, got)
	}
	if l := a.layout(); l.sideW != side || l.panelH != panel+resizeStep {
		t.Fatalf("side %d->%d panel %d->%d", side, l.sideW, panel, l.panelH)
	}
	keys(a, "h", "h")
	if got := diffLeft(); got >= left {
		t.Fatalf("diff left %d -> %d", left, got)
	}

	// CHANGES: ← → move the sidebar edge, ↑ ↓ the border above CHANGES
	inside(a).Regions.SetFocus(core.FocusChanges)
	keys(a, "right", "up")
	if got := a.layout().sideW; got != side+resizeStep {
		t.Fatalf("side %d -> %d", side, got)
	}
	if got := a.core.Facts().ExplorerH; got != tree-resizeStep {
		t.Fatalf("tree %d -> %d", tree, got)
	}
	keys(a, "down")
	if got := a.core.Facts().ExplorerH; got != tree {
		t.Fatalf("tree back %d -> %d", tree, got)
	}

	// the terminal: ← → move the sidebar edge
	inside(a).Regions.SetFocus(core.FocusTerminal)
	keys(a, "left")
	if got := a.layout().sideW; got != side {
		t.Fatalf("side back %d -> %d", side, got)
	}
}

// On a wide screen one percent is more than a key step; the border still moves.
func TestResizeKeysWideScreen(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.Update(tea.WindowSizeMsg{Width: 300, Height: 300})
	if !a.core.Facts().Cur.Split {
		t.Fatal("split is not shown")
	}
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()
	for _, k := range []string{"l", "h"} {
		before := a.dvGeom().LeftW
		keys(a, k)
		if got := a.dvGeom().LeftW; got == before {
			t.Fatalf("%s: diff left stays %d", k, got)
		}
	}
	inside(a).Regions.SetFocus(core.FocusChanges)
	for _, k := range []string{"j", "k"} {
		before := a.core.Facts().ExplorerH
		keys(a, k)
		if got := a.core.Facts().ExplorerH; got == before {
			t.Fatalf("%s: tree stays %d", k, got)
		}
	}
}

func TestResizeKeysEditorBorders(t *testing.T) {
	a := markdownApp(t, 200, 40)
	preview := a.core.Facts().Cur.Text().Preview()
	preview.Restore(core.PreviewOff)
	a.settle()
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()
	// nothing on the right: the sidebar edge
	side := a.layout().sideW
	keys(a, "l")
	if got := a.layout().sideW; got != side+resizeStep {
		t.Fatalf("side %d -> %d", side, got)
	}
	// the Markdown preview: its left edge
	preview.Restore(core.PreviewSplit)
	a.settle()
	edit := a.textW()
	keys(a, "l")
	if got := a.textW(); got <= edit {
		t.Fatalf("editor %d -> %d", edit, got)
	}
}

// TestResizeBorderLit: in resize mode the borders the arrow keys move are drawn
// in the accent color, and only then.
func TestResizeBorderLit(t *testing.T) {
	a := resizeApp(t)
	lit := func() (side, term bool) {
		frame := a.render()
		return strings.Contains(frame, theme.StSeparatorLit.Render("│")),
			strings.Contains(frame, theme.StPanelBordLit.Render(strings.Repeat("─", a.layout().fullW)))
	}
	if side, term := lit(); side || term {
		t.Fatalf("lit outside resize mode: side %v term %v", side, term)
	}
	a.StartResize()
	if side, term := lit(); !side || !term {
		t.Fatalf("the borders being moved are not lit: side %v term %v", side, term)
	}
	keys(a, "esc")
	if side, term := lit(); side || term {
		t.Fatalf("lit after leaving resize mode: side %v term %v", side, term)
	}
	// a border dragged with the mouse is lit too
	l := a.layout()
	a.press(l.sideW, 5)
	if side, term := lit(); !side || term {
		t.Fatalf("while the side border is dragged: side %v term %v", side, term)
	}
	a.release(l.sideW, 5)
	if side, _ := lit(); side {
		t.Fatal("the side border stays lit after the drag")
	}
}
