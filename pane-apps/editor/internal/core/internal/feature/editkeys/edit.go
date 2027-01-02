package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Put puts text before or after the selection of b (or the character at the
// cursor), and selects it. A text of whole lines goes on lines of its own.
func Put(b *buffer.Buffer, text string, after bool) []Outcome {
	if text == "" {
		return nil
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
		if e.Col < len(b.Lines[e.Row]) {
			e.Col = buffer.NextCol(b.Lines[e.Row], e.Col)
		}
	}
	var at buffer.Pos
	if body, linewise := strings.CutSuffix(text, "\n"); linewise {
		// linewise
		if after {
			row := e.Row
			if e.Col == 0 && e.Row > s.Row {
				row = e.Row - 1
			}
			if row+1 < len(b.Lines) {
				at = buffer.Pos{Row: row + 1, Col: 0}
			} else {
				at = buffer.Pos{Row: row, Col: len(b.Lines[row])}
				text = "\n" + body
			}
		} else {
			at = buffer.Pos{Row: s.Row, Col: 0}
		}
	} else if after {
		at = e
	} else {
		at = s
	}
	b.InsertAt(at, text)
	end := b.Cur
	b.SelectRange(at, end)
	return []Outcome{Follow{Cursor: true}}
}

// indentLines indents the lines of the selection (or the cursor's) that are not
// empty.
func indentLines(b *buffer.Buffer) {
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
	}
	if e.Col == 0 && e.Row > s.Row {
		e.Row--
	}
	unit := b.IndentUnit()
	var edits []buffer.Edit
	for r := s.Row; r <= e.Row; r++ {
		if len(b.Lines[r]) > 0 {
			edits = append(edits, buffer.Edit{Start: buffer.Pos{Row: r, Col: 0}, End: buffer.Pos{Row: r, Col: 0}, Text: unit})
		}
	}
	anchor, cur := b.Anchor, b.Cur
	b.ApplyEdits(edits)
	b.Cur = b.ClampPos(cur)
	if anchor != nil {
		p := b.ClampPos(*anchor)
		b.Anchor = &p
	}
}

// changeCase changes the case of the selection (or the character at the cursor)
// as key does.
func changeCase(b *buffer.Buffer, key string) {
	s, e := b.SelectionOrChar()
	text := b.TextRange(s, e)
	var out string
	switch key {
	case "`":
		out = strings.ToLower(text)
	case "alt+`":
		out = strings.ToUpper(text)
	default:
		var sb strings.Builder
		for _, r := range text {
			if strings.ToUpper(string(r)) == string(r) {
				sb.WriteString(strings.ToLower(string(r)))
			} else {
				sb.WriteString(strings.ToUpper(string(r)))
			}
		}
		out = sb.String()
	}
	_, _, hadSel := b.Selection()
	b.DeleteRange(s, e)
	b.InsertAt(s, out)
	if hadSel {
		b.SelectRange(s, b.Cur)
	} else {
		b.Cur = s
	}
}
