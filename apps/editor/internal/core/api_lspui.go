package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"

type (
	// HoverPt is a cell of the text in a hover popup.
	HoverPt = lspui.HoverPt
	// ScreenPt is a screen cell.
	ScreenPt = lspui.ScreenPt
	// WordSpan is the word under the pointer.
	WordSpan = lspui.WordSpan
	// MouseHover says which pointer position a hover reply belongs to.
	MouseHover = lspui.MouseHover
	// CursorHover says which cursor position a hover reply belongs to.
	CursorHover = lspui.CursorHover
	// CompletionPopup is the open completion list.
	CompletionPopup = lspui.CompletionPopup
)

// HoverAtCursor is the place of the cursor in b, for a hover asked there.
func HoverAtCursor(b *Buffer) CursorHover { return lspui.AtCursor(b) }
