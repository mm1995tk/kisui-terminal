package search_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// panelOver is an open window over a folder with files (name to content), with
// the arguments of `:replace` searched for (none: nothing is searched yet). run searches as the editor would.
func panelOver(t *testing.T, files map[string]string, args string) (p *search.Panel, root string, run func([]search.Outcome)) {
	t.Helper()
	root = t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	def := settings.Search{Include: nil, Exclude: nil}
	p = search.NewPanel(def)
	run = func(outs []search.Outcome) {
		t.Helper()
		p.Take(only[search.Wanted](t, outs).Run(root, nil))
	}
	if outs := p.ShowArgs(args, true, def); args != "" {
		run(outs)
	}
	return p, root, run
}

// only is the one outcome in outs, which must be a T.
func only[T search.Outcome](t *testing.T, outs []search.Outcome) T {
	t.Helper()
	if len(outs) == 1 {
		if o, ok := outs[0].(T); ok {
			return o
		}
	}
	t.Fatalf("got %#v", outs)
	panic("unreachable")
}

func typeText(p *search.Panel, s string) (outs []search.Outcome) {
	for _, r := range s {
		outs = p.Input(keys.Paste{Content: string(r)})
	}
	return outs
}

func TestPanelWaitsForTheLastKey(t *testing.T) {
	p, root, _ := panelOver(t, map[string]string{"a.txt": "needle\n"}, "")
	p.FocusField(search.FQuery)
	stale := only[search.Typed](t, typeText(p, "nee"))
	last := only[search.Typed](t, typeText(p, "dle"))
	if outs := p.Settled(stale); outs != nil {
		t.Fatalf("a superseded wait must start nothing, got %#v", outs)
	}
	found := only[search.Wanted](t, p.Settled(last)).Run(root, nil)
	if !p.Busy() {
		t.Fatal("busy until the result is taken")
	}
	p.Take(found)
	if p.Busy() || len(p.Res().Hits) != 1 {
		t.Fatalf("the result was not taken: busy=%v hits=%d", p.Busy(), len(p.Res().Hits))
	}
	p.Close()
	if outs := p.Settled(last); outs != nil {
		t.Fatalf("a closed window must start nothing, got %#v", outs)
	}
}

func TestPanelDropsAnOlderResult(t *testing.T) {
	p, root, _ := panelOver(t, map[string]string{"a.txt": "foo Foo\nFoo\n"}, "foo")
	older := only[search.Wanted](t, p.ToggleCase())
	newer := only[search.Wanted](t, p.ToggleCase())
	p.Take(older.Run(root, nil))
	if !p.Busy() {
		t.Fatal("an older result was taken")
	}
	p.Take(newer.Run(root, nil))
	if p.Busy() || len(p.Res().Hits) != 2 {
		t.Fatalf("busy=%v hits=%d", p.Busy(), len(p.Res().Hits))
	}
}

func TestPanelChoosesALine(t *testing.T) {
	p, root, _ := panelOver(t, map[string]string{"a.txt": "one\ntwo\nthree needle\n"}, "needle")
	want := search.Chosen{Path: filepath.Join(root, "a.txt"), Hit: match.Hit{Row: 2, Start: 6, End: 12}, Cond: match.Cond{Text: "needle", Case: false, Word: false, Regex: false}}
	if got := only[search.Chosen](t, p.Choose()); got != want || p.Open() {
		t.Fatalf("got %+v, open=%v", got, p.Open())
	}
	p.ToggleRegex()
	if got := only[search.Chosen](t, p.Choose()); !got.Cond.Regex {
		t.Fatalf("got %+v", got)
	}
}

