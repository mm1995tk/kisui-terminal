package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

// renderTitle is the line above the editor: the path of the file being
// edited (● when it is unsaved). Open files are listed with "Space b b".
func (a *App) renderTitle(t *core.Tab, w int, focused bool) string {
	return drawTitle(a.TitleOf(t), w, focused, a.Cfg.Editor.FileIcons)
}

// findInputCells is the width of the find bar between its label and hint.
func findInputCells(w int) int {
	return w - lipgloss.Width(stFindLabel.Render(tr(core.FindLabel()))) - lipgloss.Width(stFind.Render(i18n.T("app.findhint")))
}

func (a *App) renderFind(w int) string {
	return drawFind(*a.FindState(), viewField(a.FindField(), inputStyleOn(cPaletteBg)), w)
}

var modeStyles map[core.EditMode]lipgloss.Style

func (a *App) renderStatus() string { return drawStatus(a.StatusOf(), a.ConfirmOverlay(), a.w) }

// editW is the width of the text of the editor: the editor area without the
// scroll bar in its last column (the diff view has its change bar there too).
// Zero while the Markdown preview fills the area.
func (a *App) editW(t *core.Tab, l layout) int {
	if a.DiffFile(t) != nil {
		return a.dvGeom(l).RightW
	}
	return max(0, a.editAreaW(t, l)-1)
}

// editAreaW is the width of the editor with its scroll bar, narrower while the
// Markdown preview is open and zero while the preview fills the area.
func (a *App) editAreaW(t *core.Tab, l layout) int {
	if a.DiffFile(t) != nil {
		return a.dvGeom(l).RightW
	}
	switch t.Preview {
	case core.PreviewSplit:
		return a.editorWidth(l.rightW)
	case core.PreviewFull:
		return 0
	}
	return l.rightW
}

// previewAreaW is the width of t's Markdown preview including its scroll bar:
// all of the area for a full preview, what the editor leaves beside it
// otherwise, and 0 when none is shown (off, or the diff view in its place).
func (a *App) previewAreaW(t *core.Tab, l layout) int {
	if t.Preview == core.PreviewOff || a.DiffFile(t) != nil {
		return 0
	}
	if t.Preview == core.PreviewFull {
		return l.rightW
	}
	return l.rightW - a.editAreaW(t, l) - 1
}

// previewW is the width available for Markdown text and images, without the
// scroll bar in the last column.
func (a *App) previewW(t *core.Tab, l layout) int {
	return max(0, a.previewAreaW(t, l)-1)
}

