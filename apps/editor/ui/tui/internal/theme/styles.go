package theme

import (
	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// BgFg is a style with the background bg and the foreground fg.
func BgFg(bg, fg string) lipgloss.Style {
	return lipgloss.NewStyle().Background(lipgloss.Color(bg)).Foreground(lipgloss.Color(fg))
}

var (
	StSide, StSideDir, StSideTitle, StSideActive, StSideSel, StSideSelFocus, StSeparator lipgloss.Style
	StSeparatorLit, StPanelBordLit, StSideTitleLit                                       lipgloss.Style
	StTabBar, StTabActive, StTabInactive, StTabDirty                                     lipgloss.Style
	StLineNo, StLineNoCur, StEmpty, StWelcome, StWelcomeH, StFind, StFindLabel           lipgloss.Style
	StPanelTitle, StPanelTab, StPanel, StPanelDim, StPanelCmd, StPanelBord               lipgloss.Style
	StStatus, StStatusError                                                              lipgloss.Style
	StPalette, StPaletteSel, StPaletteDim, StPaletteHi, StPaletteHiS, StPaletteBox       lipgloss.Style
)

// ModeStyles are the styles of the mode badge on the status line, one for each mode.
var ModeStyles map[core.EditMode]lipgloss.Style

// rebuildStyles recreates every precomputed style from the current colors.
func rebuildStyles(t *core.Theme) {
	StSide = BgFg(CSideBg, CSideFg)
	StSideDir = BgFg(CSideBg, CSideFg).Bold(true)
	StSideTitle = BgFg(CSideBg, t.SideTitle).Bold(true)
	StSideActive = BgFg(CSideBg, t.Strong)
	StSideSel = BgFg(CListSelUnf, t.Strong)
	StSideSelFocus = BgFg(CListSel, t.Strong)
	StSeparator = BgFg(CSideBg, CBorder)
	StSeparatorLit = BgFg(CSideBg, CAccent).Bold(true)
	StSideTitleLit = BgFg(CAccent, t.AccentFg).Bold(true)

	StTabBar = BgFg(CTabBarBg, CTabInactFg)
	StTabActive = BgFg(CEditorBg, t.Strong)
	StTabInactive = BgFg(CTabInact, CTabInactFg)
	StTabDirty = BgFg(CEditorBg, CDirty)

	StLineNo = BgFg(CEditorBg, CLineNo)
	StLineNoCur = BgFg(CCurLine, CLineNoCur)
	StEmpty = BgFg(CEditorBg, CEditorFg)
	StWelcome = BgFg(CEditorBg, t.Dim)
	StWelcomeH = BgFg(CEditorBg, t.Heading).Bold(true)

	StFind = BgFg(CPaletteBg, CEditorFg)
	StFindLabel = BgFg(CPaletteBg, t.Heading)

	StPanelTitle = BgFg(CEditorBg, t.PanelTitle).Bold(true)
	StPanelTab = BgFg(CEditorBg, t.PanelTitle).Underline(true)
	StPanel = BgFg(CEditorBg, CEditorFg)
	StPanelDim = BgFg(CEditorBg, CLineNo)
	StPanelCmd = BgFg(CEditorBg, t.PanelCmd)
	StPanelBord = BgFg(CEditorBg, CBorder)
	StPanelBordLit = BgFg(CEditorBg, CAccent).Bold(true)

	StStatus = BgFg(CAccent, t.AccentFg)
	StStatusError = BgFg(t.StatusErrBg, t.AccentFg)

	StPalette = BgFg(CPaletteBg, CEditorFg)
	StPaletteSel = BgFg(CListSel, t.Strong)
	StPaletteDim = BgFg(CPaletteBg, CLineNo)
	StPaletteHi = BgFg(CPaletteBg, t.PaletteHi).Bold(true)
	StPaletteHiS = BgFg(CListSel, t.PaletteHi).Bold(true)
	StPaletteBox = BgFg(CPaletteBg, CAccent)
}
