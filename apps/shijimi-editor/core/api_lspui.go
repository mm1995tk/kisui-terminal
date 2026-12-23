package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

type (
	// HoverView is a laid-out hover popup.
	HoverView = lspui.HoverView
	// HoverOverlay is the hover popup with the rows in view, as it is drawn.
	HoverOverlay = lspui.HoverOverlay
	// HoverHead is the heading of a section among its rows.
	HoverHead = lspui.HoverHead
	// HoverCell is one rune of the hover popup with the name of its color.
	HoverCell = lspui.HoverCell
	// HoverPt is a cell of the text in a hover popup.
	HoverPt = lspui.HoverPt
	// HoverDiag is a diagnostic shown in the hover popup.
	HoverDiag = lspui.HoverDiag
	// ScreenPt is a screen cell.
	ScreenPt = lspui.ScreenPt
	// WordSpan is the word under the pointer.
	WordSpan = lspui.WordSpan
	// MouseHover says which pointer position a hover reply belongs to.
	MouseHover = lspui.MouseHover
	// CompletionPopup is the open completion list.
	CompletionPopup = lspui.CompletionPopup
	// SignaturePopup is the parameters of the call the cursor is in.
	SignaturePopup = lspui.SignaturePopup
)

// NewHoverView lays text and diags out inside a box of at most boxW x boxH
// cells (borders, padding and the keys included), in the colors of the
// current theme. With fill the box is that size whatever the text is (the
// zoomed popup).
func NewHoverView(text string, diags []HoverDiag, boxW, boxH int, fill bool) HoverView {
	return lspui.NewHoverView(text, diags, boxW, boxH, fill)
}

// HoverKeys is the line of keys at the bottom of the hover popup.
func HoverKeys() msg.Msg { return lspui.HoverKeys() }

// SelectedCells says for each cell of a line whether the columns [s0, s1)
// cover it (lspui.SelectedCells).
func SelectedCells(cs []HoverCell, s0, s1 int) []bool { return lspui.SelectedCells(cs, s0, s1) }

// NewWordSpan is the word of line row from column start up to end.
func NewWordSpan(row, start, end int) WordSpan { return lspui.NewWordSpan(row, start, end) }
