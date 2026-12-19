package core

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/internal/lspui"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// The hover popup, the completion list and the signature help live in lspui,
// which ui/ cannot import; core holds them with what needs the rest of the
// editor (the tabs, the language servers, the effects) and names for the UIs
// the types and values they draw with.

// HoverPopup is the hover popup of the language server (Core.Hover).
type HoverPopup struct{ lspui.HoverPopup }

// staleMouse drops a mouse hover that is pending (lspui.HoverPopup.StaleMouse).
func (hp *HoverPopup) staleMouse() { hp.StaleMouse() }

type (
	// HoverView is a laid-out hover popup.
	HoverView = lspui.HoverView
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

// hoverStyle colors the hover popup with the current theme: its code blocks
// as the editor colors source, its diagnostics as the editor's.
var hoverStyle = lspui.Style{
	Code: func(lang string, lines []string) [][]screen.Style {
		lx := lexers.Get(lang)
		if lx == nil {
			return nil
		}
		colors := LexColors(chroma.Coalesce(lx), ChromaStyle, lines)
		out := make([][]screen.Style, len(colors))
		for i, lc := range colors {
			out[i] = make([]screen.Style, len(lc))
			for j, c := range lc {
				out[i][j] = syntaxStyleOf(c)
			}
		}
		return out
	},
	Diag: func(sev int) screen.Style { return DiagStyle(screen.Severity(sevRank(sev))) },
}

// NewHoverView lays text and diags out inside a box of at most boxW x boxH
// cells (borders, padding and the keys included), in the colors of the
// current theme. With fill the box is that size whatever the text is (the
// zoomed popup).
func NewHoverView(text string, diags []HoverDiag, boxW, boxH int, fill bool) HoverView {
	return lspui.NewHoverView(text, diags, boxW, boxH, fill, hoverStyle)
}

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