func (a *App) renderText(t *core.Tab, l layout, focused bool) []string {
	if t.Preview == core.PreviewFull {
		return a.previewLines(t, a.previewAreaW(t, l), l.editH)
	}
	ew := a.editW(t, l)
	edit := renderEditor(t, ew, l.editH, a.EditorOpts(t, focused))
	if ew < a.editAreaW(t, l) { // the scroll bar in the last column
		total, top := a.TextBarRows(t) // with the note rows of the marks
		bar := scrollBar(total, top, l.editH, nil)
		for i := range edit {
			edit[i] += bar[i]
		}
	}
	if t.Preview == core.PreviewOff {
		return edit
	}
	prev := a.previewLines(t, a.previewAreaW(t, l), l.editH)
	sep := a.separator(l, core.ResizePreview)
	for i := range edit {
		edit[i] += sep + prev[i]
	}
	return edit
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

	right := make([]string, 0, l.bodyH)
	editorFocused := a.FocusIn(core.FocusEditor)
	mine := a.renderPane(a.Cur(), l, true, editorFocused)
	if l.split {
		theirs := a.renderPane(a.OtherTab(), l.otherLayout(), false, false)
		if a.FocusedFirst() {
			right = append(right, joinPanes(mine, theirs, l.rightW, l.otherW)...)
		} else {
			right = append(right, joinPanes(theirs, mine, l.otherW, l.rightW)...)
		}
	} else {
		right = append(right, mine...)
	}
	t := a.Cur()
	if a.showTerm {
		panel := a.term.render(l.fullW, l.panelH, a.FocusIn(core.FocusTerminal))
		if len(panel) > 0 && a.borderLit(l, core.ResizeTerm) {
			panel[0] = stPanelBordLit.Render(strings.Repeat("─", l.fullW))
		}
		right = append(right, panel...)
	}

	rows := make([]string, l.bodyH)
	var side []string
	activePath := ""
	if t != nil {
		activePath = t.Path()
	}
	if a.SideVisible() {
		if !a.TreeHidden() {
			side = drawExplorer(a.Explorer, activePath, l.sideW, a.ExplorerH(), a.FocusIn(core.FocusExplorer))
		}
		if a.ChangesListShown() {
			side = append(side, drawChanges(a.ChangesOf(l.bodyH-a.ExplorerH()), l.sideW, l.bodyH-a.ExplorerH(), a.FocusIn(core.FocusChanges), a.borderLit(l, core.ResizeExplorer))...)
		}
	}
	var agent []string
	if l.agentW > 0 {
		focused := a.FocusIn(core.FocusAgent)
		agent = drawAgent(a.AgentPanelOf(l.agentW, l.bodyH, focused), l.agentW, l.bodyH, focused)
	}
	sideSep, agentSep := a.separator(l, core.ResizeSide), a.separator(l, core.ResizeAgent)
	for i := range rows {
		var sb strings.Builder
		if a.SideVisible() {
			sb.WriteString(side[i])
			sb.WriteString(sideSep)
		}
		if i < len(right) {
			sb.WriteString(right[i])
		}
		if agent != nil {
			if i < len(right) {
				if rw := ansi.StringWidth(right[i]); rw < l.fullW {
					sb.WriteString(stEmpty.Render(strings.Repeat(" ", l.fullW-rw)))
				}
			} else {
				sb.WriteString(stEmpty.Render(strings.Repeat(" ", l.fullW)))
			}
			sb.WriteString(agentSep)
			sb.WriteString(agent[i])
		}
		rows[i] = sb.String()
	}
	if a.DiffMode() {
		branch, pr, right := a.CompareBase()
		if _, _, note := a.DriftSides(); !note.IsZero() {
			rows = append([]string{drawDriftBand(core.Visible(tr(note)), a.w)}, rows...)
		}
		rows = append([]string{drawCompareBar(branch, pr, right, a.w)}, rows...)
		rows = append(rows, drawDiffHelp(tr(a.DiffHelp()), a.w))
	}

	// the bubble of an agent's pointing, under the lines it points at
	if box, x, y, ok := a.pointBox(l); ok {
		rows = core.Overlay(rows, box, x, y)
	}

	// popups anchored at the cursor
	if t := a.CurText(); t != nil && !a.FullPreview(t) && (a.Completing() || a.Hovering()) {
		cx, cy := a.popupAnchor(t, l)
		var box []string
		if a.Completing() {
			box = drawCompletion(a.CompletionOverlay(max(3, l.editH/2)))
			x, y := popupPos(l, a.w, cx, cy, box)
			rows = core.Overlay(rows, box, x, y)
		} else if x, y, ok := a.hoverPos(l); ok {
			rows = core.Overlay(rows, a.hoverBox(l), x, y)
		}
	}

	if st := a.SignatureTab(); st != nil {
		if cx, cy := a.cursorScreen(st, l); a.cursorShown(st, l, cx, cy) {
			box := drawSignature(a.SignatureOverlay(), max(10, a.w-l.rightX))
			x, y := signaturePos(l, a.w, cx, cy, box)
			rows = core.Overlay(rows, box, x, y)
		}
	}

	if a.CardOpen() {
		if box, x, y := a.cardBox(l); box != nil {
			rows = core.Overlay(rows, box, x, y)
		}
	}
	if a.Composing() {
		box, x, y := a.composerBox(l)
		rows = core.Overlay(rows, box, x, y)
	}

	rows = a.renderSpaceMenu(rows, l)

	if a.PaletteOpen() {
		pw := a.PaletteWidth()
		box := drawPalette(a.PaletteOverlay(), a.PaletteField(), pw)
		rows = core.Overlay(rows, box, (a.w-pw)/2, 1)
	}

	if a.SearchOpen() {
		g := a.SearchGeom()
		rows = core.Overlay(rows, drawSearch(a.SearchWindow(), a.SearchKeys(), g, a.Rel), g.X, g.Y)
	}

	if a.ContextOpen() {
		rows = drawContext(rows, a.ContextPreview(), a.ScreenW(), a.ScreenH())
	}
	if a.ProposalsOpen() {
		rows = a.renderProposal(rows)
	}
	rows = a.renderKeyHelp(rows, l)

	if a.TrustAsk != nil {
		tw := min(72, a.w)
		box := drawTrust(a.TrustOverlay(), tw, len(rows))
		rows = core.Overlay(rows, box, (a.w-tw)/2, max(0, min(3, len(rows)-len(box))))
	}

	if a.toast.on && len(rows) >= 3 { // above the status line, in the middle
		box := drawCopiedToast()
		rows = core.Overlay(rows, box, max(0, (a.w-ansi.StringWidth(box[1]))/2), len(rows)-len(box))
	}

	if a.CommandLineOpen() {
		rows = append(rows, drawCmdline(*a.CmdlineState(), viewField(a.CmdField(), inputStyleOn(cEditorBg)), a.ScreenW()))
	} else {
		rows = append(rows, a.renderStatus())
	}
	return strings.Join(rows, "\n"), a.caretCursor(l)
}

