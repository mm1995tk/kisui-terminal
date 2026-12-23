package core

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// EditMode is the Helix mode: normal, insert or select.
type EditMode int

const (
	ModeNormal EditMode = iota
	ModeInsert
	ModeSelect
)

func (m EditMode) label() string {
	switch m {
	case ModeInsert:
		return "INS"
	case ModeSelect:
		return "SEL"
	case ModeNormal:
		// handled after the switch
	}
	return "NOR"
}

// fullPreviewKey reports whether a key may run while the Markdown preview
// fills the editor area: scrolling, counts, the leader and command line, and
// ctrl chords. Anything else would edit a buffer that is not visible.
func (a *Core) fullPreviewKey(key string) bool {
	if a.Helix.InSpaceTree() {
		return a.spaceKeyAllowed(key) // the tree hides the rows that would edit the hidden buffer
	}
	if a.Helix.Pending != "" {
		return a.Helix.Pending == "g"
	}
	if bd, ok := a.Helix.keymap.normal[key]; ok && helixCommands[bd.name].leaf {
		return true // the leaf checks its own conditions (usable), so a hidden buffer is not edited
	}
	switch key {
	case "j", "k", "up", "down", "G", "g", "pgup", "pgdown", "esc", ":", "space":
		return true
	}
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		return true
	}
	return strings.HasPrefix(key, "ctrl+")
}

// HandleHelixKey implements Helix-style modal editing for text tabs.
func (a *Core) HandleHelixKey(in keys.Key) []Effect {
	t := a.Cur()
	if t == nil || t.Kind() != TabText {
		return nil
	}
	if a.FullPreview(t) {
		a.Helix.Mode = ModeNormal // e.g. after switching back to this tab from insert mode
		if !a.fullPreviewKey(in.String()) {
			a.Helix.Pending, a.Helix.count = "", 0
			a.Status.InfoText(msg.T("app.fullpreview"))
			return nil
		}
	}
	if a.Helix.Mode == ModeInsert {
		return a.handleInsertKey(in)
	}
	b := t.Buf
	key := in.String()
	a.Follow = a.Helix.Pending != "" || key != "z" // the z prefix alone must not pull the view back to the cursor
	ext := a.Helix.Mode == ModeSelect

	// pending multi-key sequences
	if a.Helix.InSpaceTree() {
		return a.spaceKey(key)
	}
	if a.Helix.Pending != "" {
		p := a.Helix.Pending
		a.Helix.Pending = ""
		if b.HasExtra() && (strings.Contains("ftFTr", p) || p == "g" && strings.Contains("hls", key) || p == "m i" || p == "m a") {
			var cmd []Effect
			b.ForEachCursor(func() { cmd = a.helixPending(p, key, in) })
			return cmd
		}
		return a.helixPending(p, key, in)
	}

	// counts
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' && (key != "0" || a.Helix.count > 0) {
		a.Helix.count = a.Helix.count*10 + int(key[0]-'0')
		return nil
	}
	hadCount := a.Helix.count > 0
	count := max(1, a.Helix.count)
	a.Helix.count = 0

	km := a.Helix.keymap.normal
	if ext {
		km = a.Helix.keymap.sel
	}
	if bd, ok := km[key]; ok {
		return a.runBinding(bd, b, ext, count, hadCount)
	}

	switch key {
	case "C", "alt+C":
		dir := 1
		if key == "alt+C" {
			dir = -1
		}
		for range count {
			b.CopySelection(dir)
		}
		return nil
	case ",":
		b.ClearExtra()
		return nil
	case "s":
		if _, _, ok := b.Selection(); !ok && !b.HasExtra() {
			a.Status.InfoText(msg.T("helix.selectfirst"))
			return nil
		}
		return a.Cmd.open("s", a.CurText())
	}

	if key == string(lineFlipKey) {
		// \ only switches how the line numbers are counted: the view stays where
		// it is, also with the cursor out of it (scrolled away with the wheel).
		// A key the user bound to \ is handled above and follows the cursor.
		a.Follow = false
		a.flipLineNumbers()
		return nil
	}

	if (key == "ctrl+d" || key == "ctrl+u" || key == "ctrl+alt+d" || key == "ctrl+alt+u") && !b.HasExtra() {
		dir := 1
		if key == "ctrl+u" || key == "ctrl+alt+u" {
			dir = -1
		}
		return a.halfPage(b, dir, ext, in)
	}

	return a.helixNormalKey(b, key, ext, count, hadCount)
}