func TestPanelReplacesAll(t *testing.T) {
	p, root, _ := panelOver(t, map[string]string{"a.txt": "foo one\nbar\nfoo two\n", "b.txt": "foo three\n", "c.txt": "foo four\n"}, "foo => X")
	p.ToggleSkip() // the first line of a.txt
	r := only[search.Replace](t, p.ReplaceAll())
	if p.Open() {
		t.Fatal("the window must close")
	}
	if len(r.Files) != 3 || r.Files[0].Path != filepath.Join(root, "a.txt") {
		t.Fatalf("files = %+v", r.Files)
	}

	lines := func(ls ...string) (out [][]rune) {
		for _, l := range ls {
			out = append(out, []rune(l))
		}
		return out
	}
	var done search.Edited
	if edits := done.Plan(r.Files[0], lines("foo one", "bar", "foo two")); len(edits) != 1 || edits[0].Start.Row != 2 || edits[0].Text != "X" {
		t.Fatalf("a.txt: %+v", edits)
	}
	if edits := done.Plan(r.Files[1], lines("foo three")); len(edits) != 1 {
		t.Fatalf("b.txt: %+v", edits)
	}
	said := only[search.Notice](t, p.Replaced(r, done))
	if said.Bad || !same(said.Msg, msg.T2(dict.Dict.SearchReplaced, 2, 2)) {
		t.Fatalf("said %+v", said)
	}

	// c.txt changed since the search: it is left as it is, and said so.
	if edits := done.Plan(r.Files[2], lines("changed")); len(edits) != 0 {
		t.Fatalf("c.txt: %+v", edits)
	}
	said = only[search.Notice](t, p.Replaced(r, done))
	if !said.Bad || !same(said.Msg, msg.S(dict.Current().SearchSkipped(msg.T2(dict.Dict.SearchReplaced, 2, 2), 1))) {
		t.Fatalf("said %+v", said)
	}

	// a file that could not be opened is what is said, whatever else was done.
	done.NotOpened("b.txt")
	done.NotOpened("c.txt")
	said = only[search.Notice](t, p.Replaced(r, done))
	if !said.Bad || !same(said.Msg, msg.T1(dict.Dict.SearchOpenFail, "b.txt, c.txt")) {
		t.Fatalf("said %+v", said)
	}
}

func TestPanelReplacesOneAndGoesToTheNext(t *testing.T) {
	for _, c := range []struct {
		name string
		args string
		left string // a.txt after the replacement of the first line
		row  int    // the line the cursor goes to
	}{
		{name: "the line no longer matches", args: "foo => X", left: "X one\nfoo two\n", row: 1},
		{name: "the line still matches", args: "foo => foobar", left: "foobar one\nfoo two\n", row: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, root, run := panelOver(t, map[string]string{"a.txt": "foo one\nfoo two\n"}, c.args)
			p.ToggleSkip()
			r := only[search.Replace](t, p.ReplaceOne())
			if !p.Open() || len(p.Skipped()) != 0 {
				t.Fatalf("open=%v skipped=%v", p.Open(), p.Skipped())
			}
			var done search.Edited
			done.Plan(r.Files[0], [][]rune{[]rune("foo one"), []rune("foo two")})
			if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte(c.left), 0o644); err != nil {
				t.Fatal(err)
			}
			outs := p.Replaced(r, done)
			if len(outs) != 2 {
				t.Fatalf("want a notice and a search, got %#v", outs)
			}
			run(outs[1:])
			if h := p.Cur(); h == nil || h.Row != c.row {
				t.Fatalf("cursor on %+v", h)
			}
		})
	}
}

func TestPanelRefusesToReplace(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(p *search.Panel)
		all  msg.Msg
		one  *msg.Msg // nil: replaces
	}{
		{
			name: "while it searches",
			set:  func(p *search.Panel) { p.ToggleCase() },
			all:  msg.T(dict.Dict.SearchBusy),
			one:  new(msg.T(dict.Dict.SearchBusy)),
		},
		{
			name: "when the search stopped early",
			set:  func(p *search.Panel) { p.Res().Truncated = true },
			all:  msg.T1(dict.Dict.SearchTooMany, search.MaxHits),
			one:  nil,
		},
		{
			name: "with every line left out",
			set:  func(p *search.Panel) { p.ToggleSkip() },
			all:  msg.T(dict.Dict.SearchNothingToReplace),
			one:  nil,
		},
		{
			name: "with nothing found",
			set:  func(p *search.Panel) { p.Res().Hits = nil },
			all:  msg.T(dict.Dict.SearchNothingToReplace),
			one:  new(msg.T(dict.Dict.SearchNothingToReplace)),
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, _, _ := panelOver(t, map[string]string{"a.txt": "foo\n"}, "foo => X")
			c.set(p)
			if said := only[search.Notice](t, p.ReplaceAll()); !said.Bad || !same(said.Msg, c.all) || !p.Open() {
				t.Errorf("all: %+v, open=%v", said, p.Open())
			}
			if c.one == nil {
				only[search.Replace](t, p.ReplaceOne())
				return
			}
			if said := only[search.Notice](t, p.ReplaceOne()); !said.Bad || !same(said.Msg, *c.one) {
				t.Errorf("one: %+v", said)
			}
		})
	}
}

// same reports whether a and b say the same.
func same(a, b msg.Msg) bool { return a.String() == b.String() }
