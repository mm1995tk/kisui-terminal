package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/mouse"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

func resizeApp(t *testing.T) *App {
	a := mustNew(t.TempDir(), "")
	a.w, a.h = 120, 40
	a.pushSizes()
	return a
}

func press(a *App, key string) {
	a.core.HandleKey(textKey(key))
}

func TestResizeKeys(t *testing.T) {
	a := resizeApp(t)
	a.areas.showTerm = true
	side, panel := a.layout().sideW, a.layout().panelH

	a.StartResize()
	a.core.HandleKey(core.Key{
		Code:        KeyRight,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	a.core.HandleKey(core.Key{
		Code:        KeyUp,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	l := a.layout()
	if l.sideW != side+resizeStep || l.panelH != panel+resizeStep {
		t.Fatalf("side %d->%d panel %d->%d", side, l.sideW, panel, l.panelH)
	}

	// keys do not leak to the editor while resizing, and Esc leaves the mode
	a.core.HandleKey(core.Key{
		Code:        KeyEsc,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.areas.resizeMode {
		t.Fatal("still in resize mode")
	}

	// the size is kept across close and reopen
	inside(a).Stage.ToggleSide()
	inside(a).Stage.ToggleSide()
	if a.layout().sideW != side+resizeStep {
		t.Fatalf("size lost: %d", a.layout().sideW)
	}

	a.StartResize()
	press(a, "=")
	if l := a.layout(); l.sideW != side || l.panelH != panel {
		t.Fatalf("reset: %d %d", l.sideW, l.panelH)
	}
}

func TestResizeClamp(t *testing.T) {
	a := resizeApp(t)
	a.areas.showTerm = true
	a.StartResize()
	for range 200 {
		a.core.HandleKey(core.Key{
			Code:        KeyLeft,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		})
		a.core.HandleKey(core.Key{
			Code:        KeyDown,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		})
	}
	if l := a.layout(); l.sideW != minSideW || l.panelH != 6 {
		t.Fatalf("min: %d %d", l.sideW, l.panelH)
	}
	for range 200 {
		a.core.HandleKey(core.Key{
			Code:        KeyRight,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		})
		a.core.HandleKey(core.Key{
			Code:        KeyUp,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		})
	}
	l := a.layout()
	if l.sideW > a.w/2 || l.panelH > a.h-8 {
		t.Fatalf("max: %d %d", l.sideW, l.panelH)
	}
	// shrinking the window pulls the stored size back into range
	a.w, a.h = 40, 12
	a.pushSizes()
	l = a.layout()
	if l.rightW < 10 || l.editH < 0 {
		t.Fatalf("small window: %+v", l)
	}
}

func TestResizePreviewRatio(t *testing.T) {
	a := resizeApp(t)
	l := a.layout()
	def := a.editorWidth(l.rightW)
	if def != (l.rightW-1)/2 {
		t.Fatalf("default split changed: %d", def)
	}
	a.StartResize()
	press(a, ">")
	if a.editorWidth(l.rightW) <= def {
		t.Fatal("editor should grow")
	}
	for range 50 {
		press(a, "<")
	}
	if w := a.editorWidth(l.rightW); w < minPaneW {
		t.Fatalf("editor too narrow: %d", w)
	}
}

func TestResizeMouseDrag(t *testing.T) {
	a := resizeApp(t)
	a.areas.showTerm = true
	l := a.layout()
	point := func(act mouse.Action, x, y int) {
		a.HandleMouse(a.locate(x, y, mouse.Event{
			Action: act,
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

	point(mouse.Press, l.sideW, 5)
	point(mouse.Motion, 40, 5)
	point(mouse.Release, 40, 5)
	if a.layout().sideW != 40 || a.areas.resizing != core.ResizeNone {
		t.Fatalf("side drag: %d", a.layout().sideW)
	}

	point(mouse.Press, 60, l.panelY)
	point(mouse.Motion, 60, l.panelY-5)
	point(mouse.Release, 60, l.panelY-5)
	if got := a.layout().panelH; got != l.panelH+5 {
		t.Fatalf("panel drag: %d want %d", got, l.panelH+5)
	}
}

func TestResizeWithCompletionOpen(t *testing.T) {
	a := resizeApp(t)
	a.areas.showTerm = true
	inside(a).LspUI.Offer(core.NewBuffer(), core.Pos{Row: 0, Col: 0}, []core.CompletionItem{{
		Label: "a", Detail: "", Kind: 0, InsertText: "", FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 0,
	}})
	panel := a.layout().panelH
	a.StartResize()
	a.core.HandleKey(core.Key{
		Code:        KeyUp,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if a.layout().panelH != panel+resizeStep {
		t.Fatalf("panel %d->%d", panel, a.layout().panelH)
	}
}

func TestResizeLostRelease(t *testing.T) {
	a := resizeApp(t)
	a.areas.resizing = core.ResizeSide
	a.HandleMouse(a.locate(60, 5, mouse.Event{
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
	if a.areas.resizing != core.ResizeNone {
		t.Fatal("stale drag state kept")
	}
}

func TestDiffSplitResize(t *testing.T) {
	a := resizeApp(t)
	l := a.layout()
	w := l.rightW - 1
	if got := a.diffLeftWidth(w); got != (w-1)/2 {
		t.Fatalf("default %d", got)
	}

	a.areas.resizing = core.ResizeDiff
	a.dragResize(l, l.rightX+30, l.editY)
	if got := a.diffLeftWidth(w); got < 29 || got > 30 {
		t.Fatalf("drag to 30: %d", got)
	}

	a.dragResize(l, l.rightX, l.editY)
	if got := a.diffLeftWidth(w); got != minPaneW {
		t.Fatalf("left min: %d", got)
	}
	a.dragResize(l, l.rightX+w, l.editY)
	if got := a.diffLeftWidth(w); w-1-got < minPaneW {
		t.Fatalf("right min: left %d of %d", got, w)
	}

	a.areas.resizing = core.ResizeNone
	a.StartResize()
	press(a, "=")
	if got := a.diffLeftWidth(w); got != (w-1)/2 {
		t.Fatalf("reset %d", got)
	}
}

func TestResizeKeysFollowFocus(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.areas.showTerm = true
	if a.render(); !a.core.Facts().Cur.Split || a.core.Facts().Of(a.core.Facts().Cur.Text()).Diff == nil {
		t.Skip("split is not shown")
	}
	l := a.layout()
	w := a.dvGeom(l).RightW + a.dvGeom(l).LeftW + 1
	side, panel, left, tree := l.sideW, l.panelH, a.diffLeftWidth(w), a.core.Facts().ExplorerH

	// the editor: ← → move the │ of the split diff, ↑ ↓ the terminal
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()
	press(a, "l")
	press(a, "k")
	if got := a.diffLeftWidth(w); got <= left {
		t.Fatalf("diff left %d -> %d", left, got)
	}
	if l := a.layout(); l.sideW != side || l.panelH != panel+resizeStep {
		t.Fatalf("side %d->%d panel %d->%d", side, l.sideW, panel, l.panelH)
	}
	press(a, "h")
	press(a, "h")
	if got := a.diffLeftWidth(w); got >= left {
		t.Fatalf("diff left %d -> %d", left, got)
	}

	// CHANGES: ← → move the sidebar edge, ↑ ↓ the border above CHANGES
	inside(a).Regions.SetFocus(core.FocusChanges)
	press(a, "right")
	press(a, "up")
	if got := a.layout().sideW; got != side+resizeStep {
		t.Fatalf("side %d -> %d", side, got)
	}
	if got := a.core.Facts().ExplorerH; got != tree-resizeStep {
		t.Fatalf("tree %d -> %d", tree, got)
	}
	press(a, "down")
	if got := a.core.Facts().ExplorerH; got != tree {
		t.Fatalf("tree back %d -> %d", tree, got)
	}

	// the terminal: ← → move the sidebar edge
	inside(a).Regions.SetFocus(core.FocusTerminal)
	press(a, "left")
	if got := a.layout().sideW; got != side {
		t.Fatalf("side back %d -> %d", side, got)
	}
}

// On a wide screen one percent is more than a key step; the border still moves.
func TestResizeKeysWideScreen(t *testing.T) {
	a, _ := gitDiffApp(t)
	inside(a).Desk.Diff().Command("split")
	a.Update(tea.WindowSizeMsg{Width: 300, Height: 300})
	if a.render(); !a.core.Facts().Cur.Split || a.core.Facts().Of(a.core.Facts().Cur.Text()).Diff == nil {
		t.Skip("split is not shown")
	}
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()
	for _, k := range []string{"l", "h"} {
		before := a.dvGeom(a.layout()).LeftW
		press(a, k)
		if got := a.dvGeom(a.layout()).LeftW; got == before {
			t.Fatalf("%s: diff left stays %d", k, got)
		}
	}
	inside(a).Regions.SetFocus(core.FocusChanges)
	for _, k := range []string{"j", "k"} {
		before := a.core.Facts().ExplorerH
		press(a, k)
		if got := a.core.Facts().ExplorerH; got == before {
			t.Fatalf("%s: tree stays %d", k, got)
		}
	}
}

func TestResizeKeysEditorBorders(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.md")
	os.WriteFile(file, []byte("# a\n"), 0o644)
	a := mustNew(dir, file)
	a.Update(tea.WindowSizeMsg{Width: 200, Height: 40})
	inside(a).Regions.SetFocus(core.FocusEditor)
	a.StartResize()

	// nothing on the right: the sidebar edge
	side := a.layout().sideW
	press(a, "l")
	if got := a.layout().sideW; got != side+resizeStep {
		t.Fatalf("side %d -> %d", side, got)
	}

	// the Markdown preview: its left edge
	a.core.Facts().Cur.Text().Preview().Restore(core.PreviewSplit)
	l := a.layout()
	edit := a.editW(a.core.Facts().Cur.Text(), l)
	press(a, "l")
	if got := a.editW(a.core.Facts().Cur.Text(), a.layout()); got <= edit {
		t.Fatalf("editor %d -> %d", edit, got)
	}
}

// TestResizeBorderLit: in resize mode the borders the arrow keys move are drawn
// in the accent color, and only then.
func TestResizeBorderLit(t *testing.T) {
	a := resizeApp(t)
	a.areas.showTerm = true
	a.fit()
	sideLit, termLit := theme.StSeparatorLit.Render("│"), theme.StPanelBordLit.Render(strings.Repeat("─", a.layout().fullW))
	frame := func() string { s, _ := a.renderFrame(); return s }
	if f := frame(); strings.Contains(f, sideLit) || strings.Contains(f, termLit) {
		t.Fatal("a border is lit outside resize mode")
	}

	a.StartResize()
	l := a.layout()
	if !a.borderLit(l, core.ResizeSide) || !a.borderLit(l, core.ResizeTerm) {
		t.Fatalf("lit: side %v term %v", a.borderLit(l, core.ResizeSide), a.borderLit(l, core.ResizeTerm))
	}
	if f := frame(); !strings.Contains(f, sideLit) || !strings.Contains(f, termLit) {
		t.Fatal("the borders being moved are not lit")
	}

	press(a, "esc")
	if f := frame(); strings.Contains(f, sideLit) || strings.Contains(f, termLit) {
		t.Fatal("a border stays lit after leaving resize mode")
	}

	// a border dragged with the mouse is lit too
	a.areas.resizing = core.ResizeSide
	if f := frame(); !strings.Contains(f, sideLit) {
		t.Fatal("the dragged border is not lit")
	}
	a.areas.resizing = core.ResizeNone
}

// The border between the two sides of a diff is dragged from the first row of
// the diff; the row above it is the header, where a press switches the split.
func TestDiffSplitBorderHit(t *testing.T) {
	a, _ := gitDiffApp(t)
	l := a.layout()
	x := l.rightX + a.dvGeom(l).LeftW
	if got := a.resizeHit(l, x, l.editY); got != core.ResizeDiff {
		t.Fatalf("first row of the diff: %v, want ResizeDiff", got)
	}
	if got := a.resizeHit(l, x, l.top); got == core.ResizeDiff {
		t.Fatal("the header row drags the border")
	}
}
