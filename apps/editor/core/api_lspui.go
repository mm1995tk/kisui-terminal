package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/feature/lspui"

type (
	// HoverPt is a cell of the text in a hover popup.
	HoverPt = lspui.HoverPt
	// ScreenPt is a screen cell.
	ScreenPt = lspui.ScreenPt
	// WordSpan is the word under the pointer.
	WordSpan = lspui.WordSpan
	// MouseHover says which pointer position a hover reply belongs to.
	MouseHover = lspui.MouseHover
	// CompletionPopup is the open completion list.
	CompletionPopup = lspui.CompletionPopup
)

// HoverSelCols is the columns [s0, s1) of line row of the text of the hover popup,
// w cells wide, that the selection from a to b covers (lspui.HoverSelCols).
func HoverSelCols(row, w int, a, b HoverPt) (s0, s1 int) { return lspui.HoverSelCols(row, w, a, b) }

// NewWordSpan is the word of line row from column start up to end.
func NewWordSpan(row, start, end int) WordSpan { return lspui.NewWordSpan(row, start, end) }
