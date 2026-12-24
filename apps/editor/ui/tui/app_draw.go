package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

func (a *App) renderFind(w int) string {
	return draw.Find(*a.core.Find.State(), draw.ViewField(&a.core.Find.Input, draw.InputStyleOn(theme.CPaletteBg)), w)
}

// editW is the width of the text of the editor: the editor area without the
// scroll bar in its last column (the diff view has its change bar there too).
// Zero while the Markdown preview fills the area.
func (a *App) editW(t *core.Tab, l layout) int {
	if a.core.DiffFileOf(t) != nil {
		return a.dvGeom(l).RightW
	}
	return max(0, a.editAreaW(t, l)-1)
}

// editAreaW is the width of the editor with its scroll bar, narrower while the
// Markdown preview is open and zero while the preview fills the area.
func (a *App) editAreaW(t *core.Tab, l layout) int {
	if !t.IsText() {
		return l.rightW
	}
	if a.core.DiffFileOf(t) != nil {
		return a.dvGeom(l).RightW
	}
	switch t.Md.Mode {
	case core.PreviewSplit:
		return a.editorWidth(l.rightW)
	case core.PreviewFull:
		return 0
	case core.PreviewOff:
		// handled after the switch
	}
	return l.rightW
}

// previewAreaW is the width of t's Markdown preview including its scroll bar:
// all of the area for a full preview, what the editor leaves beside it
// otherwise, and 0 when none is shown (off, or the diff view in its place).
func (a *App) previewAreaW(t *core.Tab, l layout) int {
	if t.Md.Mode == core.PreviewOff || a.core.DiffFileOf(t) != nil {
		return 0
	}
	if t.Md.Mode == core.PreviewFull {
		return l.rightW
	}
	return l.rightW - a.editAreaW(t, l) - 1
}

// previewW is the width available for Markdown text and images, without the
// scroll bar in the last column.
func (a *App) previewW(t *core.Tab, l layout) int {
	return max(0, a.previewAreaW(t, l)-1)
}

// room is the room layout l has for the parts of the screen.
func (a *App) room(l layout) core.Room {
	other := core.PaneRoom{Cols: 0, Rows: 0, PreviewCols: 0, Diff: core.DiffGeom{Top: 0, H: 0, LeftW: 0, RightX: 0, RightW: 0, BarX: 0}}
	if l.split {
		other = a.paneRoom(a.core.OtherTab(), l.otherLayout())
	}
	return core.Room{Main: a.paneRoom(a.core.Cur(), l), Other: other, Split: l.split, SideRows: l.bodyH}
}

// paneRoom is the room layout l has for t in its focused pane.
func (a *App) paneRoom(t *core.Tab, l layout) core.PaneRoom {
	cols, preview := l.rightW, 0
	if t.IsText() {
		cols, preview = a.editW(t, l), a.previewW(t, l)
	}
	return core.PaneRoom{Cols: cols, Rows: l.editH, PreviewCols: preview, Diff: a.dvGeom(l)}
}

// drawPane draws v, what the pane of t shows, in the pane layout l gives the
// focus to: the title row, the find bar when it is open (only the pane with
// the focus, current, has it), and the body.
func (a *App) drawPane(t *core.Tab, v core.View, l layout, current bool) []string {
	rows := make([]string, 0, l.editH+2)
	rows = append(rows, draw.Bar(headOf(v), l.rightW))
	if a.core.Find.Open {
		if current {
			rows = append(rows, a.renderFind(l.rightW))
		} else {
			rows = append(rows, theme.StTabBar.Render(strings.Repeat(" ", l.rightW)))
		}
	}
	return append(rows, a.drawBody(t, v, l, l.rightW)...)
}

// headOf is the bar above v.
func headOf(v core.View) core.Bar {
	switch v := v.(type) {
	case core.Text:
		return v.Head
	case core.Tree:
		return v.Head
	case core.Split:
		return v.Head
	}
	return core.NoBar()
}

