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
	// HoverLine is a row of HoverOverlay.
	HoverLine = lspui.HoverLine
	// HoverHead is the heading of a section among those rows.
	HoverHead = lspui.HoverHead
	// HoverCell is one rune of the hover popup with the name of its color.
	HoverCell = lspui.HoverCell
	// HoverPt is a cell of the text in a hover popup.
	HoverPt = lspui.HoverPt
	// HoverKind is what a section of the hover popup holds.
	HoverKind = lspui.HoverKind
	// HoverDiag is a diagnostic shown in the hover popup.
	HoverDiag = lspui.HoverDiag
	// ScreenPt is a screen cell.
	ScreenPt = lspui.ScreenPt
	// WordSpan is the word under the pointer.
	WordSpan = lspui.WordSpan
)

// The kinds of section of the hover popup.
const (
	HoverDiagnostic = lspui.HoverDiagnostic
	HoverSignature  = lspui.HoverSignature
	HoverDoc        = lspui.HoverDoc
)

// HoverKeys is the line of keys at the bottom of the hover popup.
func HoverKeys() msg.Msg { return lspui.HoverKeys() }

// SelectedCells says for each cell of a line whether the columns [s0, s1)
// cover it (lspui.SelectedCells).
func SelectedCells(cs []HoverCell, s0, s1 int) []bool { return lspui.SelectedCells(cs, s0, s1) }

// HoverKinds is what sections a hover has, in order.
func HoverKinds(text string, diags []HoverDiag) []HoverKind { return lspui.HoverKinds(text, diags) }

// HoverSectionText is what copying section i of a hover gives.
func HoverSectionText(text string, diags []HoverDiag, i int) string {
	return lspui.HoverSectionText(text, diags, i)
}

// NewWordSpan is the word of line row from column start up to end.
func NewWordSpan(row, start, end int) WordSpan { return lspui.NewWordSpan(row, start, end) }
