package theme

import (
	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// BgFg is a style with the background bg and the foreground fg.
func BgFg(bg, fg string) lipgloss.Style {
	return lipgloss.NewStyle().Background(lipgloss.Color(bg)).Foreground(lipgloss.Color(fg))
}

var (
	StSide, StSeparator, StSeparatorLit, StPanelBordLit, StTabBar, StLineNo    lipgloss.Style
	StEmpty, StFind, StFindLabel, StPanelTitle, StPanelTab, StPanel            lipgloss.Style
	StPanelDim, StPanelCmd, StPanelBord, StPalette, StPaletteSel, StPaletteDim lipgloss.Style
	StPaletteHi, StPaletteHiS, StPaletteBox                                    lipgloss.Style
)

// rebuildStyles recreates every precomputed style from the current colors.
func rebuildStyles(t *core.Theme) {
	StSide = BgFg(CSideBg, CSideFg)
	StSeparator = BgFg(CSideBg, CBorder)
	StSeparatorLit = BgFg(CSideBg, CAccent).Bold(true)

	StTabBar = BgFg(CTabBarBg, CTabInactFg)

	StLineNo = BgFg(CEditorBg, CLineNo)
	StEmpty = BgFg(CEditorBg, CEditorFg)

	StFind = BgFg(CPaletteBg, CEditorFg)
	StFindLabel = BgFg(CPaletteBg, t.Heading)

	StPanelTitle = BgFg(CEditorBg, t.PanelTitle).Bold(true)
	StPanelTab = BgFg(CEditorBg, t.PanelTitle).Underline(true)
	StPanel = BgFg(CEditorBg, CEditorFg)
	StPanelDim = BgFg(CEditorBg, CLineNo)
	StPanelCmd = BgFg(CEditorBg, t.PanelCmd)
	StPanelBord = BgFg(CEditorBg, CBorder)
	StPanelBordLit = BgFg(CEditorBg, CAccent).Bold(true)

	StPalette = BgFg(CPaletteBg, CEditorFg)
	StPaletteSel = BgFg(CListSel, t.Strong)
	StPaletteDim = BgFg(CPaletteBg, CLineNo)
	StPaletteHi = BgFg(CPaletteBg, t.PaletteHi).Bold(true)
	StPaletteHiS = BgFg(CListSel, t.PaletteHi).Bold(true)
	StPaletteBox = BgFg(CPaletteBg, CAccent)
}
