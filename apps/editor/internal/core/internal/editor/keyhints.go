package editor

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
)

// The key hints are written in one way in the tables of the languages:
// "key:name", with two spaces between two. A place that shows them as one line
// of text has a way of its own to write them (hintLine).

// noHint is no key hint.
var noHint = view.Hint{Key: "", Name: ""}

// hintsIn is the key hints in m.
func (a *State) hintsIn(m msg.Msg) []view.Hint {
	var out []view.Hint
	for part := range strings.SplitSeq(a.say(m), "  ") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		key, name, ok := strings.Cut(part, ":")
		if !ok {
			key, name = "", part
		}
		out = append(out, view.Hint{Key: key, Name: name})
	}
	return out
}

// The ways a place writes a hint.
func keyThenName(h view.Hint) string { return strings.TrimSpace(h.Key + " " + h.Name) }
func nameThenKey(h view.Hint) string {
	if h.Key == "" {
		return h.Name
	}
	return h.Name + ": " + h.Key
}

// hintLine is hints as one line, each written by way, with sep between two.
func hintLine(hints []view.Hint, way func(view.Hint) string, sep string) string {
	said := make([]string, len(hints))
	for i, h := range hints {
		said[i] = way(h)
	}
	return strings.Join(said, sep)
}
