// Package shapes puts what is on the screen, the shapes of core.Screen and
// core.Popups, into the messages of gui/schema, and the keys of the messages into
// those of the core. It keeps nothing: what it gives depends only on what it is given.
package shapes

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// SpanOf is s with its text as signs, and what a press on it does.
func SpanOf(s core.Span) schema.Span {
	link := s.Link
	do, ok := strings.CutPrefix(link, core.ActionPrefix)
	if ok {
		link = ""
	} else {
		do = ""
	}
	return schema.Span{
		Text: core.VisibleText(s.Text), W: 0, Fg: s.Style, Bg: s.Bg, Bold: s.Bold, Italic: s.Italic, Underline: s.Underline, Strike: s.Strike, Link: link, Do: do,
	}
}

// SpansOf is SpanOf each of ss.
func SpansOf(ss []core.Span) []schema.Span {
	out := make([]schema.Span, len(ss))
	for i, s := range ss {
		out[i] = SpanOf(s)
	}
	return out
}

// spanIf is s, nil when it says nothing.
func spanIf(s core.Span) *schema.Span {
	if s.Text == "" {
		return nil
	}
	out := SpanOf(s)
	return &out
}

// BarOf is b, nil when there is nothing in it.
func BarOf(b core.Bar) *schema.Bar {
	if b.Empty() {
		return nil
	}
	out := schema.Bar{Left: SpansOf(b.Left), Short: SpansOf(b.Short), Tail: SpansOf(b.Tail), Right: SpansOf(b.Right), Bg: b.Bg, Shrink: b.Shrink, Give: b.Give, Keys: HintsOf(b.Keys), Choice: choiceOf(b.Choice)}
	return &out
}

func choiceOf(c *core.Choice) *schema.Choice {
	if c == nil {
		return nil
	}
	out := schema.Choice{Names: c.Names, On: c.On, Do: c.Press}
	return &out
}

// HintsOf is the keys hs, with their names.
func HintsOf(hs []core.KeyHint) []schema.Hint {
	out := make([]schema.Hint, len(hs))
	for i, h := range hs {
		out[i] = schema.Hint{Key: h.Key, Name: h.Name}
	}
	return out
}

// StartOf is s, the first screen; nil when there is none.
func StartOf(s *core.Start) *schema.Start {
	if s == nil {
		return nil
	}
	out := schema.Start{Title: s.Title, Keys: HintsOf(s.Keys)}
	return &out
}

func aboutOf(a *core.About) *schema.About {
	if a == nil {
		return nil
	}
	out := schema.About{Path: core.VisibleText(a.Path), Line: a.Line, Kind: a.Kind, Grave: a.Grave, Lead: a.Lead, In: core.VisibleText(a.In), Keys: a.Keys, Code: a.Code, When: core.VisibleText(a.When)}
	return &out
}

// SectionsOf is the sections of a popup.
func SectionsOf(ss []core.Section) []schema.Section {
	out := make([]schema.Section, len(ss))
	for i, s := range ss {
		blocks := make([]schema.Block, len(s.Blocks))
		for j, b := range s.Blocks {
			lines := make([][]schema.Span, len(b.Lines))
			for k, l := range b.Lines {
				lines[k] = SpansOf(l)
			}
			blocks[j] = schema.Block{Code: b.Code, Lines: lines}
		}
		out[i] = schema.Section{Title: s.Title, Tag: spanIf(s.Tag), Current: s.Current, Copied: s.Copied, Focus: s.Focus, Copy: s.Copy, Blocks: blocks}
	}
	return out
}

// FootOf is the bars below everything, and what is in them.
func FootOf(c *core.State, bars []core.Bar) schema.FootMsg {
	s := c.StatusOf().Shown()
	return schema.FootMsg{
		T: "foot", Bars: BarsOf(bars), Keys: HintsOf(c.DiffKeys()),
		Status: schema.Status{
			Mode: s.Mode, Color: s.Style, Pending: s.Pending, Tour: s.Tour, Marks: s.Marks, Branch: s.Branch, Errors: s.Errors, Warnings: s.Warnings,
			Msg: s.Msg, Err: s.MsgErr, Keys: HintsOf(s.Keys), Facts: s.Facts,
		},
	}
}

// BarsOf is bs without those with nothing in them.
func BarsOf(bs []core.Bar) []schema.Bar {
	out := []schema.Bar{}
	for _, b := range bs {
		if b := BarOf(b); b != nil {
			out = append(out, *b)
		}
	}
	return out
}

// ImagesOf is the images of a text.
func ImagesOf(ims []core.TextImage) []schema.Image {
	out := make([]schema.Image, len(ims))
	for i, im := range ims {
		out[i] = schema.Image{Row: im.Row, Rows: im.Rows, Col: im.Col, Blob: im.Blob, W: im.W, H: im.H}
	}
	return out
}

// ScrollOf is the scroll bar b; nil when there is none.
func ScrollOf(b *core.Scroll) *schema.Scroll {
	if b == nil {
		return nil
	}
	out := schema.Scroll{Marks: make([]schema.Stripe, len(b.Marks)), Dim: b.Dim}
	for i, m := range b.Marks {
		out.Marks[i] = schema.Stripe{From: m.Start, To: m.End, Kind: m.Kind}
	}
	return &out
}

// ListOf is l.
func ListOf(l core.List) schema.ListView {
	items := make([]schema.ListItem, len(l.Items))
	for i, it := range l.Items {
		items[i] = schema.ListItem{Key: it.Key, Mark: it.Mark, Label: SpansOf(it.Label), Detail: SpansOf(it.Detail), Kind: it.Kind, Group: it.Group, Toggle: it.Toggle, About: aboutOf(it.About)}
	}
	return schema.ListView{Kind: "list", Items: items, Active: l.Active, Top: l.Top, Total: l.Total, Flow: l.Flow, Empty: l.Empty}
}

// NodeOf is n, a node of a tree.
func NodeOf(n core.TreeNode) schema.TreeNode {
	return schema.TreeNode{
		Depth: n.Depth, Fold: n.Fold, Mark: spanIf(n.Mark), Icon: spanIf(n.Icon), Label: SpanOf(n.Label), Right: SpansOf(n.Right),
		Selected: n.Selected, Current: n.Current, ID: n.ID,
	}
}
