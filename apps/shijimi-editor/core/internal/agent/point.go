// Package agent is what an agent shows the person in the editor through the
// control socket (shj point, shj tour, shj mark), apart from the editor's
// tabs: the place pointed at and its bubble, the stops of a tour, and the
// marks with the file they are kept in. core opens the files, moves the
// cursor and answers the control socket with them.
package agent

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// The pointing of an agent (shj point, #697): lines of a file lit in yellow
// for a moment, with a bubble of text under them that stays until the next
// key of the editor or the next pointing. A tour (#698) shows each of its
// stops the same way, with its own heading and hint on the bubble and lines
// that stay lit.

// Pointing is the place an agent points at, and the count that tells the timer
// of an older one's light.
type Pointing struct {
	cur *Pointer // the lines an agent points at and its bubble; nil = none
	seq int      // bumped on every pointing; the timer of an older one's light is dropped
}

// Pointer is a place shown to the person: lines of a file, lit, and a bubble
// of text under them.
type Pointer struct {
	Path       string  // the file, an absolute path
	Start, End int     // the lines, 0-based, End included
	Text       string  // the words of the bubble; "" = none (no bubble then, unless Bare)
	Title      msg.Msg // the heading on the bubble's top border
	Hint       msg.Msg // the keys on the bubble's bottom border
	Lit        bool    // the lines are lit
	Bubble     bool    // the bubble is shown
	Bare       bool    // the bubble is shown also without text, with its heading and keys only (a stop of a tour)
}

// HasBubble reports whether p is shown with a bubble: it has text, or it is
// a stop of a tour, whose bubble shows where the tour is and its keys.
func (p Pointer) HasBubble() bool { return p.Text != "" || p.Bare }

// BubbleLines is the lines of text in the bubble of text, w cells wide: none
// for a bubble without text (a stop of a tour), pointLines otherwise.
func BubbleLines(text string, w int) [][]rune {
	if text == "" {
		return nil
	}
	return pointLines(text, w)
}

// ParseLineRange reads "35" or "35-37" (1-based, as people write lines) as the
// 0-based lines start and end, end included.
func ParseLineRange(s string) (start, end int, ok bool) {
	a, b, isRange := strings.Cut(strings.TrimSpace(s), "-")
	first, err := strconv.Atoi(a)
	if err != nil || first < 1 {
		return 0, 0, false
	}
	last := first
	if isRange {
		if last, err = strconv.Atoi(b); err != nil || last < first {
			return 0, 0, false
		}
	}
	return first - 1, last - 1, true
}

// PointerOf is the Pointer of a place as the control socket gives it (shj
// point, a stop of shj tour): an absolute path, lines as "35" or "35-37" and
// the words of the bubble. The answer is the reason when they are not written
// as they should be; whether the place is there is core's to check.
func PointerOf(path, lines, text string) (Pointer, msg.Msg) {
	start, end, ok := ParseLineRange(lines)
	if !ok {
		return Pointer{
			Path:   "",
			Start:  0,
			End:    0,
			Text:   "",
			Title:  msg.Msg{Key: "", Args: nil},
			Hint:   msg.Msg{Key: "", Args: nil},
			Lit:    false,
			Bubble: false,
			Bare:   false,
		}, msg.T("ctl.point.badline", lines)
	}
	if !filepath.IsAbs(path) {
		return Pointer{
			Path:   "",
			Start:  0,
			End:    0,
			Text:   "",
			Title:  msg.Msg{Key: "", Args: nil},
			Hint:   msg.Msg{Key: "", Args: nil},
			Lit:    false,
			Bubble: false,
			Bare:   false,
		}, msg.T("ctl.cantopen").Add(path)
	}
	return Pointer{
		Path:   path,
		Start:  start,
		End:    end,
		Text:   strings.TrimSpace(text),
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	}, msg.Msg{Key: "", Args: nil}
}

// Show makes p the pointing shown, its lines lit and its bubble open when it
// has one. The answer is the count of the pointing, for the timer of its
// light (Faded).
func (pg *Pointing) Show(p Pointer) int {
	pg.seq++
	p.Lit, p.Bubble = true, p.HasBubble()
	pg.cur = &p
	return pg.seq
}

// Cur is the pointing shown, or nil.
func (pg *Pointing) Cur() *Pointer { return pg.cur }

// Seq is the count of the pointing shown last.
func (pg *Pointing) Seq() int { return pg.seq }

// Drop ends the pointing seq, its light and its bubble, when it is still the
// one shown.
func (pg *Pointing) Drop(seq int) {
	if pg.cur != nil && pg.seq == seq {
		pg.cur = nil
	}
}

// Faded ends the light of the pointing seq.
func (pg *Pointing) Faded(seq int) {
	if pg.cur == nil || seq != pg.seq {
		return
	}
	pg.cur.Lit = false
	if !pg.cur.Bubble {
		pg.cur = nil
	}
}

