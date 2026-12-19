package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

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
	if t == nil || t.Buf == nil || pos.Row < 0 || pos.Row >= len(t.Buf.Lines) {
		return nil
	}
	p := lspPos(t.Buf, pos)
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
func posIn(p lsp.Position, r lsp.Range) bool {
	after := func(a, b lsp.Position) bool { return a.Line > b.Line || a.Line == b.Line && a.Character >= b.Character }
	return after(p, r.Start) && after(r.End, p)
}
