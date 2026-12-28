package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/style"

// How a row of text looks: names of the theme's colors, runs of text in one
// style, rows of them, and the marks beside the line numbers.
type (
	Style    = style.Style
	Span     = style.Span
	Line     = style.Line
	Mark     = style.Mark
	MarkKind = style.MarkKind
	// Viewport is which rows and columns of something longer are in view.
	Viewport = style.Viewport
)

// The names of colors the UIs look at. The color of any name is StyleColor.
const (
	StyleLineNo        = style.StyleLineNo
	StyleBorder        = style.StyleBorder
	StyleDim           = style.StyleDim
	StyleGitRenamed    = style.StyleGitRenamed
	StyleMdH1          = style.StyleMdH1
	StyleMdCode        = style.StyleMdCode
	StyleMdCodeBg      = style.StyleMdCodeBg
	StyleMdQuote       = style.StyleMdQuote
	StyleMark          = style.StyleMark
	StyleAccent        = style.StyleAccent
	StyleStatusFg      = style.StyleStatusFg
	StyleMatch         = style.StyleMatch
	StyleMatchNow      = style.StyleMatchNow
	StyleSideBg        = style.StyleSideBg
	StylePointBg       = style.StylePointBg
	StylePoint         = style.StylePoint
	StyleMarkBg        = style.StyleMarkBg
	StyleDiffAddBg     = style.StyleDiffAddBg
	StyleDiffDelBg     = style.StyleDiffDelBg
	StyleDiffAddSign   = style.StyleDiffAddSign
	StyleDiffDelSign   = style.StyleDiffDelSign
	StyleDiffAddWordBg = style.StyleDiffAddWordBg
	StyleDiffDelWordBg = style.StyleDiffDelWordBg
	StyleSelection     = style.StyleSelection
)

// The marks beside the line numbers.
const (
	MarkNone     = style.MarkNone
	MarkAdded    = style.MarkAdded
	MarkModified = style.MarkModified
	MarkDeleted  = style.MarkDeleted
	MarkDiag     = style.MarkDiag
	MarkThread   = style.MarkThread
	MarkNote     = style.MarkNote
)