// drawBody draws v, a part of what the pane of t shows, w cells wide and as
// high as the text of a pane in layout l, without the bar above it.
func (a *App) drawBody(t *core.Tab, v core.View, l layout, w int) []string {
	switch v := v.(type) {
	case core.Split:
		firstW, sep := 0, ""
		switch v.Border {
		case core.BorderPreview:
			firstW, sep = a.editAreaW(t, l), a.separator(l, core.ResizePreview)
		case core.BorderDiff:
			firstW, sep = a.dvGeom(l).LeftW, a.separator(l, core.ResizeDiff)
		case core.BorderSide, core.BorderTree, core.BorderPanes:
			// not in a pane
		}
		out, end := a.drawBody(t, v.First, l, firstW), l.editH
		if diff, ok := v.First.(core.Text); ok && v.Border == core.BorderDiff {
			end = len(diff.Lines) // there is nothing to tell apart below the diff
		}
		for i, r := range a.drawBody(t, v.Second, l, w-firstW-1) {
			if i >= end {
				sep = theme.StEmpty.Render(" ")
			}
			out[i] += sep + r
		}
		return out
	case core.Tree:
		return draw.Tree(v, w, l.editH, false)
	case core.Text:
		rows := draw.Text(v, w, l.editH, a.imageOf(t))
		if v.Edit == nil && t.IsText() {
			a.markPreview(t, v, rows, w)
		}
		return rows
	}
	return nil
}

// drawSide draws v, the side bar, in layout l.
func (a *App) drawSide(v core.View, l layout) []string {
	h, below := a.core.ExplorerH(), l.bodyH-a.core.ExplorerH()
	switch v := v.(type) {
	case core.Tree: // the file tree, or the list of changes in its place
		return draw.Tree(v, l.sideW, max(h, below), h == 0 && a.borderLit(l, core.ResizeExplorer))
	case core.Split:
		files, _ := v.First.(core.Tree)
		changes, _ := v.Second.(core.Tree)
		return append(draw.Tree(files, l.sideW, h, false), draw.Tree(changes, l.sideW, below, a.borderLit(l, core.ResizeExplorer))...)
	case core.Text:
		// the side bar has trees only
	}
	return nil
}

