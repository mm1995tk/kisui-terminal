package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// insertKey handles a key in insert mode.
func (s *State) insertKey(k keys.Key, on Shown) []Outcome {
	outs := s.typeKey(k, on)
	if s.dot.rec != nil && s.dot.play == nil {
		outs = append(outs, Record{Key: k})
	}
	return outs
}

func (s *State) typeKey(k keys.Key, on Shown) []Outcome {
	b := on.Buf
	if bd, ok := s.keymap.insert[k.String()]; ok {
		return s.run(bd, on, false, 1, false)
	}
	switch k.String() {
	case "esc":
		s.Mode = Normal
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
	switch k.String() {
	case "left", "right", "up", "down", "shift+left", "shift+right", "shift+up", "shift+down",
		"home", "end", "shift+home", "shift+end", "ctrl+left", "ctrl+right", "alt+b", "alt+f",
		"ctrl+shift+left", "ctrl+shift+right", "enter", "tab", "backspace", "ctrl+h", "delete", "space":
		return true
	}
	return false
}

// modeless is the editing without modes that insert mode has: it types, moves
// and deletes as editors without modes do.
func modeless(k keys.Key, on Shown) []Outcome {
	b := on.Buf
	switch k.String() {
	case "alt+left":
		return do(JumpBackward)
	case "alt+right":
		return do(JumpForward)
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
	case "ctrl+a":
		b.SelectAll()
	case "ctrl+c":
		text := b.SelectedText()
		at, _, _ := b.Selection()
		if text == "" {
			text, at = string(b.Lines[b.Cur.Row])+"\n", buffer.Pos{Row: b.Cur.Row, Col: 0}
		}
		return append([]Outcome{Copied{Text: text, At: at}}, said(msg.T(dict.Dict.Copied))...)
	case "ctrl+v":
		return do(PasteClipboard)
	case "ctrl+f":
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

// Paste types text, pasted in one piece, at every cursor of b.
func Paste(b *buffer.Buffer, text string) []Outcome {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	b.ForEachCursor(func() { b.InsertBlock(text) })
	return []Outcome{EndCompletion{}, Follow{Cursor: true}}
}
