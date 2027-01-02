package editkeys

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// insertCommands are the commands that enter insert mode; "." repeats the
// last of them together with the keys typed until Esc.
var insertCommands = map[string]bool{
	"insert_mode": true, "append_mode": true, "insert_at_line_start": true, "insert_at_line_end": true,
	"open_below": true, "open_above": true, "change_selection": true, "change_selection_noyank": true,
}

// dotRepeat is what "." repeats: the last insert, the one being recorded until
// Esc, and the one "." is repeating now (then nothing is recorded).
type dotRepeat struct {
	last *insertRecord
	rec  *insertRecord
	play *replay
}

// insertRecord is one insert: the command that began it and what followed.
type insertRecord struct {
	bd       binding
	count    int
	hadCount bool
	steps    []insertStep
}

// insertStep is a key typed in insert mode, or a completion that was accepted
// (it replaces the back characters before the cursor with text).
type insertStep struct {
	key        keys.Key
	completion bool
	text       string
	back       int
}

// replay is an insert being repeated. It goes on step by step (PlayOn), as a
// step may do something out of the buffer that the next one depends on.
type replay struct {
	insert *insertRecord
	next   int            // the step to repeat next; the one after the last is Esc
	buf    *buffer.Buffer // where "." was pressed
}

func (s *State) enterInsert() []Outcome {
	s.dot.rec = nil
	s.mode = Insert
	return nil
}

// Record adds the key of r to the insert being recorded. The record is
// complete when the key left insert mode.
func (s *State) Record(r Record) {
	switch {
	case s.dot.rec == nil:
	case s.mode == Insert:
		s.dot.rec.steps = append(s.dot.rec.steps, insertStep{key: r.Key, completion: false, text: "", back: 0})
	default:
		s.dot.last, s.dot.rec = s.dot.rec, nil
	}
}

// InsertCompletion puts text, an accepted completion, in place of the text of b
// from start to the cursor, as a step that "." repeats.
func (s *State) InsertCompletion(b *buffer.Buffer, start buffer.Pos, text string) {
	if r := s.dot.rec; r != nil && s.dot.play == nil && start.Row == b.Cur.Row {
		r.steps = append(r.steps, insertStep{
			completion: true,
			text:       text,
			back:       b.Cur.Col - start.Col,
			key: keys.Key{
				Code:        0,
				ShiftedCode: 0,
				BaseCode:    0,
				Text:        "",
				Mod:         0,
				Repeat:      false,
			},
		})
	}
	b.SelectRange(start, b.Cur)
	b.InsertBlock(text)
}

// repeatLastInsert replays the last insert: the command that entered insert
// mode, the keys typed, and Esc. Nothing happens before the first insert.
func (s *State) repeatLastInsert(c *ctx) []Outcome {
	r := s.dot.last
	if r == nil || s.dot.play != nil {
		return nil
	}
	p := replay{insert: r, next: 0, buf: c.Buf}
	s.dot.play = &p
	return append(s.run(r.bd, c.Shown, c.ext, r.count, r.hadCount), PlayOn{})
}

// PlayOn repeats the next step of what "." repeats, in the text shown now. It
// ends early when a step has left insert mode.
func (s *State) PlayOn(on Shown) []Outcome {
	p := s.dot.play
	if p == nil {
		return nil
	}
	i := p.next
	p.next++
	if s.mode != Insert || i > len(p.insert.steps) {
		s.dot.play = nil
		return nil
	}
	if i == len(p.insert.steps) {
		esc := keys.Key{
			Code:        keys.KeyEscape,
			ShiftedCode: 0,
			BaseCode:    0,
			Text:        "",
			Mod:         0,
			Repeat:      false,
		}
		return append(s.insertKey(esc, on), PlayOn{})
	}
	st := p.insert.steps[i]
	if !st.completion {
		return append(s.insertKey(st.key, on), PlayOn{})
	}
	b := p.buf
	b.ForEachCursor(func() {
		from := b.Cur
		from.Col = max(0, from.Col-st.back)
		b.SelectRange(from, b.Cur)
		b.InsertBlock(st.text)
	})
	return []Outcome{Follow{Cursor: true}, PlayOn{}}
}