// popupPos places box below the cursor cell (cx, cy), or above it when there
// is no room below, clamped to the editor area of a screen w cells wide.
func popupPos(l layout, w, cx, cy int, box []string) (x, y int) {
	bw := 0
	for _, s := range box {
		bw = max(bw, ansi.StringWidth(s))
	}
	x = core.Clamp(cx, l.rightX, max(l.rightX, w-bw))
	y = cy + 1
	if y+len(box) > l.editY+l.editH && cy-len(box) >= l.editY {
		y = cy - len(box)
	}
	y = max(l.editY, min(y, l.editY+l.editH-len(box)))
	return x, y
}

// hoverPos is the screen position of the hover popup's top-left corner.
func (a *App) hoverPos(l layout) (x, y int, ok bool) {
	t := a.CurText()
	if t == nil || a.FullPreview(t) {
		return 0, 0, false
	}
	if a.HoverZoomed() { // the zoomed popup stands in the middle of the editor
		box := a.hoverBox(l)
		bw := 0
		for _, r := range box {
			bw = max(bw, ansi.StringWidth(r))
		}
		return l.rightX + max(0, (l.rightW-bw)/2), l.editY + max(0, (l.editH-len(box))/2), true
	}
	cx, cy := a.popupAnchor(t, l)
	x, y = popupPos(l, a.w, cx, cy, a.hoverBox(l))
	return x, y, true
}

// hoverView lays out the current hover text for layout l. The box height is
// capped to the larger free side of the cursor so it never overflows.
func (a *App) hoverView(l layout) core.HoverView {
	normalW := min(80, l.rightW-2)
	if a.HoverZoomed() { // about two thirds of the editor whatever the text is, and never narrower than the popup was
		return a.hview.get(a.HoverContent(), a.HoverDiagnostics(), max(l.rightW*2/3, normalW, 20), max(l.editH*2/3, 8), true)
	}
	h := l.editH * 2 / 3
	if t := a.CurText(); t != nil {
		_, cy := a.popupAnchor(t, l)
		below := l.editY + l.editH - (cy + 1)
		above := cy - l.editY
		h = min(h, max(below, above))
	}
	return a.hview.get(a.HoverContent(), a.HoverDiagnostics(), normalW, max(h, 6), false)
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
	if !c.ok || c.text != text || !slices.Equal(c.diags, diags) || c.boxW != boxW || c.boxH != boxH || c.fill != fill || c.gen != core.ThemeGen {
		*c = hoverViewCache{text: text, diags: diags, boxW: boxW, boxH: boxH, fill: fill, gen: core.ThemeGen, v: core.NewHoverView(text, diags, boxW, boxH, fill), ok: true}
	}
	return c.v
}

// hoverOverlay is the open hover popup as a screen.Overlay, hanging from the
// character it describes: the pointer's for a hover it triggered, the cursor's
// otherwise. Drawing it as cells is drawHover's work.
func (a *App) hoverOverlay(l layout) screen.Overlay {
	ov := a.hoverView(l).Overlay(a.HoverTop(), a.HoverFocus(), a.HoverCopied())
	if t := a.CurText(); t != nil {
		ov.Pane = t.Path()
		at := core.ToScreenPos(a.PopupAnchorPos(t))
		ov.At = &at
	}
	return ov
}

// hoverBox is the hover popup as a box of cells.
func (a *App) hoverBox(l layout) []string {
	return drawHover(a.hoverOverlay(l), a.hoverSelCols(a.hoverView(l)), a.Cfg.Editor.FileIcons)
}

