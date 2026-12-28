package agent

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

// The context that the person sends to an agent in the terminal: the place they
// are at in a file, as text. It is shown in a box first, and pasted when they
// say so.

// Context is the box that shows the text before it is pasted.
type Context struct {
	Text   string
	Scroll int
}

// Lines is the text as the lines of the box.
func (c *Context) Lines() []string { return strings.Split(strings.TrimRight(c.Text, "\n"), "\n") }

// maxContextLines caps how much of a selection is sent; the rest is elided.
const maxContextLines = 200

// Place is a place in a file to tell an agent.
type Place struct {
	Path     string
	From, To int    // the lines, 0-based and inclusive
	Selected string // the text selected in them, "" = none
	Diags    []lspdata.Diagnostic
}

// PlaceIn is where the person is in b, the file that the agent is told as path:
// the selection, or the line of the cursor. diags are those of the file.
func PlaceIn(b *buffer.Buffer, path string, diags []lspdata.Diagnostic) Place {
	s, e, ok := b.Selection()
	if !ok {
		return Place{Path: path, From: b.Cur.Row, To: b.Cur.Row, Selected: "", Diags: diags}
	}
	selected, to := b.SelectedText(), e.Row
	if e.Col == 0 && to > s.Row {
		to-- // a selection ending at a line start does not include that line
		selected = strings.TrimSuffix(selected, "\n")
	}
	return Place{Path: path, From: s.Row, To: to, Selected: selected, Diags: diags}
}

// Text is p as "path:from-to", the selected text in a fence, and the
// diagnostics that touch those lines. text gives a message in the language the
// UI shows.
func (p Place) Text(text func(msg.Msg) string) string {
	var sb strings.Builder
	if p.From == p.To {
		fmt.Fprintf(&sb, "%s:%d", p.Path, p.From+1)
	} else {
		fmt.Fprintf(&sb, "%s:%d-%d", p.Path, p.From+1, p.To+1)
	}
	sb.WriteByte('\n')
	if p.Selected != "" {
		lines := strings.Split(p.Selected, "\n")
		if len(lines) > maxContextLines {
			rest := len(lines) - maxContextLines
			lines = append(lines[:maxContextLines], text(msg.T("ctx.elided", rest)))
		}
		sb.WriteString("```\n")
		sb.WriteString(strings.Join(lines, "\n"))
		sb.WriteString("\n```\n")
	}
	for _, d := range p.Diags {
		if d.Range.End.Line < p.From || d.Range.Start.Line > p.To {
			continue
		}
		name := text(lspdata.SeverityName(d.Severity))
		if name == "" {
			name = text(msg.T("ctx.diagnostics"))
		}
		src := ""
		if d.Source != "" {
			src = " (" + d.Source + ")"
		}
		first, _, _ := strings.Cut(d.Message, "\n")
		fmt.Fprintf(&sb, "%s:%d: [%s] %s%s\n", p.Path, d.Range.Start.Line+1, name, first, src)
	}
	return sb.String()
}

// OfferContext opens the box with text.
func (s *State) OfferContext(text string) {
	c := Context{Text: text, Scroll: 0}
	s.Context = &c
}

// ContextKey is a key pressed while the box is open: Enter pastes the text, Esc
// closes the box, and the others scroll it.
func (s *State) ContextKey(k keys.Key) []Outcome {
	switch k.String() {
	case "enter":
		text := s.Context.Text
		s.Context = nil
		return []Outcome{Paste{Text: text}}
	case "esc", "ctrl+c", "q":
		s.Context = nil
	case "ctrl+d", "pgdown", "down", "j":
		s.Context.Scroll++
	case "ctrl+u", "pgup", "up", "k":
		s.Context.Scroll = max(0, s.Context.Scroll-1)
	}
	return nil
}

// FitContext keeps the scroll of the box inside its text, body rows of which
// are shown.
func (s *State) FitContext(body int) {
	if s.Context == nil {
		return
	}
	s.Context.Scroll = max(0, min(s.Context.Scroll, len(s.Context.Lines())-body))
}
