package core

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/theme"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

// hoverStyle colors the hover popup with the current theme: its code blocks
// as the editor colors source, its diagnostics as the editor's.
var hoverStyle = lspui.Style{
	Code: func(lang string, lines []string) [][]style.Style {
		lx := lexers.Get(lang)
		if lx == nil {
			return nil
		}
		colors := LexColors(chroma.Coalesce(lx), theme.Chroma(), lines)
		out := make([][]style.Style, len(colors))
		for i, lc := range colors {
			out[i] = make([]style.Style, len(lc))
			for j, c := range lc {
				out[i][j] = theme.SyntaxStyle(c)
			}
		}
		return out
	},
	Diag: func(sev int) style.Style { return DiagStyle(Severity(sevRank(sev))) },
}

// NewHoverView lays text and diags out inside a box of at most boxW x boxH
// cells (borders, padding and the keys included), in the colors of the
// current theme. With fill the box is that size whatever the text is (the
// zoomed popup).
func NewHoverView(text string, diags []HoverDiag, boxW, boxH int, fill bool) HoverView {
	return lspui.NewHoverView(text, diags, boxW, boxH, fill, hoverStyle)
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ copied lspui.Copied }

func (HoverCopiedFade) isEvent() {}

// CopyHoverSection copies section i of the hover popup (the copy icon of a
// heading copies its section). Its icon shows the copy for a moment.
func (a *Core) CopyHoverSection(i int) []Effect { return a.lspDid(a.LspUI.Hover.Copy(i)) }

// CopyHover copies the current section of the popup (y).
func (a *Core) CopyHover() []Effect { return a.CopyHoverSection(a.LspUI.Hover.Focus()) }

// OpenHoverLink opens a link of the popup that was clicked.
func (a *Core) OpenHoverLink(url string) { a.openURL(url) }