// CloseBubble closes the bubble of the pointing; its light stays for as
// long as it was to stay.
func (pg *Pointing) CloseBubble() {
	if pg.cur == nil {
		return
	}
	pg.cur.Bubble = false
	if !pg.cur.Lit {
		pg.cur = nil
	}
}

// LitIn reports which lines of the file at path are lit by the pointing.
func (pg *Pointing) LitIn(path string) (start, end int, ok bool) {
	p := pg.cur
	if p == nil || !p.Lit || path != p.Path {
		return 0, 0, false
	}
	return p.Start, p.End, true
}

// BubbleIn reports whether the file at path, shown with n lines, has the
// bubble of the pointing, and under which lines it hangs.
func (pg *Pointing) BubbleIn(path string, n int) (start, end int, ok bool) {
	p := pg.cur
	if p == nil || !p.Bubble || path != p.Path {
		return 0, 0, false
	}
	last := max(0, n-1)
	return min(p.Start, last), min(p.End, last), true
}

// Room is the room the bubble of p takes under the lines start to end in a view
// w cells wide and h rows high, whose lines have notes: all of its text when
// that and the lines fit the view, otherwise what the lines leave of it (at
// least a row of text). Rows is 0 when the view is too small for a bubble.
func (p Pointer) Room(w, h, start, end int, notes map[int]string) Bubble {
	if w < 8 || h < 3 {
		return Bubble{After: end, Rows: 0}
	}
	lines := Under{Notes: notes, Bubble: Bubble{After: 0, Rows: 0}}
	left := h - (end - start + 1) - lines.In(start, end+1)
	text := min(len(BubbleLines(p.Text, TextW(w))), max(1, left-2))
	return Bubble{After: end, Rows: text + 2} // with the borders
}

// TextW is the width of the text inside a bubble w cells wide: the
// border and a space on each side take 4.
func TextW(w int) int { return max(1, w-4) }

// pointLines wraps the bubble's text to w cells, with its control characters
// made visible (Visible), at the line breaks of the text and with cells.Wrap.
func pointLines(text string, w int) [][]rune {
	var out [][]rune
	for l := range strings.SplitSeq(text, "\n") {
		// The text comes from the agent, which may have it from a file or a pull
		// request: no control character reaches the terminal (each line, after
		// the split, so the line breaks stay breaks).
		rs := []rune(cells.Visible(strings.ReplaceAll(strings.TrimRight(l, "\r"), "\t", " ")))
		texts, widths := make([]string, len(rs)), make([]int, len(rs))
		for i, r := range rs {
			texts[i] = string(r)
			widths[i] = ansi.StringWidth(texts[i])
		}
		for _, r := range cells.Wrap(texts, widths, w, true) {
			out = append(out, rs[r.Start:r.End])
		}
	}
	return out
}

// Overlay is the bubble of the pointing as an Overlay w cells wide (its
// border included), with at most rows lines of text: a text longer than that
// ends in "…".
func (pg *Pointing) Overlay(w, rows int) screen.Overlay {
	p := pg.cur
	if p == nil {
		return screen.Overlay{
			Kind:      screen.OverlayPoint,
			Pane:      "",
			At:        nil,
			Title:     msg.Msg{Key: "", Args: nil},
			Lines:     nil,
			Items:     nil,
			Active:    0,
			Field:     nil,
			View:      nil,
			Hint:      msg.Msg{Key: "", Args: nil},
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
			Compose:   nil,
		}
	}
	tw := TextW(w)
	lines := BubbleLines(p.Text, tw)
	rows = max(1, rows)
	cut := len(lines) > rows
	if cut {
		lines = lines[:rows]
	}
	pos := screen.Pos{Line: p.End + 1, Col: 0}
	viewport := screen.Viewport{
		Rows:  len(lines),
		Cols:  tw,
		Total: len(lines),
		Top:   0,
		Left:  0,
	}
	var out []screen.Line
	for i, l := range lines {
		s := string(l)
		if cut && i == len(lines)-1 {
			s = ansi.Truncate(s+" …", tw, "…")
		}
		out = append(out, screen.Line{
			No: i,
			Spans: []screen.Span{{
				Text:      s,
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}},
			Marks:  nil,
			Diag:   nil,
			Guides: nil,
			Bright: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Band:   "",
			Dim:    false,
			Rule:   false,
			Point:  false,
			Note:   "",
			Head:   nil,
		})
	}
	return screen.Overlay{
		Kind:      screen.OverlayPoint,
		Pane:      p.Path,
		At:        &pos,
		Title:     p.Title,
		Lines:     out,
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      &viewport,
		Hint:      p.Hint,
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}
