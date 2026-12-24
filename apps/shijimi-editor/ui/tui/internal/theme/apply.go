package theme

import (
	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// Apply makes t the active theme: it rewrites the palette variables,
// rebuilds precomputed styles, and invalidates color caches.
func Apply(t *core.Theme) {
	core.ActivateTheme(t)

	CEditorBg, CEditorFg, CSideBg, CSideFg = t.EditorBg, t.EditorFg, t.SideBg, t.SideFg
	CTabBarBg, CTabInact, CTabInactFg = t.TabBarBg, t.TabInact, t.TabInactFg
	CAccent, CLineNo, CLineNoCur, CCurLine = t.Accent, t.LineNo, t.LineNoCur, t.CurLine
	CSelection, CMatch, CBorder = t.Selection, t.Match, t.Border
	if CIndentGuide = t.IndentGuide; CIndentGuide == "" {
		CIndentGuide = t.LineNo
	}
	if CIndentGuideCur = t.IndentGuideCur; CIndentGuideCur == "" {
		CIndentGuideCur = t.LineNo
	}
	CPaletteBg, CListSel, CListSelUnf = t.PaletteBg, t.ListSel, t.ListSelUnf
	CDirty, CError = t.Dirty, t.Error

	CAddBg, CDelBg, CAddSign, CDelSign = t.AddBg, t.DelBg, t.AddSign, t.DelSign
	CHunkFg, CHunkBg, CNoteBg = t.HunkFg, t.HunkBg, t.NoteBg
	CAddWordBg, CDelWordBg, CModSign, CBarView = t.AddWordBg, t.DelWordBg, t.ModSign, t.BarView

	CHoverBg, CHoverFg, CHoverBorder = t.PaletteBg, t.EditorFg, t.Accent
	CHoverRule = t.HoverRule
	CPoint, CPointBg = t.Point, t.PointBg
	CMark, CMarkBg = t.Mark, t.MarkBg

	ModeStyles = map[core.EditMode]lipgloss.Style{
		core.ModeNormal: BgFg(t.ModeNormal, t.CursorFg).Bold(true),
		core.ModeInsert: BgFg(t.ModeInsert, t.CursorFg).Bold(true),
		core.ModeSelect: BgFg(t.ModeSelect, t.CursorFg).Bold(true),
	}

	cellStyles = map[CellStyle]lipgloss.Style{}
	rebuildStyles(t)
}

// init makes the default theme the active one before any config is read.
func init() { Apply(core.DefaultTheme()) }
