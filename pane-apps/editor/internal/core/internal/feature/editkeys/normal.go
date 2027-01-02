package editkeys

import (
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Key handles a key pressed while on is shown and has the keys.
func (s *State) Key(k keys.Key, on Shown) []Outcome {
	if k.String() == "esc" {
		s.lit = lit{doc: nil, ver: 0} // the matches of a search are not shown any more
	}
	if s.mode == Insert {
		return s.insertKey(k, on)
	}
	// the z prefix alone must not pull the view back to the cursor
	outs := []Outcome{Follow{Cursor: s.pending != "" || k.String() != "z"}}
	return append(outs, s.commandKey(k, on)...)
}

// commandKey handles a key in normal and select mode: one of a sequence, a
// digit of a count, a key that is bound, or one of the keys that cannot be.
func (s *State) commandKey(k keys.Key, on Shown) []Outcome {
	b, key := on.Buf, k.String()
	if s.InSpaceTree() {
		return []Outcome{SpaceKey{Key: key}}
	}
	if s.pending != "" {
		p := s.pending
		s.pending = ""
		if strings.Contains("ftFTr", p) || p == "g" && strings.Contains("hls", key) || p == "m i" || p == "m a" {
			var outs []Outcome
			b.ForEachCursor(func() { outs = append(outs, s.pendingKey(p, k, on)...) })
			return outs
		}
		return s.pendingKey(p, k, on)
	}

	if isDigit(key) && (key != "0" || s.count > 0) {
		s.count = s.count*10 + int(key[0]-'0')
		return nil
	}
	hadCount := s.count > 0
	count := max(1, s.count)
	s.count = 0

	km, ext := s.keymap.normal, s.mode == Select
	if ext {
		km = s.keymap.sel
	}
	if bd, ok := km[key]; ok {
		return s.run(bd, on, ext, count, hadCount)
	}
	return s.plainKey(k, on, count, hadCount)
}

// plainKey handles the keys of normal and select mode that run no named
// command.
func (s *State) plainKey(k keys.Key, on Shown, count int, hadCount bool) []Outcome {
	b, ext := on.Buf, s.mode == Select
	switch key := k.String(); key {
	// --- cursors ---
	case "C", "alt+C":
		dir := 1
		if key == "alt+C" {
			dir = -1
		}
		for range count {
			b.CopySelection(dir)
		}
	case ",":
		b.ClearExtra()
	case "s":
		if _, _, ok := b.Selection(); !ok && !b.HasExtra() {
			return said(msg.T(dict.Dict.EditingSelectFirst))
		}
		return []Outcome{Prompt{Kind: key}}

	// --- the view ---
	case "\\":
		// \ only switches how the line numbers are counted: the view stays where
		// it is, also with the cursor out of it (scrolled away with the wheel).
		// When the user bound \, its command follows the cursor.
		return append([]Outcome{Follow{Cursor: false}}, do(FlipLineNumbers)...)
	case "alt+pgup": // the cursor stays
		return do(ScrollLeft)
	case "alt+pgdown":
		return do(ScrollRight)

	// --- movement ---
	case "ctrl+u", "ctrl+d", "ctrl+alt+u", "ctrl+alt+d":
		dir := 1
		if strings.HasSuffix(key, "u") {
			dir = -1
		}
		if !b.HasExtra() {
			return s.halfPage(dir, k, on)
		}
		if !strings.Contains(key, "alt") {
			b.MoveLines(dir*on.Page/2, ext)
		}

	// --- search ---
	case "/":
		return do(Find)
	case "?":
		return do(FindBackward)
	case "n", "N":
		return append([]Outcome{Leap{From: b.Cur}}, s.Next(b, key == "N")...)
	case "*":
		if text := b.SelectedText(); text != "" && !strings.Contains(text, "\n") {
			s.search = match.New(match.Cond{Text: text, Case: false, Word: false, Regex: false})
			return []Outcome{Leap{From: b.Cur}, s.Found(b)}
		}

	// --- prefixes ---
	case "g":
		if hadCount {
			from := b.Cur
			b.GotoLine(count)
			return []Outcome{Leap{From: from}}
		}
		s.pending = key
	case "m", "]", "[", "f", "t", "F", "T", "r", "z":
		s.pending = key
	case "space":
		s.pending = " "
	}
	return nil
}

// pendingKey handles the key that follows the keys p of a sequence.
func (s *State) pendingKey(p string, k keys.Key, on Shown) []Outcome {
	b, key, ext := on.Buf, k.String(), s.mode == Select
	single := utf8.RuneCountInString(keys.Typed(k)) == 1
	r, _ := utf8.DecodeRuneInString(key)
	if key == "space" {
		r = ' '
	}
	switch p {
	case "z": // scroll sideways, the cursor stays
		switch key {
		case "h", "left":
			return do(ScrollLeft)
		case "l", "right":
			return do(ScrollRight)
		}
	case "g":
		return gotoKey(key, on, ext)
	case "m":
		switch key {
		case "m":
			b.MatchBracket(ext)
		case "i", "a":
			s.pending = "m " + key // wait for the text object
		}
	case "m i", "m a":
		if single && !b.SelectTextObject(r, p == "m a") {
			return said(msg.T1(dict.Dict.EditingNotFoundC, r))
		}
		s.Pick(b)
	case "]":
		switch key {
		case "d":
			return do(NextDiagnostic)
		case "m":
			return do(NextMark)
		}
	case "[":
		switch key {
		case "d":
			return do(PrevDiagnostic)
		case "m":
			return do(PrevMark)
		}
	case "f", "t", "F", "T":
		if single {
			if !ext {
				b.Anchor = nil
			}
			if !b.FindChar(r, p == "f" || p == "t", p == "t" || p == "T", true) {
				return said(msg.T1(dict.Dict.EditingNotFoundC, r))
			}
		}
	case "r":
		if single {
			b.ReplaceChars(r)
		} else if key == "enter" {
			b.ReplaceChars('\n')
		}
	}
	return nil
}

// gotoKey handles the key that follows g.
func gotoKey(key string, on Shown, ext bool) []Outcome {
	b, from := on.Buf, on.Buf.Cur
	switch key {
	case "g":
		b.MoveCursor(buffer.DocStart, ext)
		return []Outcome{Leap{From: from}}
	case "e":
		b.MoveCursor(buffer.DocEnd, ext)
		b.Cur.Col = 0
		return []Outcome{Leap{From: from}}
	case "h":
		b.Cur.Col = 0
		b.SetCursor(b.Cur.Row, 0, ext)
	case "l":
		b.MoveCursor(buffer.End, ext)
	case "s":
		b.SetCursor(b.Cur.Row, 0, ext)
		b.MoveCursor(buffer.Home, ext)
	case "d":
		return do(Definition)
	case "r":
		return do(References)
	case "a":
		return do(LastFile)
	case "t":
		b.SetCursor(b.ScrollRow, 0, ext)
	case "b":
		b.SetCursor(on.LineAt(on.Rows-1), 0, ext)
	case "c":
		b.SetCursor(on.LineAt(on.Rows/2), 0, ext)
	}
	return nil
}