// fit brings the state that depends on the window size and on what is open
// up to date for the frame about to be drawn: the scroll that follows the
// cursor, the palette's filtered list, the widths of the inputs, the diff
// views and Markdown previews of the panes, the review card's scroll and the
// images sent to the terminal. It runs before renderFrame, which only reads
// the state.
func (a *App) fit() {
	if !a.Hovering() && !a.hsel.dragging {
		a.hsel = hoverSel{} // a popup that opens again starts without the old selection
	}
	// Key releases let Ctrl+D / Ctrl+U scroll only while held. Some terminals
	// (herdr 0.9.5) then drop text committed by an IME, so they are asked
	// for only where those keys scroll. The request is frozen once quitting
	// (see exit).
	if !a.quitting {
		a.askReleases = a.WantKeyReleases()
	}
	if a.w < 30 || a.h < 8 {
		return
	}
	l := a.layout()
	if a.Hovering() {
		v := a.hoverView(l)
		if a.TakeHoverFollow() { // Tab moved to a section: bring its heading into view
			if r := v.SectionRow(a.HoverFocus()); r < a.HoverTop() || r >= a.HoverTop()+v.Height {
				a.SetHoverTop(r)
			}
		}
		a.SetHoverTop(core.Clamp(a.HoverTop(), 0, v.MaxScroll())) // ScrollHover does not know the popup's size
	}
	// The panes: a tab's diff view and Markdown preview are made here, and
	// the scroll of a pane that is not being edited follows its cursor in the
	// width it has now.
	for _, p := range a.framePanes(l) {
		if p.t == nil || p.t.Kind == core.TabImage {
			continue
		}
		if p.t.Kind == core.TabText {
			a.DiffFor(p.t)
			if pw := a.previewW(p.t, p.l); pw > 0 {
				a.FitPreview(p.t, pw)
			}
		}
		if !p.focused && !a.FullPreview(p.t) {
			core.EnsureCursorVisible(p.t.Buf, a.editW(p.t, p.l), p.l.editH) // the width changed under it
		}
	}
	if t := a.CurText(); t != nil {
		a.FitCursor(t, a.editW(t, l), l.editH)
	}
	a.FitPalette()
	a.FitContext(a.h)
	if a.showTerm {
		a.term.fit(l.fullW, l.panelH)
	}
	a.FitFields(findInputCells(l.rightW), a.w)
	if a.SideVisible() {
		a.FitSide(l.bodyH)
	}
	a.fitAgent(l)
	a.FitProposals()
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
	panes := []framePane{{a.Cur(), l, a.FocusIn(core.FocusEditor)}}
	if l.split {
		panes = append(panes, framePane{a.OtherTab(), l.otherLayout(), false})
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
		case p.t.Kind == core.TabImage:
			a.sendImagePane(p.t, p.l.rightW, p.l.editH)
		case p.t.Kind == core.TabText:
			if pw := a.previewW(p.t, p.l); pw > 0 {
				a.sendMdImages(a.BuildPreviewPane(p.t, pw, p.l.editH).Preview.Images, pw)
			}
		}
	}
}

// fitAgent fits the suggestion panel's state to the area it is drawn in.
func (a *App) fitAgent(l layout) {
	if l.agentW <= 0 {
		return
	}
	a.FitAgentPanel(l.agentW, l.bodyH)
}

// popupAnchor is the cell a popup hangs from: the pointer for a hover it
// triggered, the cursor otherwise.
func (a *App) popupAnchor(t *core.Tab, l layout) (x, y int) {
	return a.posScreen(t, l, a.PopupAnchorPos(t))
}

// renderPane draws one pane: title row, the find bar row when open (only the
// focused pane has the bar), and the body.
func (a *App) renderPane(t *core.Tab, l layout, current, focused bool) []string {
	rows := make([]string, 0, l.editH+2)
	var body []string
	if dv := a.DiffOf(t); dv != nil { // the header of the diff takes the place of the title row
		var header string
		header, body = a.renderDiffText(t, dv, l, focused)
		rows = append(rows, header)
	} else {
		rows = append(rows, a.renderTitle(t, l.rightW, current))
	}
	if a.FindShown() {
		if current {
			rows = append(rows, a.renderFind(l.rightW))
		} else {
			rows = append(rows, stTabBar.Render(strings.Repeat(" ", l.rightW)))
		}
	}
	switch {
	case body != nil:
		rows = append(rows, body...)
	case t == nil:
		rows = append(rows, renderWelcome(l.rightW, l.editH)...)
	case t.Kind == core.TabImage:
		rows = append(rows, a.imageLines(t, l.rightW, l.editH)...)
	default:
		rows = append(rows, a.renderText(t, l, focused)...)
	}
	return rows
}