func (a *Core) helixNormalKey(b *buffer.Buffer, key string, ext bool, count int, hadCount bool) []Effect {
	switch key {
	// --- movement ---
	case "alt+pgup", "alt+pgdown": // scroll sideways; the cursor stays
		dir := 1
		if key == "alt+pgup" {
			dir = -1
		}
		a.scrollHalfScreen(a.Cur(), dir)
	case "ctrl+u":
		b.MoveLines(-a.PageSize()/2, ext)
	case "ctrl+d":
		b.MoveLines(a.PageSize()/2, ext)

	// --- search ---
	case "/", "?":
		return a.Cmd.open(key, a.CurText())
	case "n":
		a.pushJump()
		a.searchNext(false)
	case "N":
		a.pushJump()
		a.searchNext(true)
	case "*":
		if s := b.SelectedText(); s != "" && !strings.Contains(s, "\n") {
			a.pushJump()
			a.Helix.lastSearch = s
			a.Status.Info("helix.search", s)
		}

	// --- prefixes ---
	case "g", "m", "]", "[", "f", "t", "F", "T", "r", "z", "space":
		a.Helix.Pending = key
		if key == "space" {
			a.Helix.Pending = " "
		}
		if hadCount && key == "g" {
			a.pushJump()
			b.GotoLine(count)
			a.Helix.Pending = ""
		}
		return nil
	}
	return nil
}

// PageSize is how many rows a page scroll moves.
func (a *Core) PageSize() int { return max(1, a.EditRows()-2) }

func (hx *HelixState) enterInsert() []Effect {
	hx.dot.rec = nil
	hx.Mode = ModeInsert
	return nil
}

