package review

import (
	"slices"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// where names what a thread is about: "右 99 行目", "ファイル", ….
func where(t *prdata.Thread) msg.Msg {
	side := msg.T("rv.right")
	if t.Lines.Side() == prline.Base {
		side = msg.T("rv.left")
	}
	first, last, _ := t.Lines.On(t.Lines.Side())
	switch {
	case t.File:
		return msg.T("sym.file")
	case t.Outdated:
		return msg.T("rv.outdated")
	case !t.Lines.Single():
		return msg.T("rv.range", side, first, last)
	}
	return msg.T("rv.line", side, last)
}

// tag is the word beside a thread that is not sent yet, or resolved.
func tag(t *prdata.Thread) msg.Msg {
	switch {
	case t.Pending:
		return msg.T("rv.unsent")
	case t.Resolved:
		return msg.T("rv.resolvedtag")
	}
	return msg.Msg{Key: "", Args: nil}
}

// Heading is the line over comment i of thread t in a card: who wrote it and
// when, and on the first what the thread is about. text is a message in the
// language of the UI.
func Heading(t *prdata.Thread, i int, text func(msg.Msg) string) []style.Span {
	cm := t.Comments[i]
	head := []style.Span{
		{
			Text:      "@" + cm.Author,
			Style:     style.StyleStrong,
			Bold:      true,
			Bg:        "",
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		},
		dim("  " + text(ago(cm.Created))),
	}
	if i == 0 {
		head = append(head, dim(" · "+text(where(t))+text(tag(t))))
	}
	return head
}

// Rule is the line between two comments of a card w cells wide.
func Rule(w int) style.Span { return dim(strings.Repeat("─", w)) }

func dim(text string) style.Span {
	return style.Span{
		Text:      text,
		Style:     style.StyleDim,
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}
}

// ago is how long ago t was, or the date when it is long ago.
func ago(t time.Time) msg.Msg {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return msg.Msg{Key: "", Args: nil}
	case d < time.Minute:
		return msg.T("rv.justnow")
	case d < time.Hour:
		return msg.T("rv.minago", int(d.Minutes()))
	case d < 24*time.Hour:
		return msg.T("rv.hourago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return msg.T("rv.dayago", int(d.Hours()/24))
	}
	return msg.S(t.Local().Format("2006-01-02"))
}

// Replaceable is the lines of the head commit (1-based) that a suggestion in a
// comment of thread t would replace. ok is false for a thread on the base, on a
// file or on no line, which takes no suggestion.
func Replaceable(t *prdata.Thread) (first, last int, ok bool) {
	first, last, ok = t.Lines.On(prline.Head)
	return first, last, ok && !t.File
}

// Suggestion returns the lines of the last ```suggestion block in the
// thread, or nil.
func Suggestion(t *prdata.Thread) []string {
	if _, _, ok := Replaceable(t); t.Outdated || !ok {
		return nil
	}
	for _, v := range slices.Backward(t.Comments) {
		var block []string
		in, found := false, false
		for l := range strings.SplitSeq(strings.ReplaceAll(v.Body, "\r\n", "\n"), "\n") {
			trim := strings.TrimSpace(l)
			switch {
			case !in && strings.HasPrefix(trim, "```suggestion"):
				in, block = true, []string{}
			case in && strings.HasPrefix(trim, "```"):
				in, found = false, true
				if block == nil {
					block = []string{}
				}
			case in:
				block = append(block, l)
			}
		}
		if found {
			if len(block) == 0 {
				return []string{} // deletes the lines
			}
			return block
		}
	}
	return nil
}

// Apply is the suggestion of a thread to put in the file Path (from the top of
// the repository): Edit is the change to make to its lines. Call State.CloseCard
// once it is made.
type Apply struct {
	Path  string
	at    prline.Range
	lines []string
}

// Edit is the change that puts the suggestion in place of the thread's lines
// in a file whose lines are cur, and the row it starts on. ok is false when the
// file does not have those lines.
func (s Apply) Edit(cur [][]rune) (edit buffer.Edit, row int, ok bool) {
	first, last, ok := s.at.On(prline.Head)
	first, last = first-1, last-1
	if !ok || first < 0 || last >= len(cur) {
		return edit, 0, false
	}
	start, end := buffer.Pos{Row: first, Col: 0}, buffer.Pos{Row: last, Col: len(cur[last])}
	if len(s.lines) == 0 {
		// remove the lines with their line break
		if last+1 < len(cur) {
			end = buffer.Pos{Row: last + 1, Col: 0}
		} else if first > 0 {
			start = buffer.Pos{Row: first - 1, Col: len(cur[first-1])}
		}
	}
	return buffer.Edit{Start: start, End: end, Text: strings.Join(s.lines, "\n")}, first, true
}