// renderFrame draws the frame and returns, with it, where the terminal cursor
// goes (nil when it is hidden). The cursor is a result of drawing, not state
// kept on App.
func (a *App) renderFrame() (string, *tea.Cursor) {
	if a.w <= 0 || a.h <= 0 {
		return "", nil
	}
	if a.w < 30 || a.h < 8 {
		return i18n.T("app.toosmall"), nil
	}
	l := a.layout()

	screen := a.core.Screen(a.room(l))

	right := make([]string, 0, l.bodyH)
	if v, ok := screen.Main.(core.Split); ok && v.Border == core.BorderPanes {
		l1, l2, t1, t2 := l, l.otherLayout(), a.core.Cur(), a.core.OtherTab()
		if v.Active == 1 {
			l1, l2, t1, t2 = l2, l1, t2, t1
		}
		first, second := a.drawPane(t1, v.First, l1, v.Active == 0), a.drawPane(t2, v.Second, l2, v.Active == 1)
		right = append(right, draw.JoinPanes(first, second, l1.rightW, l2.rightW)...)
	} else {
		right = append(right, a.drawPane(a.core.Cur(), screen.Main, l, true)...)
	}
	if a.areas.showTerm {
		panel := a.term.Render(l.fullW, l.panelH, a.core.FocusIn(core.FocusTerminal))
		if len(panel) > 0 && a.borderLit(l, core.ResizeTerm) {
			panel[0] = theme.StPanelBordLit.Render(strings.Repeat("─", l.fullW))
		}
		right = append(right, panel...)
	}

	rows := make([]string, l.bodyH)
	side := a.drawSide(screen.Side, l)
	sideSep := a.separator(l, core.ResizeSide)
	for i := range rows {
		var sb strings.Builder
		if screen.Side != nil {
			sb.WriteString(side[i])
			sb.WriteString(sideSep)
		}
		if i < len(right) {
			sb.WriteString(right[i])
		}
		rows[i] = sb.String()
	}
	head := make([]string, 0, len(screen.Head)+len(rows)+len(screen.Foot))
	for _, b := range screen.Head {
		head = append(head, draw.Bar(b, a.w))
	}
	rows = append(head, rows...)
	status := screen.Foot[len(screen.Foot)-1] // under the popups
	for _, b := range screen.Foot[:len(screen.Foot)-1] {
		rows = append(rows, draw.Bar(b, a.w))
	}

	// the bubble of an agent's pointing, under the lines it points at
	if box, x, y, ok := a.pointBox(l); ok {
		rows = core.OverlayCells(rows, box, x, y)
	}

	// popups anchored at the cursor
	if t := a.core.CurText(); t != nil && !a.core.FullPreview(t) && (a.core.Completing() || a.core.LspUI.Hover.Open()) {
		cx, cy := a.popupAnchor(t, l)
		var box []string
		if a.core.Completing() {
			box = draw.Completion(a.core.LspUI.Comp.Overlay(max(3, l.editH/2)))
			x, y := draw.PopupPos(l.editArea(), a.w, cx, cy, box)
			rows = core.OverlayCells(rows, box, x, y)
		} else if x, y, ok := a.hoverPos(l); ok {
			rows = core.OverlayCells(rows, a.hoverBox(l), x, y)
		}
	}

	if st := a.core.SignatureTab(); st != nil {
		if cx, cy := a.cursorScreen(st, l); a.cursorShown(st, l, cx, cy) {
			box := draw.Signature(a.core.LspUI.Sig.Overlay(), max(10, a.w-l.rightX))
			x, y := draw.SignaturePos(l.editArea(), a.w, cx, cy, box)
			rows = core.OverlayCells(rows, box, x, y)
		}
	}

	if a.core.CardOpen() {
		if box, x, y := a.cardBox(l); box != nil {
			rows = core.OverlayCells(rows, box, x, y)
		}
	}
	if a.core.Composing() {
		box, x, y := a.composerBox(l)
		rows = core.OverlayCells(rows, box, x, y)
	}

	rows = a.renderSpaceMenu(rows, l)

	if a.core.Pal.Open {
		pw := a.core.PaletteWidth()
		box := draw.Palette(a.core.Pal.Overlay(), &a.core.Pal.Input, pw)
		rows = core.OverlayCells(rows, box, (a.w-pw)/2, 1)
	}

	if a.core.Search.Open {
		g := a.core.SearchGeom()
		rows = core.OverlayCells(rows, draw.Search(a.core.Search, a.core.SearchKeys(), g, a.core.Rel), g.X, g.Y)
	}

	if a.core.Agent.Context != nil {
		rows = draw.Context(rows, a.core.Agent.Context, a.core.ScreenW(), a.core.ScreenH())
	}
	if a.core.Proposals.Len() > 0 {
		p, w := a.core.Proposals.First(), core.ProposalWidth(a.w)
		box := draw.Proposal(p, a.core.Rel(p.Path), a.core.Proposals.Len(), w, a.core.ProposalH())
		rows = core.OverlayCells(rows, box, (a.w-w)/2, 1)
	}
	rows = a.renderKeyHelp(rows, l)

	if a.core.Trust.Ask != nil {
		tw := min(72, a.w)
		box := draw.Trust(a.core.TrustOverlay(), tw, len(rows))
		rows = core.OverlayCells(rows, box, (a.w-tw)/2, max(0, min(3, len(rows)-len(box))))
	}

	if a.toast.on && len(rows) >= 3 { // above the status line, in the middle
		box := draw.CopiedToast()
		rows = core.OverlayCells(rows, box, max(0, (a.w-ansi.StringWidth(box[1]))/2), len(rows)-len(box))
	}

	if a.core.Cmd.Open {
		rows = append(rows, draw.Cmdline(*a.core.Cmd.State(), draw.ViewField(a.core.Cmd.Field(), draw.InputStyleOn(theme.CEditorBg)), a.core.ScreenW()))
	} else {
		rows = append(rows, draw.Bar(status, a.w))
	}

	return strings.Join(rows, "\n"), a.caretCursor(l)
}

