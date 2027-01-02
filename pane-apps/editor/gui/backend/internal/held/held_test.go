package held_test

import (
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/held"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

func TestTreeIncludesChangedNodeID(t *testing.T) {
	var tr held.Tree
	var node core.TreeNode
	node.ID = "a/file"
	tr.Take("files", []core.TreeNode{node})
	node.ID = "b/file"
	m := tr.Take("files", []core.TreeNode{node})
	if m == nil || len(m.Parts) != 1 || len(m.Parts[0].Nodes) != 1 || m.Parts[0].Nodes[0].ID != node.ID {
		t.Fatalf("changed ID was not sent: %+v", m)
	}
}

// plain is line 1 of a file, with the text "x".
func plain() core.PaneLine {
	return core.PaneLine{
		No: 1, Spans: []core.Span{span("x")}, Marks: nil, Diag: nil, Guides: nil, Bright: nil, Blank: false, Words: nil, Indent: 0, Dim: false,
		Point: false, Right: nil, Rule: false, Note: "",
	}
}

func span(text string) core.Span {
	return core.Span{Text: text, Style: "", Bg: "", Bold: false, Italic: false, Underline: false, Strike: false, Link: ""}
}

// textOf is a text of a diff that is edited, and has the one line l.
func textOf(l core.PaneLine) core.Text {
	edit := core.TextEdit{CurLine: 0, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false, Numbers: 1, TabWidth: core.UsualTabWidth, Found: nil}
	return core.Text{
		ID: "", Head: core.Bar{Left: nil, Short: nil, Tail: nil, Right: nil, Bg: "", Shrink: 0, Give: "", Keys: nil, Choice: nil},
		View: core.Viewport{Rows: 0, Cols: 0, Total: 0, Top: 0, Left: 0}, From: 0, Lines: []core.PaneLine{l}, Edit: &edit, Side: core.SideNew, Dim: false,
		Images: nil, Bar: nil, Start: nil,
	}
}

func liner(v core.Text) shapes.Liner { return shapes.Liner{Text: v, Popup: false, Selected: nil} }

// A line that differs in anything from the one before is made again: an old one would
// stay in the window.
func TestMadeLooksAtEveryField(t *testing.T) {
	change := map[string]func(l *core.PaneLine){
		"No":    func(l *core.PaneLine) { l.No = 2 },
		"Spans": func(l *core.PaneLine) { l.Spans = []core.Span{span("y")} },
		"Marks": func(l *core.PaneLine) { l.Marks = []core.Mark{{Kind: core.MarkAdded, Style: ""}} },
		"Diag": func(l *core.PaneLine) {
			l.Diag = []core.LineDiagnostic{{Start: 0, End: 1, Severity: 1, Message: "bad", Cont: false}}
		},
		"Guides": func(l *core.PaneLine) { l.Guides = []int{4} },
		"Bright": func(l *core.PaneLine) { l.Guides, l.Bright = []int{0}, []int{0} },
		"Blank":  func(l *core.PaneLine) { l.Blank = true },
		"Words":  func(l *core.PaneLine) { l.Words = []core.Cols{{Start: 0, End: 1}} },
		"Indent": func(l *core.PaneLine) { l.Indent = 4 },
		"Dim":    func(l *core.PaneLine) { l.Dim = true },
		"Point":  func(l *core.PaneLine) { l.Point = true },
		"Right":  func(l *core.PaneLine) { l.Right = []core.Span{span("r")} },
		"Rule":   func(l *core.PaneLine) { l.Rule = true },
		"Note":   func(l *core.PaneLine) { l.Note = "a note" },
	}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[core.PaneLine]()) {
		if change[f.Name] == nil {
			t.Errorf("say in change how a line with another %s looks", f.Name)
		}
	}
	change["no number"] = func(l *core.PaneLine) { l.No = -1 }
	for name, do := range change {
		before, after := plain(), plain()
		if name == "Bright" {
			before.Guides = []int{0}
		}
		do(&after)
		for _, c := range []struct{ was, now core.PaneLine }{{was: before, now: after}, {was: after, now: before}} {
			var m held.Made
			m.Lines(liner(textOf(c.was)), textOf(c.was))
			got, rows := m.Lines(liner(textOf(c.now)), textOf(c.now))
			if want := liner(textOf(c.now)).Line(c.now); !reflect.DeepEqual(got[0], want) || rows[0] != held.RowOf(want) {
				t.Errorf("with another %s: the line is %+v after %+v, want %+v", name, got[0], c.was, want)
			}
		}
	}
}
