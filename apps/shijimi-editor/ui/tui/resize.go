package tui

import (
	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Pane resizing. The sizes the user picked are kept on the App, so they
// survive closing and reopening the pane; layout() clamps them on every draw.

// areaSizes is which areas of the screen are shown and the sizes the user
// picked for them.
type areaSizes struct {
	showSide    bool
	showTerm    bool
	sideW       int // the width the user gave the sidebar
	panelH      int // the height the user gave the terminal panel
	previewPct  int
	diffLeftPct int // base pane share of a split diff; 0 = half
	explorerPct int // file tree share of the diff mode sidebar; 0 = 7/10
	resizeMode  bool
	resizing    input.ResizeTarget // border being dragged with the mouse
}

const (
	resizeStep      = 2 // columns / rows per key press
	previewStepPct  = 5
	defaultPreviewP = 50
	minSideW        = 10
	minPaneW        = 10
)

// sideWidth is the sidebar width: the user's choice, or a fifth of the screen.
func (a *App) sideWidth() int {
	if a.areas.sideW > 0 {
		return core.Clamp(a.areas.sideW, minSideW, max(minSideW, min(a.w/2, a.w-30)))
	}
	return core.Clamp(a.w/5, 18, 36)
}

// panelHeight is the terminal panel height: the user's choice, or 2/5 of the screen.
func (a *App) panelHeight() int {
	h := (a.h - 1) * 2 / 5
	if a.areas.panelH > 0 {
		h = a.areas.panelH
	}
	return core.Clamp(h, 6, max(6, a.h-8))
}

// previewPercent is the share of the width the editor gets beside the preview.
func (a *App) previewPercent() int {
	if a.areas.previewPct > 0 {
		return a.areas.previewPct
	}
	return defaultPreviewP
}

// editorWidth splits the width left of the Markdown preview.
func (a *App) editorWidth(total int) int {
	avail := total - 1
	return core.Clamp(avail*a.previewPercent()/100, minPaneW, max(minPaneW, avail-minPaneW))
}

// diffLeftWidth is the base pane width of a split diff whose two panes and
// separator take w columns: the user's share, or half.
func (a *App) diffLeftWidth(w int) int {
	avail := w - 1
	if a.areas.diffLeftPct <= 0 {
		return avail / 2
	}
	return core.Clamp(avail*a.areas.diffLeftPct/100, minPaneW, max(minPaneW, avail-minPaneW))
}

// ResizeSide moves the sidebar's border by delta cells.
func (a *App) ResizeSide(delta int) {
	a.areas.sideW = a.sideWidth() + delta
	a.areas.sideW = a.sideWidth()
	a.core.FollowCursor()
}

// ResizeTerm moves the terminal panel's border by delta rows.
func (a *App) ResizeTerm(delta int) {
	a.areas.panelH = a.panelHeight() + delta
	a.areas.panelH = a.panelHeight()
	a.core.FollowCursor()
}

func (a *App) resizePreviewBy(deltaPct int) {
	a.areas.previewPct = core.Clamp(a.previewPercent()+deltaPct, 10, 90)
	a.core.FollowCursor()
}

// ResetPanes puts the borders back where they start.
func (a *App) ResetPanes() {
	a.areas.sideW, a.areas.panelH, a.areas.previewPct, a.areas.diffLeftPct, a.areas.explorerPct = 0, 0, 0, 0, 0
	a.pushLayout()
	a.core.FollowCursor()
}

// StartResize starts moving the borders with the keys.
func (a *App) StartResize() {
	a.core.CloseCompletion()
	a.core.Hover.Close()
	a.areas.resizeMode = true
	a.pushLayout()
	a.core.Status.Info("resize.hint")
}

// editorBorder is the border inside the editor area of t: the │ of a split
// diff or the one beside the Markdown preview.
func (a *App) editorBorder(t *core.Tab) input.ResizeTarget {
	switch {
	case t == nil:
	case a.core.Gd.FileOf(t) != nil:
		if a.core.SplitShown() {
			return input.ResizeDiff
		}
	case t.Md.Mode == core.PreviewSplit:
		return input.ResizePreview
	}
	return input.ResizeNone
}

// keyBorder is the border the arrow keys move in resize mode: the one beside
// the focused pane, a vertical border for ← → and a horizontal one for ↑ ↓.
func (a *App) keyBorder(_ layout, across bool) input.ResizeTarget {
	if !across {
		if (a.core.FocusIs(core.FocusExplorer) || a.core.FocusIs(core.FocusChanges)) && a.core.SideVisible() && a.core.Gd.On && !a.core.GUI.TreeHidden() {
			return input.ResizeExplorer
		}
		return input.ResizeTerm
	}
	switch {
	case a.core.FocusIs(core.FocusEditor):
		if b := a.editorBorder(a.core.CurText()); b != input.ResizeNone {
			return b
		}
	}
	return input.ResizeSide
}

// borderLit reports whether border b is drawn in the accent color: it is
// being dragged with the mouse, or the arrow keys move it in resize mode.
func (a *App) borderLit(l layout, b input.ResizeTarget) bool {
	switch {
	case b == input.ResizeNone:
		return false
	case a.areas.resizing == b:
		return true
	}
	return a.areas.resizeMode && (a.keyBorder(l, true) == b || a.keyBorder(l, false) == b)
}

// separator is the │ of border b, lit or not (see borderLit).
func (a *App) separator(l layout, b input.ResizeTarget) string {
	if a.borderLit(l, b) {
		return theme.StSeparatorLit.Render("│")
	}
	return theme.StSeparator.Render("│")
}

// pctToward is the share that gives n cells of avail, or failing that the
// nearest width past n in the direction d, so a key press always moves a
// border (one percent may be more than a cell).
func pctToward(n, avail, d int) int {
	if d > 0 {
		return (n*100 + avail - 1) / avail
	}
	return ((n+1)*100 - 1) / avail
}

// moveBorder moves a border by d columns (or rows): right or down when d > 0.
func (a *App) moveBorder(l layout, target input.ResizeTarget, d int) {
	switch target {
	case input.ResizeSide:
		a.ResizeSide(d)
	case input.ResizeTerm:
		a.ResizeTerm(-d)
	case input.ResizeDiff:
		if avail := l.rightW - 2; avail > 0 {
			a.areas.diffLeftPct = core.Clamp(pctToward(a.dvGeom(l).LeftW+d, avail, d), 1, 99)
			a.core.FollowCursor()
		}
	case input.ResizePreview:
		if avail := l.rightW - 1; avail > 0 {
			a.areas.previewPct = core.Clamp(pctToward(a.editAreaW(a.core.CurText(), l)+d, avail, d), 10, 90)
			a.core.FollowCursor()
		}
	case input.ResizeExplorer:
		if body := a.core.BodyH(); body > 0 {
			a.areas.explorerPct = core.Clamp(pctToward(a.core.ExplorerH()+d, body, d), 1, 99)
			a.pushLayout()
		}
	case input.ResizeNone:
		// nothing to resize
	}
}

// ResizeKey runs while resize mode is on; every key either resizes or leaves
// the mode.
func (a *App) ResizeKey(key string) {
	defer a.pushLayout()
	l := a.layout()
	switch key {
	case "left", "h":
		a.moveBorder(l, a.keyBorder(l, true), -resizeStep)
	case "right", "l":
		a.moveBorder(l, a.keyBorder(l, true), resizeStep)
	case "up", "k":
		a.moveBorder(l, a.keyBorder(l, false), -resizeStep)
	case "down", "j":
		a.moveBorder(l, a.keyBorder(l, false), resizeStep)
	case "<", ",":
		a.resizePreviewBy(-previewStepPct)
	case ">", ".":
		a.resizePreviewBy(previewStepPct)
	case "=":
		a.ResetPanes()
	case "esc", "enter", "q", "alt+r":
		a.areas.resizeMode = false
		a.core.Status.Clear()
		return
	}
	a.core.Status.Info("resize.hint")
}

// resizeHit returns the border under (x, y), if any.
func (a *App) resizeHit(l layout, x, y int) input.ResizeTarget {
	switch {
	case a.core.SideVisible() && x == l.sideW && y >= l.top && y < l.top+l.bodyH:
		return input.ResizeSide
	case a.areas.showTerm && y == l.panelY && x >= l.fullX:
		return input.ResizeTerm
	case a.core.SideVisible() && a.core.Gd.On && !a.core.GUI.TreeHidden() && x < l.sideW && y == l.top+a.core.ExplorerH():
		return input.ResizeExplorer
	}
	t := a.core.CurText()
	switch a.editorBorder(t) {
	case input.ResizeDiff:
		if y >= l.editY && y < l.editY+l.editH && x == l.rightX+a.dvGeom(l).LeftW {
			return input.ResizeDiff
		}
	case input.ResizePreview:
		if y >= l.editY && y < l.editY+l.editH && x == l.rightX+a.editAreaW(t, l) {
			return input.ResizePreview
		}
	case input.ResizeNone, input.ResizeSide, input.ResizeTerm, input.ResizeExplorer:
		// not a border of the editor
	}
	return input.ResizeNone
}

// dragResize moves the border being dragged to the pointer.
func (a *App) dragResize(l layout, x, y int) {
	switch a.areas.resizing {
	case input.ResizeSide:
		a.areas.sideW = x
		a.areas.sideW = a.sideWidth()
	case input.ResizeTerm:
		a.areas.panelH = l.statusY - y
		a.areas.panelH = a.panelHeight()
	case input.ResizeExplorer:
		if body := a.core.BodyH(); body > 0 {
			a.areas.explorerPct = core.Clamp(((y-l.top)*100+body-1)/body, 1, 99)
			a.pushLayout()
		}
	case input.ResizeDiff:
		if avail := l.rightW - 2; avail > 0 {
			a.areas.diffLeftPct = core.Clamp((x-l.rightX)*100/avail, 1, 99)
		}
	case input.ResizePreview:
		if avail := l.rightW - 1; avail > 0 {
			a.areas.previewPct = core.Clamp((x-l.rightX)*100/avail, 10, 90)
		}
	case input.ResizeNone:
		// nothing to resize
	}
	a.core.FollowCursor()
}
