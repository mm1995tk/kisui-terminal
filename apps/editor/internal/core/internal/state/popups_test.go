package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// popupRoom is a room with space for the popups that hang in the text.
func popupRoom() Room {
	r := testRoom(false)
	r.Main.Rows = 26
	return r
}

// popupNames is the names of what is over the screen, from the bottom.
func popupNames(a *State) []view.PopupName {
	var names []view.PopupName
	for _, p := range a.Popups(popupRoom()) {
		names = append(names, p.Name)
	}
	return names
}

// popupNamed is the popup called name, which has to be open.
func popupNamed(t *testing.T, a *State, name view.PopupName) (p view.Popup) {
	t.Helper()
	for _, p := range a.Popups(popupRoom()) {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no popup called %s: %v", name, popupNames(a))
	return p
}

// popupText is the first text in the body of p.
func popupText(t *testing.T, p view.Popup) (text view.Text) {
	t.Helper()
	for _, v := range p.Body {
		if text, ok := v.(view.Text); ok {
			return text
		}
	}
	t.Fatalf("no text in %+v", p)
	return text
}

// popupList is the first list in the body of p.
func popupList(t *testing.T, p view.Popup) (list view.List) {
	t.Helper()
	for _, v := range p.Body {
		if list, ok := v.(view.List); ok {
			return list
		}
	}
	t.Fatalf("no list in %+v", p)
	return list
}

// popupCore is a core on a.txt with a few lines, in insert mode.
func popupCore(t *testing.T) *State {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, _ := newTestCore(t, dir, file, 100, 30)
	resized(a, 100, 30)
	a.focus, a.editKeys.Mode = FocusEditor, editkeys.Insert
	return a
}

// nasty is words with what a terminal must not get as it is.
const nasty = "あ\x1b[31m\x07b"

// openers opens each popup, with words that the program did not write where it has
// some.
func openers() map[view.PopupName]func(a *State) {
	complete := func(a *State) {
		b := a.CurText().Buf
		b.Cur = buffer.Pos{Row: 0, Col: 3}
		items := []lspdata.CompletionItem{}
		for _, l := range []string{"one", "one" + nasty} {
			items = append(items, lspdata.CompletionItem{
				Label: l, Detail: nasty, Kind: 3, InsertText: "", FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 0,
			})
		}
		a.HandleEvent(CompletionMsg{Buf: b, Start: buffer.Pos{Row: 0, Col: 0}, Items: items})
	}
	return map[view.PopupName]func(a *State){
		view.PopupFind: func(a *State) { a.OpenFind(a.CurText(), false); a.find.Input.SetValue("tw") },
		view.PopupPoint: func(a *State) {
			if r, _ := pointCall(a, a.CurText().Path(), "2", nasty); !r.OK {
				panic(r.Error)
			}
		},
		view.PopupCompletion: complete,
		view.PopupHover: func(a *State) {
			a.lspUI.Hover.Show("```go\nfunc f()\n```\n\n---\n\n"+nasty, []lspui.HoverDiag{{Severity: 1, Message: nasty, Label: "x", Href: ""}})
		},
		view.PopupSignature: func(a *State) {
			help := lspdata.SignatureHelp{Label: "f(a " + nasty + ")", ParamStart: 2, ParamEnd: 3}
			a.HandleEvent(signatureMsg{Asked: a.lspUI.Sig.Ask(a.CurText().Buf, false), Help: &help})
		},
		view.PopupMenu: func(a *State) { a.editKeys.Mode, a.editKeys.Pending = editkeys.Normal, " " },
		view.PopupPalette: func(a *State) {
			a.pal.Pick(msg.S(nasty), []palette.Item{{Label: msg.S("a.txt"), Detail: msg.S(nasty), About: nil}, {Label: msg.S(nasty), Detail: msg.S(""), About: nil}}, nil)
			a.fitPalette()
		},
		view.PopupSearch: func(a *State) {
			for _, e := range a.OpenSearchArgs("two => 2", true) {
				a.HandleEvent(e.(RunSearch).Run())
			}
			a.fitSearch()
		},
		view.PopupContext: func(a *State) {
			c := agent.Context{Text: "a.txt:1\n\tx" + nasty + "\n", Scroll: 0}
			a.agent.Context = &c
		},
		view.PopupProposal: func(a *State) {
			a.proposals.Add("x", a.CurText().Path(), "one\ntwo\n", "one\n\t"+nasty+"\n")
		},
		view.PopupKeys: func(a *State) {
			a.SetSide(true)
			a.SetFocus(FocusExplorer)
			a.HandleKey(textKey("?"))
		},
		view.PopupTrust: func(a *State) {
			a.trust.AskForPR()
		},
		view.PopupCmdline: func(a *State) {
			a.editKeys.Mode = editkeys.Normal
			pressKeys(a, "%", "s")
		},
		view.PopupConfirm: func(a *State) {
			yesNo := YesNo{Prompt: msg.S(nasty), Yes: msg.S(nasty), No: msg.S(nasty), yes: nil, no: nil, discards: false}
			a.confirm = &yesNo
		},
		view.PopupComposer: func(a *State) {
			a.review.Compose(msg.S(nasty), "# title\n\n"+nasty, nil, nil)
		},
		view.PopupCard: func(a *State) {
			thread := prdata.Thread{
				ID: "T", Path: "a.txt", Lines: prline.Line(prline.Head, 2), Comments: []prdata.Comment{{Author: nasty, Body: nasty, Created: time.Time{}}},
				File: false, Resolved: false, Outdated: false, Pending: false,
			}
			a.ShowCard(&thread, a.CurText().Path(), false)
		},
	}
}

// Every popup is data that another process can draw: it has a place, it can be
// written as JSON, no value in it is code, and its words have no control
// character left.
func TestPopupsAreData(t *testing.T) {
	open := openers()
	names := []view.PopupName{
		view.PopupFind, view.PopupPoint, view.PopupCompletion, view.PopupHover, view.PopupSignature, view.PopupCard, view.PopupComposer, view.PopupMenu,
		view.PopupPalette, view.PopupSearch, view.PopupContext, view.PopupProposal, view.PopupKeys, view.PopupTrust, view.PopupCmdline, view.PopupConfirm,
	}
	if len(open) != len(names) {
		t.Fatalf("%d ways to open %d popups", len(open), len(names))
	}
	for _, name := range names {
		a := popupCore(t)
		open[name](a)
		a.fitPopups(popupRoom())
		if got := popupNames(a); !slices.Equal(got, []view.PopupName{name}) {
			t.Errorf("%s: open are %v", name, got)
			continue
		}
		p := popupNamed(t, a, name)
		if p.At == nil || p.Title == "" && len(p.Fields) == 0 && len(p.Body) == 0 {
			t.Errorf("%s: %+v", name, p)
		}
		if _, err := json.Marshal(p); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		walkData(t, string(name), reflect.ValueOf(p))
	}
}

// walkData checks each value in v, which is at path.
func walkData(t *testing.T, path string, v reflect.Value) {
	t.Helper()
	is := func(kinds ...reflect.Kind) bool { return slices.Contains(kinds, v.Kind()) }
	switch {
	case is(reflect.Func, reflect.Chan, reflect.Map, reflect.UnsafePointer):
		t.Errorf("%s is a %s", path, v.Kind())
	case is(reflect.String):
		control := func(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f }
		if strings.ContainsFunc(strings.ReplaceAll(v.String(), "\n", ""), control) {
			t.Errorf("%s has a control character: %q", path, v.String())
		}
	case is(reflect.Pointer, reflect.Interface):
		if !v.IsNil() {
			walkData(t, path, v.Elem())
		}
	case is(reflect.Struct):
		for i := range v.NumField() {
			walkData(t, path+"."+v.Type().Field(i).Name, v.Field(i))
		}
	case is(reflect.Slice, reflect.Array):
		for i := range v.Len() {
			walkData(t, path, v.Index(i))
		}
	}
}

// The popups come from the bottom to the top, whatever order they were opened in.
// A proposal waits until the y/n question is answered.
func TestPopupsFromTheBottom(t *testing.T) {
	a := popupCore(t)
	open := openers()
	for _, name := range []view.PopupName{view.PopupConfirm, view.PopupTrust, view.PopupProposal, view.PopupSearch, view.PopupPalette, view.PopupCard, view.PopupPoint, view.PopupHover, view.PopupFind} {
		open[name](a)
	}
	want := []view.PopupName{view.PopupFind, view.PopupPoint, view.PopupHover, view.PopupCard, view.PopupPalette, view.PopupSearch, view.PopupTrust, view.PopupConfirm}
	if got := popupNames(a); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	a.confirm = nil
	want = []view.PopupName{view.PopupFind, view.PopupPoint, view.PopupHover, view.PopupCard, view.PopupPalette, view.PopupSearch, view.PopupProposal, view.PopupTrust}
	if got := popupNames(a); !slices.Equal(got, want) {
		t.Errorf("without a question: got %v, want %v", got, want)
	}
}

// Of the popups at the word being typed the list of candidates wins, then the
// hover, then the signature.
func TestPopupsAtTheCursor(t *testing.T) {
	a := popupCore(t)
	open := openers()
	open[view.PopupSignature](a)
	cur := a.CursorAt(a.CurText())
	cur.Above = true
	if got := popupNamed(t, a, view.PopupSignature); got.At != cur {
		t.Errorf("the signature is above the cursor: %+v", got.At)
	}
	a.lspUI.Hover.Show("text", nil)
	if got := popupNames(a); !slices.Equal(got, []view.PopupName{view.PopupHover}) {
		t.Errorf("a hover and a signature: %v", got)
	}
	open[view.PopupCompletion](a)
	if got := popupNames(a); !slices.Equal(got, []view.PopupName{view.PopupCompletion}) {
		t.Errorf("and the candidates: %v", got)
	}
	list := popupList(t, popupNamed(t, a, view.PopupCompletion))
	if len(list.Items) != 2 || list.Active != 0 || list.Items[0].Kind != "func" || spansText(list.Items[0].Label) != "one" {
		t.Errorf("list = %+v", list)
	}
}

func TestSignaturePopupMarksTheParameter(t *testing.T) {
	a := popupCore(t)
	help := lspdata.SignatureHelp{Label: "f(a int, b string)", ParamStart: 9, ParamEnd: 17}
	a.HandleEvent(signatureMsg{Asked: a.lspUI.Sig.Ask(a.CurText().Buf, false), Help: &help})
	sp := popupText(t, popupNamed(t, a, view.PopupSignature)).Lines[0].Spans
	if len(sp) != 3 || sp[0].Text != "f(a int, " || sp[1].Text != "b string" || sp[1].Style != style.StylePaletteHi || !sp[1].Bold || sp[2].Text != ")" {
		t.Fatalf("spans = %+v", sp)
	}
}

// A hover has a heading for each section, with a button for it and one that
// copies it, and a rule between two. It hangs from what it describes, also after
// the file got shorter, and from nothing while it is zoomed.
func TestHoverPopup(t *testing.T) {
	a := popupCore(t)
	long := "```go\nfunc f()\n```\n---\n" + strings.Repeat("line\n\n", 30)
	a.lspUI.Hover.Show(long, nil)
	pos := buffer.Pos{Row: 2, Col: 3}
	a.lspUI.Hover.At = &pos
	p := popupNamed(t, a, view.PopupHover)
	text := popupText(t, p)
	if p.At != (view.AtText{ID: a.CurText().Path(), Row: 2, Rows: 1, Col: 3, Above: false}) || p.Hint != "next: tab  copy: y  scroll: ^D/^U  zoom: z" {
		t.Errorf("popup = %+v", p)
	}
	if len(text.Lines) != text.View.Rows || text.View.Total <= text.View.Rows {
		t.Fatalf("view = %+v, %d lines", text.View, len(text.Lines))
	}
	link := func(ss []style.Span) string { return ss[0].Link }
	head := text.Lines[0]
	if link(head.Spans) != view.ActionPrefix+PressHoverSection+"0" || link(head.Right) != view.ActionPrefix+PressHoverCopy+"0" || !head.Spans[1].Bold {
		t.Errorf("first heading = %+v", head)
	}
	if second := text.Lines[3]; !text.Lines[2].Rule || len(second.Right) != 1 || second.Spans[1].Bold {
		t.Errorf("rule and second heading = %+v", text.Lines[2:4])
	}
	a.Press(PressHoverSection + "1")
	if a.lspUI.Hover.Focus() != 1 {
		t.Errorf("the button of a heading left section %d the current one", a.lspUI.Hover.Focus())
	}
	b := a.CurText().Buf
	b.Lines, b.Cur = b.Lines[:1], buffer.Pos{Row: 0, Col: 0}
	if at, ok := popupNamed(t, a, view.PopupHover).At.(view.AtText); !ok || at.Row != 0 {
		t.Errorf("the file got shorter: %+v", at)
	}
	a.lspUI.Hover.At = nil
	if at := popupNamed(t, a, view.PopupHover).At; at != a.CursorAt(a.CurText()) {
		t.Errorf("a hover asked for with a key hangs from the cursor: %+v", at)
	}
	a.lspUI.Hover.ToggleZoom()
	if at := popupNamed(t, a, view.PopupHover).At; at != (view.AtPlace{Place: view.PlaceMiddle}) {
		t.Errorf("zoomed: %+v", at)
	}
}

func TestPalettePopup(t *testing.T) {
	a := popupCore(t)
	a.commands = []Command{{Name: msg.S("Save"), Key: msg.S("Ctrl+S"), run: nil}, {Name: msg.S("Quit"), Key: msg.S("Ctrl+Q"), run: nil}}
	a.pal.Show(a.root, ">")
	a.HandlePaste(keys.Paste{Content: "qt"})
	a.fitPalette()
	p := popupNamed(t, a, view.PopupPalette)
	if f := p.Fields[0]; f.Text != ">qt" || f.Cursor != 3 || f.Label != " > " || !f.Focused {
		t.Errorf("field = %+v", f)
	}
	list := popupList(t, p)
	if len(list.Items) != 1 || list.Active != 0 || spansText(list.Items[0].Detail) != "Ctrl+Q" {
		t.Fatalf("list = %+v", list)
	}
	var hit []string
	for _, s := range list.Items[0].Label {
		if s.Style == style.StylePaletteHi {
			hit = append(hit, s.Text)
		}
	}
	if spansText(list.Items[0].Label) != "Quit" || !slices.Equal(hit, []string{"Q", "t"}) {
		t.Errorf("label = %+v, what matched %q", list.Items[0].Label, hit)
	}

	a.pal.Ask(msg.S("名前"), "x", func(string) []Effect { return nil })
	if p := popupNamed(t, a, view.PopupPalette); p.Fields[0].Label != " 名前: " || len(p.Body) != 0 {
		t.Errorf("a question = %+v", p)
	}
}

func TestSpaceMenuPopup(t *testing.T) {
	a := popupCore(t)
	openers()[view.PopupMenu](a)
	_, items, ok := a.SpaceMenu()
	if !ok {
		t.Fatal("no guide after Space")
	}
	list := popupList(t, popupNamed(t, a, view.PopupMenu))
	if len(list.Items) != len(items) || list.Flow != view.FlowGrid || list.Active != -1 {
		t.Fatalf("list = %+v", list)
	}
	for i, it := range list.Items {
		if it.Key != KeyName(items[i].Key) || it.Group != items[i].Group || spansText(it.Label) != items[i].Label(dict.Current()) {
			t.Errorf("item %d = %+v, want %+v", i, it, items[i])
		}
	}
}

// The lines of a proposal say what they are with their marks, and are numbered as
// the text they are in.
func TestProposalPopup(t *testing.T) {
	a := popupCore(t)
	a.proposals.Add("x", a.CurText().Path(), "one\ntwo\nthree\n", "one\n2\nthree\n")
	a.proposals.Add("y", a.CurText().Path(), "one\n", "1\n")
	p := popupNamed(t, a, view.PopupProposal)
	if p.Title != dict.Current().ProposalTitle("a.txt") || p.More != dict.Current().ProposalWaiting(1) {
		t.Errorf("title = %q", p.Title)
	}
	text := popupText(t, p)
	var got []string
	for _, l := range text.Lines {
		sign := " "
		switch {
		case l.HasMark(style.MarkAdded):
			sign = "+"
		case l.HasMark(style.MarkDeleted):
			sign = "-"
		}
		got = append(got, fmt.Sprintf("%d%s%s", l.No, sign, spansText(l.Spans)))
	}
	if want := []string{"-1 @@ -1,3 +1,3 @@", "0 one", "1-two", "1+2", "2 three"}; !slices.Equal(got, want) || text.Side != view.SideUnified {
		t.Errorf("lines = %q, want %q", got, want)
	}
}

// The search window has its inputs, its conditions with their state, what was
// found with the match marked, and the file around the selected line.
func TestSearchPopup(t *testing.T) {
	a := popupCore(t)
	openers()[view.PopupSearch](a)
	a.search.CaseSens = true
	p := popupNamed(t, a, view.PopupSearch)
	if len(p.Fields) != search.NumFields || p.Fields[search.FQuery].Text != "two" || len(p.Body) != 4 {
		t.Fatalf("popup = %+v", p)
	}
	conditions := popupList(t, p)
	if conditions.Items[0].Toggle != view.ToggleOn || conditions.Items[1].Toggle != view.ToggleOff || conditions.Flow != view.FlowLine {
		t.Errorf("conditions = %+v", conditions)
	}
	sides, ok := p.Body[2].(view.Split)
	if !ok {
		t.Fatalf("body = %+v", p.Body[2])
	}
	found, file := sides.First.(view.List), sides.Second.(view.Text)
	if len(found.Items) != 1 || found.Items[0].Mark != ">" || spansText(found.Items[0].Label) != "a.txt:2" {
		t.Fatalf("found = %+v", found)
	}
	if d := found.Items[0].Detail; len(d) != 1 || d[0].Text != "two" || d[0].Bg != style.StyleMatch {
		t.Errorf("the match = %+v", d)
	}
	if len(file.Lines) < 4 || !file.Lines[2].HasMark(style.MarkDeleted) || !file.Lines[3].HasMark(style.MarkAdded) || spansText(file.Lines[3].Spans) != "2" {
		t.Errorf("file = %+v", file.Lines)
	}
	a.search.Res.Hits = nil
	sides, _ = popupNamed(t, a, view.PopupSearch).Body[2].(view.Split)
	if sides.First.(view.List).Empty == "" || sides.Second.(view.Text).Edit != nil {
		t.Errorf("nothing found: %+v", sides)
	}
}

// A search can match where there is no character, as "^" does: a span with no
// text says where.
func TestHitSpans(t *testing.T) {
	line := []rune("\ta b")
	got := func(hits [][2]int, from, to int) string {
		out := ""
		for _, s := range hitSpans(line, nil, hits, from, to) {
			switch {
			case s.Bg == style.StyleMatch:
				out += "[" + s.Text + "]"
			case s.Text == "":
				out += "|" // between two hits that touch
			default:
				out += s.Text
			}
		}
		return out
	}
	for _, c := range []struct {
		hits [][2]int
		from int
		want string
	}{
		{hits: nil, from: 0, want: " a b"},
		{hits: [][2]int{{1, 2}, {3, 4}}, from: 1, want: "[a] [b]"},
		{hits: [][2]int{{0, 0}}, from: 0, want: "[] a b"},
		{hits: [][2]int{{4, 4}}, from: 1, want: "a b[]"},
		{hits: [][2]int{{1, 2}, {2, 4}}, from: 0, want: " [a]|[ b]"},
		{hits: [][2]int{{2, 9}, {9, 12}}, from: 0, want: " a[ b]"},
		{hits: [][2]int{{8, 9}, {9, 9}}, from: 0, want: " a b"},
	} {
		if g := got(c.hits, c.from, len(line)); g != c.want {
			t.Errorf("%v from %d: %q, want %q", c.hits, c.from, g, c.want)
		}
	}
	if g, want := got([][2]int{{0, 1}, {2, 4}, {4, 4}}, 1, 3), "a[ ]"; g != want {
		t.Errorf("a part of the line: %q, want %q", g, want)
	}
}

// Of a long line the list has the part around its first match, which is what a row has
// room for, and making it does not take longer for each match.
func TestSearchPopupWithALongLine(t *testing.T) {
	a := popupCore(t)
	openers()[view.PopupSearch](a)
	const n, first = 200_000, 50_000
	line := []rune(strings.Repeat("b", first) + strings.Repeat("a", n-first))
	var spans [][2]int
	for i := first; i < n; i++ {
		spans = append(spans, [2]int{i, i + 1})
	}
	hit := *a.search.Res.Hits[0]
	hit.Line, hit.Spans = string(line), spans
	a.search.Res.Hits[0] = &hit

	start := time.Now()
	detail := a.searchHits().Items[0].Detail
	marked := hitSpans(line, nil, spans, 0, n)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if text := spansText(detail); text != strings.Repeat("b", hitRoom)+strings.Repeat("a", hitRoom) || detail[1].Bg != style.StyleMatch {
		t.Errorf("the list has %d characters of the line", len(text))
	}
	if got, want := len(marked), 1+2*len(spans)-1; got != want { // a space between two matches
		t.Errorf("%d spans, want %d", got, want)
	}
}

func TestContextPopupScrolls(t *testing.T) {
	a := popupCore(t)
	c := agent.Context{Text: strings.Repeat("line\n", 200), Scroll: 1000}
	a.agent.Context = &c
	a.fitContext()
	text := popupText(t, popupNamed(t, a, view.PopupContext))
	if vw := text.View; vw.Total != 200 || vw.Top != 200-vw.Rows || len(text.Lines) != vw.Rows || text.Lines[0].No != vw.Top {
		t.Errorf("view = %+v, %d lines", text.View, len(text.Lines))
	}
}

// The comment editor has a preview only where there is room under its input.
func TestComposerPopup(t *testing.T) {
	a := popupCore(t)
	openers()[view.PopupComposer](a)
	r := popupRoom()
	a.fitPopups(r)
	f := popupNamed(t, a, view.PopupComposer).Fields[0]
	if f.Rows != a.review.Composer().Ta.Rows() || f.Cols != r.Main.Width-6 || len(f.Shown) != 3 || f.Cursor != len([]rune(f.Text)) {
		t.Errorf("field = %+v", f)
	}
	for rows, preview := range map[int]bool{9: false, 30: true} {
		r.Main.Rows = rows
		ps := a.Popups(r)
		if got := len(ps[0].Body) > 0; got != preview {
			t.Errorf("%d rows: preview %v", rows, got)
		}
	}
}

// Where the frame takes more beside the text, the input and its preview are as
// much narrower, so that no character lies under the edge of the frame.
func TestComposerLeavesRoomForItsFrame(t *testing.T) {
	a := popupCore(t)
	openers()[view.PopupComposer](a)
	s := a.sizes
	s.PopupPadCols = 6
	a.SetSizes(s)
	r := popupRoom()
	r.Main.Rows = 30
	a.fitPopups(r)
	p := popupNamed(t, a, view.PopupComposer)
	want := r.Main.Width - 12
	if got := p.Fields[0].Cols; got != want {
		t.Errorf("the input has %d cells, want %d", got, want)
	}
	if got := popupText(t, p).View.Cols; got != want {
		t.Errorf("the preview has %d cells, want %d", got, want)
	}
}

// The keys of a popup are beside its line of hints, and the sections of a hover
// beside its text, not wrapped.
func TestPopupsHaveTheirParts(t *testing.T) {
	a := popupCore(t)
	long := strings.Repeat("word ", 60)
	a.lspUI.Hover.Show("```go\nfunc f()\nfunc g()\n```\n---\n"+long+"\n\nnext", nil)
	p := popupNamed(t, a, view.PopupHover)
	if len(p.Keys) != 4 || len(p.Sections) != 2 {
		t.Fatalf("keys = %+v, sections = %+v", p.Keys, p.Sections)
	}
	sig, doc := p.Sections[0], p.Sections[1]
	if !sig.Current || doc.Current || doc.Copy != PressHoverCopy+"1" || doc.Focus != PressHoverSection+"1" {
		t.Errorf("sections = %+v", p.Sections)
	}
	if len(sig.Blocks) != 1 || !sig.Blocks[0].Code || len(sig.Blocks[0].Lines) != 2 {
		t.Errorf("signature = %+v", sig.Blocks)
	}
	if len(doc.Blocks) != 2 || doc.Blocks[0].Code || len(doc.Blocks[0].Lines) != 1 || spansText(doc.Blocks[0].Lines[0]) != long {
		t.Errorf("doc = %+v", doc.Blocks)
	}
}

func TestPaletteItemsSayWhatTheyAreAbout(t *testing.T) {
	a := popupCore(t)
	a.commands = []Command{{Name: msg.S("Save"), Key: msg.S("Ctrl+S"), run: nil}, {Name: msg.S("Save as"), Key: msg.S(""), run: nil}}
	if err := os.MkdirAll(filepath.Join(a.root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.root, "sub", "b.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	about := func(typed string) []*view.About {
		a.pal.Show(a.root, typed)
		a.fitPopups(popupRoom())
		p := popupNamed(t, a, view.PopupPalette)
		var out []*view.About
		for _, it := range p.Body[0].(view.List).Items {
			out = append(out, it.About)
		}
		return out
	}
	if got := about(""); len(got) != 2 || got[0].Path != "a.txt" || got[0].In != "" || got[1].Path != "sub/b.txt" || got[1].In != "sub" {
		t.Errorf("files = %+v", got)
	}
	if got := about("b.txt:3"); len(got) != 1 || got[0].Lead != len("sub/") || got[0].Line != 3 {
		t.Errorf("a line of a file = %+v", got)
	}
	if got := about(">"); len(got) != 2 || !got[0].Keys || got[1] != nil {
		t.Errorf("commands = %+v", got)
	}
}

func TestStatusShown(t *testing.T) {
	a := popupCore(t)
	a.status.Info(msg.S(" saved "))
	s := a.StatusShown()
	if s.Mode != "INS" || s.Msg != "saved" || s.MsgErr || len(s.Keys) != 0 || len(s.Facts) == 0 || s.Facts[0] != "1:1" {
		t.Errorf("status = %+v", s)
	}
	a.editKeys.Mode = editkeys.Normal
	pressKeys(a, " ")
	if s = a.StatusShown(); s.Pending != "Space" {
		t.Errorf("pending = %q", s.Pending)
	}
}
