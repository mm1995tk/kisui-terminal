package lspui

import (
	"slices"
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// CompletionPopup is the open completion list.
type CompletionPopup struct {
	buf   *buffer.Buffer // the file it completes in
	start buffer.Pos     // where the word begins that the candidates replace
	all   []lspdata.CompletionItem
	items []lspdata.CompletionItem // those that match what is typed of the word
	sel   int
	given bool // the candidates are shown as they were given (Offer)
}

// CompletionReply is the language server's completion list for the word that
// begins at Start in Buf.
type CompletionReply struct {
	Buf   *buffer.Buffer
	Start buffer.Pos
	Items []lspdata.CompletionItem
}

// TakeCompletion opens the completion list of the reply r. b is the file shown
// (nil: none) and inserting whether text is being typed into it. The reply is
// dropped when the cursor has left the word it was asked at (shj point moved
// it, for one): the list would replace from there to the cursor.
func (s *State) TakeCompletion(r CompletionReply, b *buffer.Buffer, inserting bool) {
	if b == nil || b != r.Buf || !inserting || len(r.Items) == 0 || leftWord(b, r.Start) {
		return
	}
	completionPopup := CompletionPopup{
		buf:   b,
		start: r.Start,
		all:   r.Items,
		items: nil,
		sel:   0,
		given: false,
	}
	s.comp = &completionPopup
	s.refilter()
}

// Offer opens the list with items, neither filtered nor sorted: whoever gives them
// has done that, and gives them again after each key. It replaces the text from
// start up to the cursor. The candidate chosen in the list before stays chosen.
// No items close the list.
func (s *State) Offer(b *buffer.Buffer, start buffer.Pos, items []lspdata.CompletionItem) {
	was := s.comp
	s.comp = nil
	if len(items) == 0 || leftWord(b, start) {
		return
	}
	sel := 0
	if was != nil && was.sel > 0 {
		sel = max(0, slices.IndexFunc(items, func(it lspdata.CompletionItem) bool { return it.Label == was.items[was.sel].Label }))
	}
	popup := CompletionPopup{buf: b, start: start, all: items, items: items, sel: sel, given: true}
	s.comp = &popup
}

// Start is the start of what the open list replaces.
func (c *CompletionPopup) Start() buffer.Pos { return c.start }

// Items is the candidates that match what is typed of the word.
func (c *CompletionPopup) Items() []lspdata.CompletionItem { return c.items }

// Sel is the candidate that is chosen, by its place in Items.
func (c *CompletionPopup) Sel() int { return c.sel }

// refilter brings the open list up to date with what is typed, and closes it
// when nothing matches.
func (s *State) refilter() {
	s.comp.filter()
	if len(s.comp.items) == 0 {
		s.comp = nil
	}
}

func (c *CompletionPopup) filter() {
	if c.given {
		return
	}
	b := c.buf
	prefix := ""
	if c.start.Row == b.Cur.Row && c.start.Col <= b.Cur.Col {
		prefix = string(b.Lines[b.Cur.Row][c.start.Col:b.Cur.Col])
	}
	c.items = filterCompletions(c.items, c.all, prefix)
	c.sel = clamp(c.sel, 0, max(0, len(c.items)-1))
}

// Completing reports whether the completion list is open and can be used on b,
// the file shown: it is that file's, with the cursor still on its word.
// Something other than typing (shj point, the IDE connection's openFile, ...)
// may have moved the cursor away; such a list is not drawn, and goes at the
// next key.
func (s *State) Completing(b *buffer.Buffer) bool {
	return s.comp != nil && b != nil && b == s.comp.buf && !leftWord(b, s.comp.start)
}

// CompletionTyped keeps the open list in step with a typed rune: one that
// belongs to a word narrows it, any other closes it. taken is false when there
// is no list left that the rune was for, so that it may open a new one.
func (s *State) CompletionTyped(r rune) (taken bool) {
	if s.comp == nil {
		return false
	}
	if !isIdent(r) {
		s.comp = nil
		return false
	}
	s.refilter()
	return true
}

// CompletionErased keeps the open list in step with a character taken away
// before the cursor.
func (s *State) CompletionErased() {
	if s.comp == nil {
		return
	}
	if leftWord(s.comp.buf, s.comp.start) {
		s.comp = nil
		return
	}
	s.refilter()
}

// CompletionOpen reports whether there is a completion list, also one that is not
// drawn because the cursor has left its word (Completing).
func (s *State) CompletionOpen() bool { return s.comp != nil }

// Completion is the completion list, nil when there is none.
func (s *State) Completion() *CompletionPopup { return s.comp }

// CloseCompletion closes the completion list.
func (s *State) CloseCompletion() { s.comp = nil }

// CompletionKey handles a key while there is a completion list. b is the file shown
// (nil: none). handled is false when the key goes on to what is under the list, as
// Esc does.
func (s *State) CompletionKey(key string, b *buffer.Buffer) (outs []Outcome, handled bool) {
	switch {
	case s.comp == nil:
		return nil, false
	case !s.Completing(b):
		// Something other than typing moved the cursor: the list would replace from
		// where it was opened to the cursor. It goes, and the key goes on.
		s.comp = nil
		return nil, false
	}
	switch key {
	case "up", "ctrl+k", "ctrl+p", "shift+tab":
		s.comp.move(-1)
		return nil, true
	case "down", "ctrl+j", "ctrl+n":
		s.comp.move(1)
		return nil, true
	case "tab", "enter":
		if in, ok := s.AcceptCompletion(); ok {
			outs = []Outcome{in}
		}
		return outs, true
	case "esc":
		s.comp = nil
	}
	return nil, false
}

// PickCompletion closes the list to insert the candidate i of all of them, if the
// list can be used on b, the file shown (nil: none), and has one there.
func (s *State) PickCompletion(i int, b *buffer.Buffer) (in Insert, ok bool) {
	if !s.Completing(b) || i < 0 || i >= len(s.comp.items) {
		return in, false
	}
	s.comp.sel = i
	return s.AcceptCompletion()
}

// move moves the selection by d candidates, around the ends.
func (c *CompletionPopup) move(d int) { c.sel = (c.sel + d + len(c.items)) % len(c.items) }

// AcceptCompletion closes the list to insert the selected candidate, if there is one.
func (s *State) AcceptCompletion() (in Insert, ok bool) {
	c := s.comp
	s.comp = nil
	if c == nil || len(c.items) == 0 {
		return in, false
	}
	it := c.items[c.sel]
	b := c.buf
	start := c.start
	text := it.InsertText
	if text == "" {
		text = it.Label
	}
	if it.TextEdit != nil {
		start = lspdata.PosIn(b, it.TextEdit.Range.Start)
		text = it.TextEdit.NewText
	}
	if b.Cur.Less(start) {
		start = b.Cur
	}
	return Insert{Start: start, Text: text, Snippet: it.InsertTextFormat == 2}, true
}

// filterCompletions is the candidates of all that the typed prefix matches,
// into items (reused): those whose filter text starts with the prefix first,
// then those that contain it, each in the server's order.
func filterCompletions(items, all []lspdata.CompletionItem, prefix string) []lspdata.CompletionItem {
	prefix = strings.ToLower(prefix)
	items = items[:0]
	for _, it := range all {
		key := it.FilterText
		if key == "" {
			key = it.Label
		}
		if strings.HasPrefix(strings.ToLower(key), prefix) || (prefix != "" && strings.Contains(strings.ToLower(key), prefix)) {
			items = append(items, it)
		}
	}
	isPrefix := func(it lspdata.CompletionItem) bool {
		key := it.FilterText
		if key == "" {
			key = it.Label
		}
		return strings.HasPrefix(strings.ToLower(key), prefix)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if pi, pj := isPrefix(items[i]), isPrefix(items[j]); pi != pj {
			return pi
		}
		ki, kj := items[i].SortText, items[j].SortText
		if ki == "" {
			ki = items[i].Label
		}
		if kj == "" {
			kj = items[j].Label
		}
		return ki < kj
	})
	return items
}

// leftWord reports whether the cursor of b has left the word a completion was
// asked for at start: it is before start or on another line. A list is only
// shown, kept and accepted while it has not.
func leftWord(b *buffer.Buffer, start buffer.Pos) bool {
	return b.Cur.Less(start) || b.Cur.Row != start.Row
}

var completionKinds = map[int]string{
	1: "text", 2: "method", 3: "func", 4: "ctor", 5: "field", 6: "var", 7: "class", 8: "iface",
	9: "module", 10: "prop", 12: "value", 13: "enum", 14: "keyword", 15: "snippet", 21: "const", 22: "struct", 25: "type",
}

// maxShown is the most candidates shown at once.
const maxShown = 10

// InView is the candidates shown when there is room for h of them: those from
// top on, so that the selected one is among them.
func (c *CompletionPopup) InView(h int) (top int, items []lspdata.CompletionItem) {
	n := min(len(c.items), h, maxShown)
	top = max(0, c.sel-n+1)
	return top, c.items[top : top+n]
}

// KindName is the short name of an LSP CompletionItemKind, "" when it has none.
func KindName(kind int) string { return completionKinds[kind] }
