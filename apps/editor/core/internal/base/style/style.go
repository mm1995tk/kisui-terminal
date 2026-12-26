// Package style は、画面の行がどう見えるかの共通の語彙を持つ：テーマの色の名前、同じスタイルの区間、行、行番号の横の印。
//
// 色は RGB ではなく名前（Style）で持ち、名前 → 色の対応は Palette が表す。描くのは UI。
package style

import "slices"

// Style はテーマ上の色の名前（意味）。RGB は持たない。
// 名前と色の対応は Palette で別に渡す。
type Style string

const (
	// 構文
	StyleSyntaxText      Style = "syntax.text"
	StyleSyntaxComment   Style = "syntax.comment"
	StyleSyntaxPreproc   Style = "syntax.preproc"
	StyleSyntaxKeyword   Style = "syntax.keyword"
	StyleSyntaxNamespace Style = "syntax.namespace"
	StyleSyntaxType      Style = "syntax.type"
	StyleSyntaxName      Style = "syntax.name"
	StyleSyntaxFunction  Style = "syntax.function"
	StyleSyntaxConst     Style = "syntax.const"
	StyleSyntaxString    Style = "syntax.string"
	StyleSyntaxEscape    Style = "syntax.escape"
	StyleSyntaxNumber    Style = "syntax.number"
	StyleSyntaxControl   Style = "syntax.control"

	// 診断
	StyleDiagError Style = "diag.error"
	StyleDiagWarn  Style = "diag.warn"
	StyleDiagInfo  Style = "diag.info"
	StyleDiagHint  Style = "diag.hint" // info と同じ色

	// エディタ
	StyleEditorBg   Style = "editor.bg"
	StyleEditorFg   Style = "editor.fg"
	StyleLineNo     Style = "lineno"
	StyleLineNoCur  Style = "lineno.current"
	StyleCurLine    Style = "curline"
	StyleSelection  Style = "selection"
	StyleMatch      Style = "match"     // 検索に合った所
	StyleMatchNow   Style = "match.now" // そのうち、今いる所
	StyleIndent     Style = "indent.guide"
	StyleIndentCur  Style = "indent.guide.cur"
	StyleCursor     Style = "cursor"
	StyleCursorFg   Style = "cursor.fg"
	StyleBorder     Style = "border"
	StyleAccent     Style = "accent"
	StyleDirty      Style = "dirty"
	StyleError      Style = "error"
	StyleStrong     Style = "strong"
	StyleDim        Style = "dim"
	StyleHeading    Style = "heading"
	StyleSideBg     Style = "side.bg"
	StyleSideFg     Style = "side.fg"
	StyleSideTitle  Style = "side.title"
	StyleTabBarBg   Style = "tab.bg"
	StyleTabInact   Style = "tab.inactive"
	StyleTabInactFg Style = "tab.inactive.fg"

	// 一覧・パレット・状態行
	StylePaletteBg   Style = "palette.bg"
	StylePaletteHi   Style = "palette.hi"
	StyleListSel     Style = "list.selected"
	StyleListSelUnf  Style = "list.selected.unfocused"
	StyleListSubSel  Style = "list.selected.sub"
	StylePanelTitle  Style = "panel.title"
	StylePanelCmd    Style = "panel.cmd"
	StyleStatusFg    Style = "status.fg"
	StyleStatusErrBg Style = "status.error.bg"
	StyleModeNormal  Style = "mode.normal"
	StyleModeInsert  Style = "mode.insert"
	StyleModeSelect  Style = "mode.select"

	// git
	StyleGitAdded   Style = "git.added"
	StyleGitDeleted Style = "git.deleted"
	StyleGitRenamed Style = "git.renamed"

	// ホバー
	StyleHoverCodeBg Style = "hover.code.bg"
	StyleHoverInline Style = "hover.inline"
	StyleHoverHead   Style = "hover.head"
	StyleHoverRule   Style = "hover.rule"

	// Markdown プレビュー
	StyleMdH1       Style = "md.h1"
	StyleMdH2       Style = "md.h2"
	StyleMdH3       Style = "md.h3" // 3 段目より下の見出しと、表の見出しの行
	StyleMdCode     Style = "md.code"
	StyleMdCodeBg   Style = "md.code.bg" // 行の中のコードの背景
	StyleMdLink     Style = "md.link"
	StyleMdImage    Style = "md.image"
	StyleMdQuote    Style = "md.quote"
	StyleMdListMark Style = "md.list.mark"

	// 差分
	StyleDiffAddBg     Style = "diff.add.bg"
	StyleDiffDelBg     Style = "diff.del.bg"
	StyleDiffAddSign   Style = "diff.add.sign"
	StyleDiffDelSign   Style = "diff.del.sign"
	StyleDiffModSign   Style = "diff.mod.sign"
	StyleDiffAddWordBg Style = "diff.add.word.bg"
	StyleDiffDelWordBg Style = "diff.del.word.bg"
	StyleDiffHunkFg    Style = "diff.hunk.fg"
	StyleDiffHunkBg    Style = "diff.hunk.bg"
	StyleDiffNoteBg    Style = "diff.note.bg"
	StyleDiffBarView   Style = "diff.bar.view"

	// 指差し（shj point）
	StylePoint   Style = "point"    // 行番号の左の帯と、吹き出しの枠
	StylePointBg Style = "point.bg" // 指した行の地

	// 後で見ての印（shj mark）
	StyleMark   Style = "mark"    // 行番号の左の ◆ と、はさんだ一言の行の文字
	StyleMarkBg Style = "mark.bg" // はさんだ一言の行の地
)

// Palette は Style → 色（"#rrggbb"）の対応。テーマ 1 つ分。
type Palette map[Style]string

// Styles は Palette が持つ名前を並べ替えて返す。
func (p Palette) Styles() []Style {
	out := make([]Style, 0, len(p))
	for s := range p {
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}
