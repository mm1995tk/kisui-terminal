package editkeys

import (
	"cmp"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// insertKey handles a key in insert mode.
func (s *State) insertKey(k keys.Key, on Shown) []Outcome {
	outs := s.typeKey(k, on)
	if s.dot.rec != nil && s.dot.play == nil {
		outs = append(outs, Record{Key: k})
	}
	return outs
}

// sameKeys are the keys of insert mode that do what another key does: the
// movements of Emacs, which keep the hands on the home position, and the keys
// of VS Code on macOS (super is Cmd).
var sameKeys = map[string]string{
	"ctrl+b": "left",
	"ctrl+f": "right",
	"ctrl+p": "up",
	"ctrl+n": "down",
	"ctrl+a": "home",
	"ctrl+e": "end",

	"super+left":        "home",
	"super+right":       "end",
	"super+up":          "ctrl+home",
	"super+down":        "ctrl+end",
	"shift+super+left":  "shift+home",
	"shift+super+right": "shift+end",
	"shift+super+up":    "ctrl+shift+home",
	"shift+super+down":  "ctrl+shift+end",
	"super+z":           "ctrl+z",
	"shift+super+z":     "ctrl+shift+z",
	"super+c":           "ctrl+c",
	"super+v":           "ctrl+v",
	"super+/":           "ctrl+/",

	"alt+left":        "ctrl+left",
	"alt+right":       "ctrl+right",
	"alt+shift+left":  "ctrl+shift+left",
	"alt+shift+right": "ctrl+shift+right",
}

// insertKeyName is the name typeKey and modeless know k by.
func insertKeyName(k keys.Key) string {
	name := k.String()
	if same, ok := sameKeys[name]; ok {
		return same
	}
	return name
}

func (s *State) typeKey(k keys.Key, on Shown) []Outcome {
	b := on.Buf
	if bd, ok := s.keymap.insert[k.String()]; ok {
		return s.run(bd, on, false, 1, false)
	}
	switch insertKeyName(k) {
	case "esc":
		s.mode = Normal
		b.ForEachCursor(b.ClearSelection)
		return []Outcome{EndCompletion{}}
	case "ctrl+x", "ctrl+space":
		return do(Complete)
	case "ctrl+w", "alt+backspace":
		b.ForEachCursor(func() {
			end := b.Cur
			b.MoveCursor(buffer.WordLeft, false)
			b.DeleteRange(b.Cur, end)
		})
		return nil
	case "ctrl+u":
		b.ForEachCursor(func() {
			end := b.Cur
			b.SetCursor(b.Cur.Row, 0, false)
			b.DeleteRange(b.Cur, end)
		})
		return nil
	case "super+x":
		return append([]Outcome{Follow{Cursor: true}, EndCompletion{}}, cut(b)...)
	}
	outs := []Outcome{Follow{Cursor: true}}
	if !b.HasExtra() || !everyCursor(k) {
		return append(outs, modeless(k, on)...)
	}
	outs = append(outs, EndCompletion{})
	b.ForEachCursor(func() { outs = append(outs, modeless(k, on)...) })
	return outs
}

// everyCursor reports whether k is a movement or editing key that
// applies to every cursor.
func everyCursor(k keys.Key) bool {
	if keys.Typed(k) != "" {
		return true
	}
	switch insertKeyName(k) {
	case "left", "right", "up", "down", "shift+left", "shift+right", "shift+up", "shift+down",
		"home", "end", "shift+home", "shift+end", "ctrl+left", "ctrl+right", "alt+b", "alt+f",
		"ctrl+shift+left", "ctrl+shift+right", "enter", "tab", "backspace", "ctrl+h", "delete", "space",
		"super+backspace", "super+delete", "alt+delete", "super+enter":
		return true
	}
	return false
}

// modeless is the editing without modes that insert mode has: it types, moves
// and deletes as editors without modes do.
func modeless(k keys.Key, on Shown) []Outcome {
	b := on.Buf
	switch insertKeyName(k) {
	case "alt+pgup":
		return do(ScrollLeft)
	case "alt+pgdown":
		return do(ScrollRight)
	case "left":
		b.MoveCursor(buffer.Left, false)
	case "right":
		b.MoveCursor(buffer.Right, false)
	case "up":
		b.MoveCursor(buffer.Up, false)
	case "down":
		b.MoveCursor(buffer.Down, false)
	case "shift+left":
		b.MoveCursor(buffer.Left, true)
	case "shift+right":
		b.MoveCursor(buffer.Right, true)
	case "shift+up":
		b.MoveCursor(buffer.Up, true)
	case "shift+down":
		b.MoveCursor(buffer.Down, true)
	case "home":
		b.MoveCursor(buffer.Home, false)
	case "end":
		b.MoveCursor(buffer.End, false)
	case "shift+home":
		b.MoveCursor(buffer.Home, true)
	case "shift+end":
		b.MoveCursor(buffer.End, true)
	case "ctrl+left", "alt+b":
		b.MoveCursor(buffer.WordLeft, false)
	case "ctrl+right", "alt+f":
		b.MoveCursor(buffer.WordRight, false)
	case "ctrl+shift+left":
		b.MoveCursor(buffer.WordLeft, true)
	case "ctrl+shift+right":
		b.MoveCursor(buffer.WordRight, true)
	case "ctrl+home":
		b.MoveCursor(buffer.DocStart, false)
	case "ctrl+end":
		b.MoveCursor(buffer.DocEnd, false)
	case "ctrl+shift+home":
		b.MoveCursor(buffer.DocStart, true)
	case "ctrl+shift+end":
		b.MoveCursor(buffer.DocEnd, true)
	case "pgup":
		b.MoveLines(-on.Page, false)
	case "pgdown":
		b.MoveLines(on.Page, false)
	case "shift+pgup":
		b.MoveLines(-on.Page, true)
	case "shift+pgdown":
		b.MoveLines(on.Page, true)
	case "alt+up":
		b.MoveLine(-1)
	case "alt+down":
		b.MoveLine(1)
	case "enter":
		b.Newline()
	case "tab":
		b.Indent()
	case "shift+tab":
		b.Outdent()
	case "backspace", "ctrl+h":
		b.Backspace()
		return []Outcome{Erased{}}
	case "delete":
		b.Delete()
	case "ctrl+z":
		b.Undo()
	case "ctrl+y", "ctrl+shift+z":
		b.Redo()
	case "super+a":
		b.SelectAll()
	case "super+l":
		b.SelectLine()
	case "super+enter":
		b.OpenLine(true)
	case "super+backspace":
		if selected(b) || b.Cur.Col == 0 {
			b.Backspace()
		} else {
			b.DeleteRange(buffer.Pos{Row: b.Cur.Row, Col: 0}, b.Cur)
		}
	case "super+delete":
		if end := len(b.Lines[b.Cur.Row]); !selected(b) && b.Cur.Col < end {
			b.DeleteRange(b.Cur, buffer.Pos{Row: b.Cur.Row, Col: end})
		} else {
			b.Delete()
		}
	case "alt+delete":
		if selected(b) {
			b.Delete()
			break
		}
		start := b.Cur
		b.MoveCursor(buffer.WordRight, false)
		b.DeleteRange(start, b.Cur)
	case "ctrl+c":
		text := b.SelectedText()
		at, _, _ := b.Selection()
		if text == "" {
			text, at = string(b.Lines[b.Cur.Row])+"\n", buffer.Pos{Row: b.Cur.Row, Col: 0}
		}
		return append([]Outcome{Copied{Text: text, At: at}}, said(msg.T(dict.Dict.Copied))...)
	case "ctrl+v":
		return do(PasteClipboard)
	case "super+f":
		return do(Find)
	case "ctrl+_", "ctrl+/":
		return do(ToggleComment)
	case "f12":
		return do(Definition)
	case "shift+f12":
		return do(References)
	case "f2":
		return do(Rename)
	case "space":
		b.Insert(" ")
		return []Outcome{EndCompletion{}}
	default:
		text := keys.Typed(k)
		if rs := []rune(text); len(rs) == 1 {
			b.TypeRune(rs[0])
			return []Outcome{Typed{Rune: rs[0], Many: b.HasExtra()}}
		}
		if text != "" {
			b.Insert(text)
		}
	}
	return nil
}

// selected reports whether something is selected at the cursor.
func selected(b *buffer.Buffer) bool {
	_, _, ok := b.Selection()
	return ok
}

// cut takes away what is selected at each cursor, or its line where nothing is, for
// the clipboard.
func cut(b *buffer.Buffer) []Outcome {
	if b.Refuse() {
		return nil
	}
	// of cursors on one line only the first takes it: what the others are on once it
	// is gone is another line
	var again []bool
	var starts []buffer.Pos // where each was, before anything is gone
	lines := map[int]bool{}
	b.ForEachCursor(func() {
		again = append(again, !selected(b) && lines[b.Cur.Row])
		lines[b.Cur.Row] = lines[b.Cur.Row] || !selected(b)
		start := buffer.Pos{Row: b.Cur.Row, Col: 0}
		if from, _, ok := b.Selection(); ok {
			start = from
		}
		starts = append(starts, start)
	})
	texts := make([]string, len(starts))
	at, i := b.Cur, -1
	b.ForEachCursor(func() {
		i++
		if again[i] {
			return
		}
		if from, to, ok := b.Selection(); ok {
			at = from
			texts[i] = b.DeleteRange(from, to)
			return
		}
		row := b.Cur.Row
		at = buffer.Pos{Row: row, Col: 0}
		texts[i] = string(b.Lines[row]) + "\n"
		from, to := at, buffer.Pos{Row: row + 1, Col: 0}
		if row == len(b.Lines)-1 { // the line break to take is the one before
			to = buffer.Pos{Row: row, Col: len(b.Lines[row])}
			if row > 0 {
				from = buffer.Pos{Row: row - 1, Col: len(b.Lines[row-1])}
			}
		}
		b.DeleteRange(from, to)
	})
	// the cursors come with the primary one last, the text in the order of the document
	order := make([]int, len(starts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		return cmp.Or(cmp.Compare(starts[i].Row, starts[j].Row), cmp.Compare(starts[i].Col, starts[j].Col))
	})
	var text strings.Builder
	for _, i := range order {
		text.WriteString(texts[i])
	}
	return append([]Outcome{Copied{Text: text.String(), At: at}}, said(msg.T(dict.Dict.Copied))...)
}

// Paste types text, pasted in one piece, at every cursor of b.
func Paste(b *buffer.Buffer, text string) []Outcome {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	b.ForEachCursor(func() { b.InsertBlock(text) })
	return []Outcome{EndCompletion{}, Follow{Cursor: true}}
}
