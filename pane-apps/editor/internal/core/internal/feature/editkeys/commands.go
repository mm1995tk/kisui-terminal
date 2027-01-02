package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// ctx is what a command sees when it runs.
type ctx struct {
	Shown
	ext      bool // select mode: moves extend the selection
	count    int
	hadCount bool
}

func (c *ctx) repeat(f func()) {
	for i := 0; i < c.count; i++ {
		f()
	}
}

// command is one named command. multi commands run once per cursor
// when there are several. The ones that edit (or begin to: insert mode) do
// nothing in a text that is read-only.
type command struct {
	multi bool
	edits bool
	run   func(s *State, c *ctx) []Outcome
}

// commands maps a Helix command name ("move_char_left") to its action.
// Only the normal-mode movement and editing commands have names; other keys
// are handled by plainKey.
var commands = map[string]command{}

// defaultKeys is the built-in normal-mode keymap: key (as
// Key.String reports it) to command name.
var defaultKeys = map[string]string{}

// IsCommand reports whether name is a command of the modal editing.
func IsCommand(name string) bool {
	_, ok := commands[name]
	return ok
}

func init() {
	register := func(name string, c command, keys []string) {
		commands[name] = c
		for _, k := range keys {
			defaultKeys[k] = name
		}
	}
	// def registers a command that leaves the text as it is, and the keys it has
	// by default; edit registers one that changes it.
	def := func(name string, multi bool, run func(s *State, c *ctx) []Outcome, keys ...string) {
		register(name, command{multi: multi, edits: false, run: run}, keys)
	}
	edit := func(name string, multi bool, run func(s *State, c *ctx) []Outcome, keys ...string) {
		register(name, command{multi: multi, edits: true, run: run}, keys)
	}
	// move registers a movement as move_* (extends in select mode) and
	// extend_* (always extends). names holds the Helix suffixes, e.g.
	// "char_left"; the first one gets the default keys.
	move := func(names []string, f func(c *ctx, ext bool), keys ...string) {
		for i, n := range names {
			var k []string
			if i == 0 {
				k = keys
			}
			def("move_"+n, true, func(s *State, c *ctx) []Outcome { f(c, c.ext); return nil }, k...)
			def("extend_"+n, true, func(s *State, c *ctx) []Outcome { f(c, true); return nil })
		}
	}
	dir := func(d buffer.Move) func(c *ctx, ext bool) {
		return func(c *ctx, ext bool) { c.repeat(func() { c.Buf.MoveCursor(d, ext) }) }
	}
	move([]string{"char_left"}, dir(buffer.Left), "h", "left")
	move([]string{"char_right"}, dir(buffer.Right), "l", "right")
	move([]string{"visual_line_down", "line_down"}, dir(buffer.Down), "j", "down")
	move([]string{"visual_line_up", "line_up"}, dir(buffer.Up), "k", "up")
	word := func(forward bool) func(c *ctx, ext bool) {
		return func(c *ctx, ext bool) { c.repeat(func() { c.Buf.SelectWord(forward, ext) }) }
	}
	move([]string{"next_word_start"}, word(true), "w")
	move([]string{"next_long_word_start"}, word(true), "W")
	move([]string{"prev_word_start"}, word(false), "b")
	move([]string{"prev_long_word_start"}, word(false), "B")
	wordEnd := func(c *ctx, ext bool) {
		if !ext {
			c.Buf.Anchor = nil
		}
		c.repeat(func() { c.Buf.WordEnd(true) })
	}
	move([]string{"next_word_end"}, wordEnd, "e")
	move([]string{"next_long_word_end"}, wordEnd, "E")
	def("goto_line_start", true, func(s *State, c *ctx) []Outcome { c.Buf.MoveCursor(buffer.Home, c.ext); return nil }, "home")
	def("goto_line_end", true, func(s *State, c *ctx) []Outcome { c.Buf.MoveCursor(buffer.End, c.ext); return nil }, "end")
	def("extend_to_line_start", true, func(s *State, c *ctx) []Outcome { c.Buf.MoveCursor(buffer.Home, true); return nil })
	def("extend_to_line_end", true, func(s *State, c *ctx) []Outcome { c.Buf.MoveCursor(buffer.End, true); return nil })

	def("page_up", false, func(s *State, c *ctx) []Outcome { c.Buf.MoveLines(-c.Page, c.ext); return nil }, "pgup", "ctrl+b")
	def("page_down", false, func(s *State, c *ctx) []Outcome { c.Buf.MoveLines(c.Page, c.ext); return nil }, "pgdown", "ctrl+f")
	def("jump_backward", false, func(s *State, c *ctx) []Outcome { return do(JumpBackward) }, "ctrl+o")
	// Ctrl+I arrives as Tab unless the terminal tells them apart.
	def("jump_forward", false, func(s *State, c *ctx) []Outcome { return do(JumpForward) }, "tab", "ctrl+i")
	def("goto_last_line", false, func(s *State, c *ctx) []Outcome {
		from := c.Buf.Cur
		if c.hadCount {
			c.Buf.GotoLine(c.count)
		} else {
			c.Buf.MoveCursor(buffer.DocEnd, c.ext)
		}
		return []Outcome{Leap{From: from}}
	}, "G")

	// --- selection ---
	selectLine := func(s *State, c *ctx) []Outcome { c.repeat(c.Buf.SelectLine); return nil }
	def("extend_line_below", true, selectLine, "x")
	def("extend_to_line_bounds", true, selectLine, "X")
	def("select_all", false, func(s *State, c *ctx) []Outcome { c.Buf.SelectAll(); return nil }, "%")
	def("collapse_selection", true, func(s *State, c *ctx) []Outcome { c.Buf.ClearSelection(); return nil }, ";")
	def("flip_selections", true, func(s *State, c *ctx) []Outcome {
		if c.Buf.Anchor != nil {
			p, q := *c.Buf.Anchor, c.Buf.Cur
			c.Buf.Anchor, c.Buf.Cur = &q, p
		}
		return nil
	}, "alt+;")
	def("select_mode", false, func(s *State, c *ctx) []Outcome {
		if s.mode == Select {
			s.mode = Normal
		} else {
			s.mode = Select
		}
		return nil
	}, "v")
	def("normal_mode", true, func(s *State, c *ctx) []Outcome {
		s.mode = Normal
		c.Buf.ClearSelection()
		return []Outcome{EndCompletion{}}
	}, "esc")
	def("no_op", false, func(s *State, c *ctx) []Outcome { return nil })

	// --- editing ---
	deleteSel := func(yank bool) func(s *State, c *ctx) []Outcome {
		return func(s *State, c *ctx) []Outcome {
			from, to, widened := c.Buf.LineDeleteRange()
			text := c.Buf.DeleteRange(from, to)
			if widened {
				// the removed text starts with the preceding newline; keep the
				// register linewise so "p" pastes whole lines
				text = strings.TrimPrefix(text, "\n") + "\n"
				from = buffer.Pos{Row: from.Row + 1, Col: 0}
			}
			s.mode = Normal
			if yank {
				return s.take(text, from)
			}
			return nil
		}
	}
	edit("delete_selection", true, deleteSel(true), "d")
	edit("delete_selection_noyank", true, deleteSel(false), "alt+d")
	changeSel := func(yank bool) func(s *State, c *ctx) []Outcome {
		return func(s *State, c *ctx) []Outcome {
			b := c.Buf
			from, to := b.SelectionOrChar()
			_, _, selected := b.Selection()
			text := b.DeleteRange(from, to)
			var outs []Outcome
			if yank || !selected {
				outs = s.take(text, from)
			}
			return append(outs, s.enterInsert()...)
		}
	}
	edit("change_selection", true, changeSel(true), "c")
	edit("change_selection_noyank", true, changeSel(false), "alt+c")
	def("yank", true, func(s *State, c *ctx) []Outcome {
		from, to := c.Buf.SelectionOrChar()
		text := c.Buf.TextRange(from, to)
		return append(s.take(text, from), said(msg.T1(dict.Dict.EditingYanked, len([]rune(text))))...)
	}, "y")
	edit("paste_after", true, func(s *State, c *ctx) []Outcome { return Put(c.Buf, s.register, true) }, "p")
	edit("paste_before", true, func(s *State, c *ctx) []Outcome { return Put(c.Buf, s.register, false) }, "P")
	edit("replace_with_yanked", true, func(s *State, c *ctx) []Outcome {
		if from, to, ok := c.Buf.Selection(); ok {
			c.Buf.DeleteRange(from, to)
			c.Buf.InsertBlock(s.register)
		}
		return nil
	}, "R")
	edit("undo", false, func(s *State, c *ctx) []Outcome { c.repeat(func() { c.Buf.Undo() }); return nil }, "u")
	edit("redo", false, func(s *State, c *ctx) []Outcome { c.repeat(func() { c.Buf.Redo() }); return nil }, "U")
	edit("insert_mode", true, func(s *State, c *ctx) []Outcome {
		if from, _, ok := c.Buf.Selection(); ok {
			c.Buf.Cur = from
		}
		c.Buf.ClearSelection()
		return s.enterInsert()
	}, "i")
	edit("append_mode", true, func(s *State, c *ctx) []Outcome {
		b := c.Buf
		if _, e, ok := b.Selection(); ok {
			b.Cur = e
		} else if b.Cur.Col < len(b.Lines[b.Cur.Row]) {
			b.Cur.Col = buffer.NextCol(b.Lines[b.Cur.Row], b.Cur.Col)
		}
		b.ClearSelection()
		return s.enterInsert()
	}, "a")
	edit("insert_at_line_start", true, func(s *State, c *ctx) []Outcome {
		c.Buf.ClearSelection()
		c.Buf.Cur.Col = 0
		c.Buf.MoveCursor(buffer.Home, false)
		return s.enterInsert()
	}, "I")
	edit("insert_at_line_end", true, func(s *State, c *ctx) []Outcome {
		c.Buf.ClearSelection()
		c.Buf.MoveCursor(buffer.End, false)
		return s.enterInsert()
	}, "A")
	edit("open_below", true, func(s *State, c *ctx) []Outcome { c.Buf.OpenLine(true); return s.enterInsert() }, "o")
	edit("open_above", true, func(s *State, c *ctx) []Outcome { c.Buf.OpenLine(false); return s.enterInsert() }, "O")
	edit("repeat_last_insert", false, func(s *State, c *ctx) []Outcome { return s.repeatLastInsert(c) }, ".")
	edit("indent", false, func(s *State, c *ctx) []Outcome { c.repeat(func() { indentLines(c.Buf) }); return nil }, ">")
	edit("unindent", false, func(s *State, c *ctx) []Outcome { c.repeat(c.Buf.Outdent); return nil }, "<")
	edit("join_selections", false, func(s *State, c *ctx) []Outcome { c.Buf.JoinLines(); return nil }, "J")
	edit("switch_case", true, func(s *State, c *ctx) []Outcome { changeCase(c.Buf, "~"); return nil }, "~")
	edit("switch_to_lowercase", true, func(s *State, c *ctx) []Outcome { changeCase(c.Buf, "`"); return nil }, "`")
	edit("switch_to_uppercase", true, func(s *State, c *ctx) []Outcome { changeCase(c.Buf, "alt+`"); return nil }, "alt+`")
	edit("toggle_comments", false, func(s *State, c *ctx) []Outcome { return do(ToggleComment) }, "ctrl+c")
	def("hover", false, func(s *State, c *ctx) []Outcome { return do(Hover) }, "K")
}
