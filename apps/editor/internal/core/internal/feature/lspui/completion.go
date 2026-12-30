package lspui

import (
	"slices"
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// CompletionPopup is the open completion list.
type CompletionPopup struct {
	Buf   *buffer.Buffer // the file it completes in
	start buffer.Pos     // where the word begins that the candidates replace
	All   []lspdata.CompletionItem
	Items []lspdata.CompletionItem // those that match what is typed of the word
	Sel   int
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
		Buf:   b,
		start: r.Start,
		All:   r.Items,
		Items: nil,
		Sel:   0,
		given: false,
	}
	s.Comp = &completionPopup
	s.refilter()
}

// Offer opens the list with items, neither filtered nor sorted: whoever gives them
// has done that, and gives them again after each key. It replaces the text from
// start up to the cursor. The candidate chosen in the list before stays chosen.
// No items close the list.
func (s *State) Offer(b *buffer.Buffer, start buffer.Pos, items []lspdata.CompletionItem) {
	was := s.Comp
	s.Comp = nil
	if len(items) == 0 || leftWord(b, start) {
		return
	}
	sel := 0
	if was != nil && was.Sel > 0 {
		sel = max(0, slices.IndexFunc(items, func(it lspdata.CompletionItem) bool { return it.Label == was.Items[was.Sel].Label }))
	}
	popup := CompletionPopup{Buf: b, start: start, All: items, Items: items, Sel: sel, given: true}
	s.Comp = &popup
}

// Start is the start of what the open list replaces.
func (c *CompletionPopup) Start() buffer.Pos { return c.start }

// refilter brings the open list up to date with what is typed, and closes it
// when nothing matches.
func (s *State) refilter() {
	s.Comp.filter()
	if len(s.Comp.Items) == 0 {
		s.Comp = nil
	}
}

func (c *CompletionPopup) filter() {
	if c.given {
		return
	}
	b := c.Buf
	prefix := ""
	if c.start.Row == b.Cur.Row && c.start.Col <= b.Cur.Col {
		prefix = string(b.Lines[b.Cur.Row][c.start.Col:b.Cur.Col])
	}
	c.Items = filterCompletions(c.Items, c.All, prefix)
	c.Sel = clamp(c.Sel, 0, max(0, len(c.Items)-1))
}

// Completing reports whether the completion list is open and can be used on b,
// the file shown: it is that file's, with the cursor still on its word.
// Something other than typing (shj point, the IDE connection's openFile, ...)
// may have moved the cursor away; such a list is not drawn, and goes at the
// next key.
func (s *State) Completing(b *buffer.Buffer) bool {
	return s.Comp != nil && b != nil && b == s.Comp.Buf && !leftWord(b, s.Comp.start)
}

// CompletionTyped keeps the open list in step with a typed rune: one that
// belongs to a word narrows it, any other closes it. taken is false when there
// is no list left that the rune was for, so that it may open a new one.
func (s *State) CompletionTyped(r rune) (taken bool) {
	if s.Comp == nil {
		return false
	}
	if !isIdent(r) {
		s.Comp = nil
		return false
	}
	s.refilter()
	return true
}

// CompletionErased keeps the open list in step with a character taken away
// before the cursor.
func (s *State) CompletionErased() {
	if s.Comp == nil {
		return
	}
	if leftWord(s.Comp.Buf, s.Comp.start) {
		s.Comp = nil
		return
	}
	s.refilter()
}

// Move moves the selection by d candidates, around the ends.
func (c *CompletionPopup) Move(d int) { c.Sel = (c.Sel + d + len(c.Items)) % len(c.Items) }

// Select selects the candidate i of all of them, if there is one.
func (c *CompletionPopup) Select(i int) bool {
	if i < 0 || i >= len(c.Items) {
		return false
	}
	c.Sel = i
	return true
}

// AcceptCompletion closes the list to insert the selected candidate.
func (s *State) AcceptCompletion() []Outcome {
	c := s.Comp
	s.Comp = nil
	if c == nil || len(c.Items) == 0 {
		return nil
	}
	it := c.Items[c.Sel]
	b := c.Buf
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
	return []Outcome{Insert{Start: start, Text: text, Snippet: it.InsertTextFormat == 2}}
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
	n := min(len(c.Items), h, maxShown)
	top = max(0, c.Sel-n+1)
	return top, c.Items[top : top+n]
}

// KindName is the short name of an LSP CompletionItemKind, "" when it has none.
func KindName(kind int) string { return completionKinds[kind] }
