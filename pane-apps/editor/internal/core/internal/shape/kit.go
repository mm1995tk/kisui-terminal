// Package shape makes the shapes that the UIs draw (package view) from the parts of
// the editor. It only reads them: what a part has to know of the room it is drawn in
// is told to it before (State.Fit).
package shape

import (
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Say is m in the UI's language, with its control characters as signs.
func Say(m msg.Msg) string { return cells.Visible(m.String()) }

// NoHint is no key hint.
var NoHint = view.Hint{Key: "", Name: ""}

// HintsIn is the key hints in m.
func HintsIn(m msg.Msg) []view.Hint {
	var out []view.Hint
	for part := range strings.SplitSeq(Say(m), "  ") {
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
func KeyThenName(h view.Hint) string { return strings.TrimSpace(h.Key + " " + h.Name) }
func NameThenKey(h view.Hint) string {
	if h.Key == "" {
		return h.Name
	}
	return h.Name + ": " + h.Key
}

// HintLine is hints as one line, each written by way, with sep between two.
func HintLine(hints []view.Hint, way func(view.Hint) string, sep string) string {
	said := make([]string, len(hints))
	for i, h := range hints {
		said[i] = way(h)
	}
	return strings.Join(said, sep)
}

// ReadText is a text that is only read, with nothing beside its lines: rows of
// them are in view, cols cells wide (0 = the lines are not cut to a width), from
// line top of total on.
func ReadText(id string, lines []textline.Line, top, rows, cols, total int) view.Text {
	return view.Text{
		ID:     id,
		Head:   view.NoBar(),
		View:   style.Viewport{Top: top, Rows: rows, Cols: cols, Left: 0, Total: total},
		From:   top,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    nil,
		Start:  nil,
	}
}

// Field is the input f with label before it.
func Field(f *widget.InputField, label string) view.Field {
	return view.Field{
		Label:       label,
		Text:        f.Value(),
		Cursor:      f.Position(),
		Placeholder: Say(f.Placeholder),
		Focused:     f.Focused(),
		Rows:        1,
		Cols:        max(0, f.Width),
		Shown:       []textline.Cols{f.Shown()},
	}
}

// KeyItem is one row of a list of keys (the guide of the Space tree, the `?`
// list of a place, the foot of the search window): the key and the key of its
// translated label. Group is set on a group of the Space tree: its key waits
// for another key instead of running something, and the guide shows it apart
// from the leaves, as the leader guide of kisui-terminal does.
type KeyItem struct {
	Key   string
	Label dict.Sentence
	Group bool
}

// KeyItems is rows as a list of keys shows them.
func KeyItems(rows []keys.Item) []KeyItem {
	out := make([]KeyItem, len(rows))
	for i, it := range rows {
		out[i] = KeyItem{Key: it.Key, Label: it.Label, Group: false}
	}
	return out
}

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D", "enter" is "Enter",
// and a character stays as it is.
func KeyName(key string) string {
	if utf8.RuneCountInString(key) == 1 {
		return key
	}
	parts := strings.Split(key, "+")
	for i, p := range parts {
		switch {
		case p == "pgup":
			parts[i] = "PgUp"
		case p == "pgdown":
			parts[i] = "PgDn"
		case p == "delete":
			parts[i] = "Del"
		case p == "up":
			parts[i] = "↑"
		case p == "down":
			parts[i] = "↓"
		case p == "left":
			parts[i] = "←"
		case p == "right":
			parts[i] = "→"
		case utf8.RuneCountInString(p) == 1:
			parts[i] = strings.ToUpper(p)
		default:
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "+")
}

// KeyList is items as a list of keys and what they do.
func KeyList(items []KeyItem, flow view.Flow) view.List {
	out := make([]view.Item, len(items))
	for i, it := range items {
		out[i] = view.Item{
			Key: KeyName(it.Key), Mark: "", Label: []style.Span{view.Say(Say(msg.T(it.Label)), "")}, Detail: nil, Kind: "",
			Group: it.Group, Toggle: view.ToggleNone, About: nil,
		}
	}
	return view.List{Items: out, Active: -1, Top: 0, Total: len(out), Flow: flow, Empty: ""}
}

// ExpandTabs is s with spaces for its tabs.
func ExpandTabs(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// BesideStyle is the color of what is beside the words an item of a list is
// about.
func BesideStyle(selected bool) style.Style {
	if selected {
		return style.StyleListSubSel
	}
	return style.StyleLineNo
}

func PlainLines(ls []style.Line) []textline.Line {
	out := make([]textline.Line, len(ls))
	for i, l := range ls {
		out[i] = textline.Plain(l.No, l.Spans)
	}
	return out
}

// TextImages are the images of a Markdown document as the images on its text.
func TextImages(images []markdown.PreviewImage) []view.Image {
	out := make([]view.Image, len(images))
	for i, im := range images {
		out[i] = view.Image{Row: im.Row, Rows: im.Rows, Col: im.Col, Blob: im.Image.Blob, W: im.Image.Width, H: im.Image.Height}
	}
	return out
}

func ScrollOf(vw style.Viewport, marks []view.Stripe, dim bool) *view.Scroll {
	s := view.Scroll{Total: vw.Total, Top: vw.Top, Rows: vw.Rows, Marks: marks, Dim: dim}
	return &s
}