// hoverPos is the screen position of the hover popup's top-left corner.
func (a *App) hoverPos(l layout) (x, y int, ok bool) {
	t := a.core.CurText()
	if t == nil || a.core.FullPreview(t) {
		return 0, 0, false
	}
	if a.core.LspUI.Hover.Zoomed() { // the zoomed popup stands in the middle of the editor
		x, y = draw.Centered(l.editArea(), a.hoverBox(l))
		return x, y, true
	}
	cx, cy := a.popupAnchor(t, l)
	x, y = draw.PopupPos(l.editArea(), a.w, cx, cy, a.hoverBox(l))
	return x, y, true
}

// hoverView lays out the current hover text for layout l. The box height is
// capped to the larger free side of the cursor so it never overflows.
func (a *App) hoverView(l layout) core.HoverView {
	normalW := min(80, l.rightW-2)
	if a.core.LspUI.Hover.Zoomed() { // about two thirds of the editor whatever the text is, and never narrower than the popup was
		return a.hview.get(a.core.LspUI.Hover.Text, a.core.LspUI.Hover.Diagnostics(), max(l.rightW*2/3, normalW, 20), max(l.editH*2/3, 8), true)
	}
	h := l.editH * 2 / 3
	if t := a.core.CurText(); t != nil {
		_, cy := a.popupAnchor(t, l)
		below := l.editY + l.editH - (cy + 1)
		above := cy - l.editY
		h = min(h, max(below, above))
	}
	return a.hview.get(a.core.LspUI.Hover.Text, a.core.LspUI.Hover.Diagnostics(), normalW, max(h, 6), false)
}

// hoverViewCache keeps the last laid-out hover popup. Laying out is slow for
// a long hover (gopls sends hundreds of lines for a large struct, each one
// highlighted and wrapped), and a frame and every mouse event lay the popup
// out several times, so a long hover made the editor lag. The code's styles
// come from the theme, so a new theme lays it out again.
type hoverViewCache struct {
	text       string
	diags      []core.HoverDiag
	boxW, boxH int
	fill       bool
	gen        int // core.ThemeGen it was laid out with
	v          core.HoverView
	ok         bool
}

func (c *hoverViewCache) get(text string, diags []core.HoverDiag, boxW, boxH int, fill bool) core.HoverView {
	if !c.ok || c.text != text || !slices.Equal(c.diags, diags) || c.boxW != boxW || c.boxH != boxH || c.fill != fill || c.gen != core.ThemeGen() {
		*c = hoverViewCache{text: text, diags: diags, boxW: boxW, boxH: boxH, fill: fill, gen: core.ThemeGen(), v: core.NewHoverView(text, diags, boxW, boxH, fill), ok: true}
	}
	return c.v
}

// hoverOverlay is the open hover popup as a core.HoverOverlay, hanging from the
// character it describes: the pointer's for a hover it triggered, the cursor's
// otherwise. Drawing it as cells is draw.Hover's work.
func (a *App) hoverOverlay(l layout) core.HoverOverlay {
	ov := a.hoverView(l).Overlay(a.core.LspUI.Hover.Scroll, a.core.LspUI.Hover.Focus(), a.core.LspUI.Hover.Copied())
	if t := a.core.CurText(); t != nil {
		ov.Pane = t.Path()
		at := a.core.LspUI.Anchor(t.Buf)
		ov.At = &at
	}
	return ov
}

// hoverBox is the hover popup as a box of cells.
func (a *App) hoverBox(l layout) []string {
	return draw.Hover(a.hoverOverlay(l), a.hoverSelCols(a.hoverView(l)), a.core.Cfg.Editor.FileIcons)
}

