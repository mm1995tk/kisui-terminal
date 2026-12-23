package core

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/lspui"
)

// HoverPopup is the hover popup of the language server (Core.Hover).
type HoverPopup struct{ lspui.HoverPopup }

// staleMouse drops a mouse hover that is pending (lspui.HoverPopup.StaleMouse).
func (hp *HoverPopup) staleMouse() { hp.StaleMouse() }

// hoverStyle colors the hover popup with the current theme: its code blocks
// as the editor colors source, its diagnostics as the editor's.
var hoverStyle = lspui.Style{
	Code: func(lang string, lines []string) [][]style.Style {
		lx := lexers.Get(lang)
		if lx == nil {
			return nil
		}
		colors := LexColors(chroma.Coalesce(lx), ChromaStyle, lines)
		out := make([][]style.Style, len(colors))
		for i, lc := range colors {
			out[i] = make([]style.Style, len(lc))
			for j, c := range lc {
				out[i][j] = syntaxStyleOf(c)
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

// HoverCopiedFade puts the copy icon of copy seq back when it is still the
// one shown.
type HoverCopiedFade struct{ seq int }

func (HoverCopiedFade) isEvent() {}

// CopyHoverSection copies section i (y copies the current one; the copy icon
// of a heading copies its section): the diagnostic's message, the signature's
// code or the doc's text. Its icon shows the copy for a moment.
func (a *Core) CopyHoverSection(i int) []Effect {
	s := HoverSectionText(a.Hover.Text, a.Hover.Diagnostics(), i)
	if s == "" {
		return nil
	}
	a.CopyText(s)
	a.Status.InfoText(msg.T("app.hovercopied"))
	seq := a.Hover.MarkCopied(i)
	return []Effect{StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{seq: seq}}}
}

// CopyHover copies the current section of the popup (y).
func (a *Core) CopyHover() []Effect { return a.CopyHoverSection(a.Hover.Focus()) }

func (hp *HoverPopup) copiedFaded(m HoverCopiedFade) { hp.CopiedFaded(m.seq) }

// OpenHoverLink opens a link of the popup that was clicked.
func (a *Core) OpenHoverLink(url string) { a.openURL(url) }

// hoverDiagsAt is the diagnostics of t that cover pos, for the popup.
func (a *Core) hoverDiagsAt(t *Tab, pos buffer.Pos) []HoverDiag {
	if !t.IsText() || pos.Row < 0 || pos.Row >= len(t.Buf.Lines) {
		return nil
	}
	p := lspdata.PosOf(t.Buf, pos)
	var out []HoverDiag
	for _, d := range a.Lsp.diagnostics(t.Buf.Path) {
		if !posIn(p, d.Range) {
			continue
		}
		label := d.Source
		if c := d.CodeString(); c != "" && c != d.Source {
			if label == "" {
				label = c
			} else {
				label += "(" + c + ")"
			}
		}
		href := ""
		if d.CodeDescription != nil {
			href = d.CodeDescription.Href
		}
		out = append(out, HoverDiag{
			Severity: d.Severity,
			Message:  d.Message,
			Label:    label,
			Href:     href,
		})
	}
	return out
}

// posIn reports whether p is in r; the end counts, so that the character
// right after a range of width 0 (and the last one of a word) has it.
func posIn(p lspdata.Position, r lspdata.Range) bool {
	after := func(a, b lspdata.Position) bool {
		return a.Line > b.Line || a.Line == b.Line && a.Character >= b.Character
	}
	return after(p, r.Start) && after(r.End, p)
}