func (a *Core) helixPending(p, key string, msg keys.Key) []Effect {
	t := a.Cur()
	b := t.Buf
	ext := a.Helix.Mode == ModeSelect
	ch := []rune(key)
	single := utf8.RuneCountInString(Typed(msg)) == 1
	var r rune
	if key == "space" {
		r = ' '
	} else if len(ch) > 0 {
		r = ch[0]
	}
	switch p {
	case "z": // view: scroll sideways, the cursor stays
		switch key {
		case "h", "left":
			a.scrollHalfScreen(t, -1)
		case "l", "right":
			a.scrollHalfScreen(t, 1)
		}
	case "g":
		switch key {
		case "g":
			a.pushJump()
			b.MoveCursor(buffer.DocStart, ext)
		case "e":
			a.pushJump()
			b.MoveCursor(buffer.DocEnd, ext)
			b.Cur.Col = 0
		case "h":
			b.Cur.Col = 0
			b.SetCursor(b.Cur.Row, 0, ext)
		case "l":
			b.MoveCursor(buffer.End, ext)
		case "s":
			b.SetCursor(b.Cur.Row, 0, ext)
			b.MoveCursor(buffer.Home, ext)
		case "d":
			return a.gotoDefinition()
		case "r":
			return a.references()
		case "a":
			a.SwitchLast()
		case "t":
			b.SetCursor(b.ScrollRow, 0, ext)
		case "b":
			b.SetCursor(a.screenLine(b, a.EditRows()-1), 0, ext)
		case "c":
			b.SetCursor(a.screenLine(b, a.EditRows()/2), 0, ext)
		}
	case "m":
		switch key {
		case "m":
			b.MatchBracket(ext)
		case "i", "a":
			a.Helix.Pending = "m " + key // wait for the text object
		}
	case "m i", "m a":
		if single && !b.SelectTextObject(r, p == "m a") {
			a.Status.Info("helix.notfoundc", r)
		}
	case "]":
		switch key {
		case "d":
			return a.gotoDiagnostic(1)
		case "m":
			return a.gotoMark(1)
		}
	case "[":
		switch key {
		case "d":
			return a.gotoDiagnostic(-1)
		case "m":
			return a.gotoMark(-1)
		}
	case "f", "t", "F", "T":
		if single {
			if !ext {
				b.Anchor = nil
			}
			if !b.FindChar(r, p == "f" || p == "t", p == "t" || p == "T", true) {
				a.Status.Info("helix.notfoundc", r)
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

func (a *Core) handleInsertKey(msg keys.Key) []Effect {
	cmd := a.insertKey(msg)
	if a.Helix.dot.rec != nil && !a.Helix.dot.replaying {
		if a.Helix.Mode == ModeInsert {
			a.Helix.dot.rec.steps = append(a.Helix.dot.rec.steps, insertStep{
				key:        msg,
				completion: false,
				text:       "",
				back:       0,
			})
		} else {
			a.Helix.dot.last, a.Helix.dot.rec = a.Helix.dot.rec, nil // left insert mode: the record is complete
		}
	}
	return cmd
}

func (a *Core) insertKey(msg keys.Key) []Effect {
	t := a.Cur()
	b := t.Buf
	if bd, ok := a.Helix.keymap.insert[msg.String()]; ok {
		return a.runBinding(bd, b, false, 1, false)
	}
	switch msg.String() {
	case "esc":
		a.Helix.Mode = ModeNormal
		a.LspUI.Comp = nil
		b.ForEachCursor(b.ClearSelection)
		return nil
	case "ctrl+x", "ctrl+space":
		return a.completion()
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
	return a.handleEditorKey(msg)
}

func (a *Core) paste(b *buffer.Buffer, text string, after bool) {
	if text == "" {
		return
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
		if e.Col < len(b.Lines[e.Row]) {
			e.Col++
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
	a.Follow = true
}

func (a *Core) indentLines(b *buffer.Buffer, in bool) func() {
	return func() {
		if !in {
			b.Outdent()
			return
		}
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
}

func (a *Core) changeCase(b *buffer.Buffer, key string) {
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

func (a *Core) searchNext(backward bool) {
	t := a.Cur()
	if t == nil || t.Kind() != TabText || a.Helix.lastSearch == "" {
		return
	}
	if a.Helix.searchBackward {
		backward = !backward
	}
	b := t.Buf
	from := b.Cur
	if s, _, ok := b.Selection(); ok && backward {
		from = s
	}
	p, ok := b.Find(a.Helix.lastSearch, from, backward)
	if !ok {
		a.Status.Fail(msg.ErrOf(msg.T("app.notfound").Add(a.Helix.lastSearch)))
		return
	}
	if a.Helix.Mode == ModeSelect && b.Anchor != nil {
		b.Cur = buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(a.Helix.lastSearch))}
	} else {
		b.SelectRange(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(a.Helix.lastSearch))})
	}
	a.Follow = true
}

type errString string

func (e errString) Error() string { return string(e) }

// BufferPicker lists open tabs (Helix "Space b").
func (a *Core) BufferPicker() []Effect {
	items := make([]PaletteItem, len(a.Tabs))
	for i, t := range a.Tabs {
		label := t.Title()
		if t.dirty() {
			label += " ●"
		}
		items[i] = PaletteItem{
			Label:   msg.S(label),
			Detail:  msg.S(cells.Visible(a.Rel(t.Path()))),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("helix.buffers"), items, func(i int) []Effect {
		a.pushJump()
		a.showInPane(i)
		return a.SetFocus(FocusEditor)
	})
}

// selectMatches turns the selections into one cursor per match of the
// regular expression pattern (Helix "s").
func (a *Core) selectMatches(pattern string) {
	t := a.CurText()
	if t == nil || pattern == "" {
		return
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		a.Status.Fail(err)
		return
	}
	if err := t.Buf.SelectMatches(re); err != nil {
		a.Status.Fail(err)
		return
	}
	a.Helix.Mode = ModeNormal
	a.Follow = true
	a.Status.Info("helix.cursors", len(t.Buf.Extra())+1)
}

// cursorCell is where a cursor is drawn: Helix draws it on the last
// selected character when the selection extends forwards.
func (hx *HelixState) cursorCell(b *buffer.Buffer, anchor *buffer.Pos, cur buffer.Pos) buffer.Pos {
	if hx.Mode == ModeInsert || anchor == nil || !anchor.Less(cur) {
		return cur
	}
	if cur.Col > 0 {
		cur.Col--
	} else if cur.Row > 0 {
		cur.Row--
		cur.Col = len(b.Lines[cur.Row])
	}
	return cur
}