// fit brings the state that depends on the window size and on what is open
// up to date for the frame about to be drawn: the scroll that follows the
// cursor, the palette's filtered list, the widths of the inputs, the diff
// views and Markdown previews of the panes, the review card's scroll and the
// images sent to the terminal. It runs before renderFrame, which only reads
// the state.
func (a *App) fit() {
	if !a.core.LspUI.Hover.Open() && !a.hsel.dragging {
		a.hsel = hoverSel{
			text:     "",
			dragging: false,
			on:       false,
			a:        core.HoverPt{Row: 0, Col: 0},
			b:        core.HoverPt{Row: 0, Col: 0},
		} // a popup that opens again starts without the old selection
	}
	// Key releases let Ctrl+D / Ctrl+U scroll only while held. Some terminals
	// (herdr 0.9.5) then drop text committed by an IME, so they are asked
	// for only where those keys scroll. The request is frozen once quitting
	// (see exit).
	if !a.quitting {
		a.askReleases = a.core.WantKeyReleases()
	}
	if a.w < 30 || a.h < 8 {
		return
	}
	l := a.layout()
	if a.core.LspUI.Hover.Open() {
		v := a.hoverView(l)
		if a.core.LspUI.Hover.TakeFollow() { // Tab moved to a section: bring its heading into view
			if r := v.SectionRow(a.core.LspUI.Hover.Focus()); r < a.core.LspUI.Hover.Scroll || r >= a.core.LspUI.Hover.Scroll+v.Height {
				a.core.LspUI.Hover.SetTop(r)
			}
		}
		a.core.LspUI.Hover.SetTop(core.Clamp(a.core.LspUI.Hover.Scroll, 0, v.MaxScroll())) // ScrollHover does not know the popup's size
	}
	// The panes: a tab's diff view and Markdown preview are made here, and
	// the scroll of a pane that is not being edited follows its cursor in the
	// width it has now.
	for _, p := range a.framePanes(l) {
		if p.t == nil || p.t.Kind() == core.TabImage {
			continue
		}
		if p.t.Kind() == core.TabText {
			a.core.DiffFor(p.t)
			if pw := a.previewW(p.t, p.l); pw > 0 {
				a.core.FitPreview(p.t, pw)
			}
		}
		if !p.focused && !a.core.FullPreview(p.t) {
			core.EnsureCursorVisible(p.t.Buf, a.editW(p.t, p.l), p.l.editH) // the width changed under it
		}
	}
	if t := a.core.CurText(); t != nil {
		a.core.FitCursor(t, a.editW(t, l), l.editH)
	}
	a.core.FitPalette()
	a.core.FitSearch()
	a.core.FitContext(a.h)
	if a.areas.showTerm {
		a.term.Fit(l.fullW, l.panelH)
	}
	a.core.Find.Fit(draw.FindInputCells(l.rightW))
	a.core.Cmd.Fit(a.w)
	if a.core.SideVisible() {
		a.core.FitSide(l.bodyH)
	}
	a.core.FitProposals()
	a.fitCard(l)
	a.fitComposer(l)
	a.fitPaneImages(l)
}

// framePane is a pane of the editor in the frame: its tab, its layout and
// whether it is the focused one with the keys.
type framePane struct {
	t       *core.Tab
	l       layout
	focused bool
}

// framePanes is the panes renderFrame draws in layout l: the focused one,
// and the other one while the editor is split.
func (a *App) framePanes(l layout) []framePane {
	panes := []framePane{{t: a.core.Cur(), l: l, focused: a.core.FocusIn(core.FocusEditor)}}
	if l.split {
		panes = append(panes, framePane{t: a.core.OtherTab(), l: l.otherLayout(), focused: false})
	}
	return panes
}

// fitPaneImages sends the images the panes are about to show to the
// terminal: an image tab's, and those of a Markdown preview in view. It runs
// after the scroll is fitted, which the part of the preview in view follows.
func (a *App) fitPaneImages(l layout) {
	for _, p := range a.framePanes(l) {
		switch {
		case p.t == nil:
		case p.t.Kind() == core.TabImage:
			a.sendImagePane(p.t, p.l.rightW, p.l.editH)
		case p.t.Kind() == core.TabText:
			if pw := a.previewW(p.t, p.l); pw > 0 {
				a.sendMdImages(a.core.BuildPreviewPane(p.t, pw, p.l.editH).Preview.Images, pw)
			}
		}
	}
}

// popupAnchor is the cell a popup hangs from: the pointer for a hover it
// triggered, the cursor otherwise.
func (a *App) popupAnchor(t *core.Tab, l layout) (x, y int) {
	return a.posScreen(t, l, a.core.LspUI.Anchor(t.Buf))
}
