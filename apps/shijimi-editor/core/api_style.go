package core

import "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"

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
	StyleLineNo      = style.StyleLineNo
	StyleBorder      = style.StyleBorder
	StyleDirty       = style.StyleDirty
	StyleDim         = style.StyleDim
	StylePaletteHi   = style.StylePaletteHi
	StyleModeInsert  = style.StyleModeInsert
	StyleModeSelect  = style.StyleModeSelect
	StyleGitRenamed  = style.StyleGitRenamed
	StyleHoverHead   = style.StyleHoverHead
	StyleMdH1        = style.StyleMdH1
	StyleMdCode      = style.StyleMdCode
	StyleMdCodeBg    = style.StyleMdCodeBg
	StyleMdQuote     = style.StyleMdQuote
	StyleDiffAddSign = style.StyleDiffAddSign
	StyleDiffDelSign = style.StyleDiffDelSign
	StyleMark        = style.StyleMark
)

// The marks beside the line numbers.
const (
	MarkNone     = style.MarkNone
	MarkAdded    = style.MarkAdded
	MarkModified = style.MarkModified
	MarkDeleted  = style.MarkDeleted
	MarkDiag     = style.MarkDiag
	MarkNote     = style.MarkNote
)
