package theme

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"

// Palette は、style.Style（意味の名前）→ このテーマの色の対応を返す。
// Control と IndentGuide・IndentGuideCur は空のとき、代わりの色（Keyword と LineNo）を使う。
func (t *Theme) Palette() style.Palette {
	s := t.Syntax
	control := s.Control
	if control == "" {
		control = s.Keyword
	}
	guide := t.IndentGuide
	if guide == "" {
		guide = t.LineNo
	}
	guideCur := t.IndentGuideCur
	if guideCur == "" {
		guideCur = t.LineNo
	}
	return style.Palette{
		style.StyleSyntaxText: s.Text, style.StyleSyntaxComment: s.Comment,
		style.StyleSyntaxPreproc: s.Preproc, style.StyleSyntaxKeyword: s.Keyword,
		style.StyleSyntaxNamespace: s.Namespace, style.StyleSyntaxType: s.Type,
		style.StyleSyntaxName: s.Name, style.StyleSyntaxFunction: s.Function,
		style.StyleSyntaxConst: s.Const, style.StyleSyntaxString: s.String,
		style.StyleSyntaxEscape: s.Escape, style.StyleSyntaxNumber: s.Number,
		style.StyleSyntaxControl: control,

		style.StyleDiagError: t.DiagError, style.StyleDiagWarn: t.DiagWarn, style.StyleDiagInfo: t.DiagInfo,
		style.StyleDiagHint: t.DiagInfo,

		style.StyleEditorBg: t.EditorBg, style.StyleEditorFg: t.EditorFg,
		style.StyleLineNo: t.LineNo, style.StyleLineNoCur: t.LineNoCur,
		style.StyleCurLine: t.CurLine, style.StyleSelection: t.Selection, style.StyleMatch: t.Match, style.StyleMatchNow: t.MatchNow,
		style.StyleIndent: guide, style.StyleIndentCur: guideCur, style.StyleCursor: t.Cursor, style.StyleCursorFg: t.CursorFg,
		style.StyleBorder: t.Border, style.StyleAccent: t.Accent, style.StyleDirty: t.Dirty,
		style.StyleError: t.Error, style.StyleStrong: t.Strong, style.StyleDim: t.Dim,
		style.StyleHeading: t.Heading,
		style.StyleSideBg:  t.SideBg, style.StyleSideFg: t.SideFg, style.StyleSideTitle: t.SideTitle,
		style.StyleTabBarBg: t.TabBarBg, style.StyleTabInact: t.TabInact, style.StyleTabInactFg: t.TabInactFg,

		style.StylePaletteBg: t.PaletteBg, style.StylePaletteHi: t.PaletteHi,
		style.StyleListSel: t.ListSel, style.StyleListSelUnf: t.ListSelUnf, style.StyleListSubSel: t.SubSel,
		style.StylePanelTitle: t.PanelTitle, style.StylePanelCmd: t.PanelCmd,
		style.StyleStatusFg: t.AccentFg, style.StyleStatusErrBg: t.StatusErrBg,
		style.StyleModeNormal: t.ModeNormal, style.StyleModeInsert: t.ModeInsert, style.StyleModeSelect: t.ModeSelect,

		style.StyleGitAdded: t.GitAdded, style.StyleGitDeleted: t.GitDeleted, style.StyleGitRenamed: t.Renamed,

		style.StyleHoverCodeBg: t.HoverCodeBg, style.StyleHoverInline: t.HoverInline,
		style.StyleHoverHead: t.HoverHead, style.StyleHoverRule: t.HoverRule,

		// Markdown プレビューの色はテーマに依らず決まっている（今までと同じ色）
		style.StyleMdH1: "#4fc1ff", style.StyleMdH2: "#569cd6", style.StyleMdH3: "#9cdcfe",
		style.StyleMdCode: "#ce9178", style.StyleMdCodeBg: "#2d2d2d", style.StyleMdLink: "#4fc1ff",
		style.StyleMdImage: "#6e6e6e", style.StyleMdQuote: "#6a9955", style.StyleMdListMark: "#9cdcfe",

		style.StyleDiffAddBg: t.AddBg, style.StyleDiffDelBg: t.DelBg,
		style.StyleDiffAddSign: t.AddSign, style.StyleDiffDelSign: t.DelSign, style.StyleDiffModSign: t.ModSign,
		style.StyleDiffAddWordBg: t.AddWordBg, style.StyleDiffDelWordBg: t.DelWordBg,
		style.StyleDiffHunkFg: t.HunkFg, style.StyleDiffHunkBg: t.HunkBg, style.StyleDiffNoteBg: t.NoteBg,
		style.StyleDiffBarView: t.BarView,

		style.StylePoint: t.Point, style.StylePointBg: t.PointBg,
		style.StyleMark: t.Mark, style.StyleMarkBg: t.MarkBg,
	}
}
