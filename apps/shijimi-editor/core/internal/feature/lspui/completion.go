package lspui

import (
	"sort"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// FilterCompletions is the candidates of all that the typed prefix matches,
// into items (reused): those whose filter text starts with the prefix first,
// then those that contain it, each in the server's order.
func FilterCompletions(items, all []lsp.CompletionItem, prefix string) []lsp.CompletionItem {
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
	isPrefix := func(it lsp.CompletionItem) bool {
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

// LeftCompletionWord reports whether the cursor of b has left the word a
// completion was asked for at start: it is before start or on another line. A
// popup is only shown, kept and accepted while it has not.
func LeftCompletionWord(b *buffer.Buffer, start buffer.Pos) bool {
	return b.Cur.Less(start) || b.Cur.Row != start.Row
}

var completionKinds = map[int]string{
	1: "text", 2: "method", 3: "func", 4: "ctor", 5: "field", 6: "var", 7: "class", 8: "iface",
	9: "module", 10: "prop", 12: "value", 13: "enum", 14: "keyword", 15: "snippet", 21: "const", 22: "struct", 25: "type",
}

// CompletionOverlay is the completion popup as a screen.Overlay: the
// candidates in view (maxH of them at most, ten at most, scrolled so that the
// selected one sel shows) with Active the selected one among them, anchored
// at the cell at of the pane pane.
func CompletionOverlay(cands []lsp.CompletionItem, sel, maxH int, pane string, at screen.Pos) screen.Overlay {
	n := min(len(cands), maxH, 10)
	start := 0
	if sel >= n {
		start = sel - n + 1
	}
	var items []screen.Item
	for _, it := range cands[start : start+n] {
		items = append(items, screen.Item{
			Label:   msg.S(it.Label),
			Detail:  msg.S(it.Detail),
			Kind:    msg.S(completionKinds[it.Kind]),
			Matched: nil,
			Group:   false,
		})
	}
	return screen.Overlay{
		Kind:      screen.OverlayCompletion,
		Pane:      pane,
		At:        &at,
		Active:    sel - start,
		Title:     msg.Msg{Key: "", Args: nil},
		Lines:     nil,
		Items:     items,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}
