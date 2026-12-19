package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// hoverState is what the hover popup keeps besides its text: the diagnostics
// at its place, the section the keys act on, and whether it is zoomed.
type hoverState struct {
	diags     []HoverDiag
	focus     int       // the current section (Tab moves it, y copies it)
	pref      HoverKind // the kind of section last chosen with Tab: a new popup starts there
	prefSet   bool
	copied    int // the section just copied + 1 (0: none); its icon shows it for a moment
	copiedSeq int // bumped on every copy; the timer of an older one is dropped
	zoom      bool
	follow    bool // the focus moved: the UI scrolls its heading into view
}

// hoverCopiedFor is how long a section's copy icon shows that it was copied.
const hoverCopiedFor = titleCopiedFor

// HoverCopiedFade puts the copy icon of copy seq back when it is still the
// one shown.
type HoverCopiedFade struct{ seq int }

func (HoverCopiedFade) isEvent() {}

// diagOnlyHover is the hover text of a popup that shows only diagnostics (the
// server had nothing to say there). It is blank, so it makes no section.
const diagOnlyHover = " "

// openHover opens the popup with text and the diagnostics at its place. It
// starts on the kind of section chosen last, when it has one.
func (a *Core) openHover(text string, diags []HoverDiag) {
	if isBlankText(text) {
		text = diagOnlyHover
	}
	a.Hover.Text, a.Hover.Scroll = text, 0
	pref, prefSet := a.Hover.sec.pref, a.Hover.sec.prefSet
	a.Hover.sec = hoverState{
		diags:     diags,
		pref:      pref,
		prefSet:   prefSet,
		focus:     0,
		copied:    0,
		copiedSeq: 0,
		zoom:      false,
		follow:    false,
	}
	if prefSet {
		for i, k := range HoverKinds(text, diags) {
			if k == pref {
				a.Hover.sec.focus, a.Hover.sec.follow = i, i > 0 // bring its heading into view
				break
			}
		}
	}
}

func isBlankText(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

// HoverDiagnostics is the diagnostics the open popup shows.
func (a *Core) HoverDiagnostics() []HoverDiag { return a.Hover.sec.diags }

// HoverFocus is the current section of the popup.
func (a *Core) HoverFocus() int { return a.Hover.sec.focus }

// HoverCopied is the section whose copy icon shows a copy, or -1.
func (a *Core) HoverCopied() int { return a.Hover.sec.copied - 1 }

// HoverZoomed reports whether the popup is zoomed (z).
func (a *Core) HoverZoomed() bool { return a.Hover.sec.zoom }

// TakeHoverFollow reports, once, that the focus moved to another section, so
// that the UI brings its heading into view.
func (a *Core) TakeHoverFollow() bool {
	f := a.Hover.sec.follow
	a.Hover.sec.follow = false
	return f
}

// NextHoverSection moves the focus to the next section (Tab), after the last
// one to the first. The kind of section is remembered for the next popup.
func (a *Core) NextHoverSection() {
	kinds := HoverKinds(a.Hover.Text, a.Hover.sec.diags)
	if len(kinds) == 0 {
		return
	}
	a.FocusHoverSection((a.Hover.sec.focus + 1) % len(kinds))
}

// FocusHoverSection makes section i the current one.
func (a *Core) FocusHoverSection(i int) {
	kinds := HoverKinds(a.Hover.Text, a.Hover.sec.diags)
	if i < 0 || i >= len(kinds) {
		return
	}
	a.Hover.sec.focus, a.Hover.sec.copied, a.Hover.sec.follow = i, 0, true
	a.Hover.sec.pref, a.Hover.sec.prefSet = kinds[i], true
}

// CopyHoverSection copies section i (y copies the current one; the copy icon
// of a heading copies its section): the diagnostic's message, the signature's
// code or the doc's text. Its icon shows the copy for a moment.
func (a *Core) CopyHoverSection(i int) []Effect {
	s := HoverSectionText(a.Hover.Text, a.Hover.sec.diags, i)
	if s == "" {
		return nil
	}
	a.CopyText(s)
	a.InfoText(msg.T("app.hovercopied"))
	a.Hover.sec.copiedSeq++
	a.Hover.sec.copied = i + 1
	return []Effect{StartTimer{After: hoverCopiedFor, Fire: HoverCopiedFade{seq: a.Hover.sec.copiedSeq}}}
}

// CopyHover copies the current section of the popup (y).
func (a *Core) CopyHover() []Effect { return a.CopyHoverSection(a.Hover.sec.focus) }

func (a *Core) hoverCopiedFaded(m HoverCopiedFade) {
	if m.seq == a.Hover.sec.copiedSeq {
		a.Hover.sec.copied = 0
	}
}

// ToggleHoverZoom makes the popup bigger for a while (z), or back. The text
// wraps again in the new width, so the current section's heading is brought
// back into view when it went out.
func (a *Core) ToggleHoverZoom() { a.Hover.sec.zoom, a.Hover.sec.follow = !a.Hover.sec.zoom, true }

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
