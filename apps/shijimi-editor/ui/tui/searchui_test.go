package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/draw"
)

// drive feeds the messages produced by cmd back into the app until it settles.
func drive(a *App, cmd tea.Cmd) {
	for cmd != nil {
		msg := cmd()
		if b, ok := msg.(tea.BatchMsg); ok {
			for _, c := range b {
				drive(a, c)
			}
			return
		}
		if msg == nil {
			return
		}
		_, cmd = a.Update(msg)
	}
}

func (a *App) renderPanelForTest() []string {
	a.fit()
	_, _, box := a.renderSearch()
	return box
}

func TestSearchPanelLayout(t *testing.T) {
	a := newTestApp(t, "foo\n")
	a.Update(tea.WindowSizeMsg{Width: 200, Height: 40})
	drive(a, cmdOf(a, a.core.OpenSearch(core.FQuery)))
	a.fit()
	x, y, box := a.renderSearch()
	if x != 1 || y != 1 || len(box) != a.h-2 {
		t.Fatalf("window must leave a 1-cell margin: x=%d y=%d rows=%d (h=%d)", x, y, len(box), a.h)
	}
	for _, r := range box {
		if w := ansi.StringWidth(r); w != a.w-2 {
			t.Fatalf("row width = %d, want %d: %q", w, a.w-2, ansi.Strip(r))
		}
	}
	got := ansi.Strip(strings.Join(box, "\n"))
	for _, want := range []string{"┌─ Search ", "┌─ Replace ", "┌─ Include ", "┌─ Exclude ", "Replace", "含めるファイル（例: *.go）"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSearchFieldKeepsCursorCell(t *testing.T) {
	a := newTestApp(t, "foo\n")
	a.Update(tea.WindowSizeMsg{Width: 60, Height: 40})
	drive(a, cmdOf(a, a.core.OpenSearch(core.FQuery)))
	// field box width is 26, so the text area is 22 cells wide.
	for _, n := range []int{20, 21, 22, 23, 30} {
		a.core.Search.In[core.FQuery].SetValue(strings.Repeat("a", n))
		a.core.Search.In[core.FQuery].CursorEnd()
		a.fit()
		_, _, box := a.renderSearch()
		got := ansi.Strip(box[2])
		// text, then the cursor cell, then the padding column before the border
		i := strings.Index(got, "│ │ ") + len("│ │ ") // outer border, field border, padding
		field := []rune(got[i:])
		inner := string(field[:22])
		if !strings.HasSuffix(inner, " ") {
			t.Fatalf("n=%d: no cursor cell at the end: %q", n, got)
		}
	}
	a.core.Search.In[core.FQuery].SetValue("")
	a.fit()
	_, _, box := a.renderSearch()
	if strings.Contains(strings.Join(box, ""), "\x00") {
		t.Fatal("NUL in output")
	}
}

// renderSearch draws the window as the frame does and returns where it sits.
func (a *App) renderSearch() (x, y int, box []string) {
	g := a.core.SearchGeom()
	return g.X, g.Y, draw.Search(a.core.Search, a.core.SearchKeys(), g, a.core.Rel)
}

func TestSearchPanelFlow(t *testing.T) {
	a := newTestApp(t, "foo one\nbar\nfoo two\n")
	other := filepath.Join(a.core.Root, "b.txt")
	os.WriteFile(other, []byte("foo three\n"), 0o644)

	drive(a, cmdOf(a, a.core.OpenSearchArgs("foo => X", true)))
	if !a.core.Search.Open {
		t.Fatal("panel must open")
	}
	if got := len(a.core.Search.Res.Hits); got != 3 {
		t.Fatalf("hits = %d", got)
	}
	if got := ansi.Strip(strings.Join(a.renderPanelForTest(), "\n")); !strings.Contains(got, "3 件") || !strings.Contains(got, "置換対象 3 件") {
		t.Fatalf("panel = \n%s", got)
	}

	// leave the first line out, then replace the rest
	a.core.HandleSearchKey(core.Key{
		Code:        'x',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if !a.core.Search.Res.Hits[0].Skip {
		t.Fatal("ctrl+x must exclude the line")
	}
	drive(a, cmdOf(a, a.core.HandleSearchKey(core.Key{
		Code:        KeyEnter,
		Mod:         core.ModAlt,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})))
	if a.core.Search.Open {
		t.Fatal("panel must close after replacing")
	}
	var text string
	for _, tb := range a.core.Tabs.All() {
		if tb.Kind() == core.TabText && tb.Buf.Path == filepath.Join(a.core.Root, "a.txt") {
			text = tb.Buf.Text()
			tb.Buf.Undo()
			if tb.Buf.Text() != "foo one\nbar\nfoo two\n" && tb.Buf.Text() != "foo one\nbar\nfoo two" {
				t.Fatalf("undo = %q", tb.Buf.Text())
			}
		}
	}
	if !strings.HasPrefix(text, "foo one\nbar\nX two") {
		t.Fatalf("text = %q", text)
	}
	if b, _ := os.ReadFile(other); string(b) != "foo three\n" {
		t.Fatal("disk must not change before saving")
	}
}

func TestSearchPanelOpenHit(t *testing.T) {
	a := newTestApp(t, "one\ntwo\nthree needle\n")
	drive(a, cmdOf(a, a.core.OpenSearchArgs("needle", false)))
	if len(a.core.Search.Res.Hits) != 1 {
		t.Fatalf("hits = %+v", a.core.Search.Res.Hits)
	}
	a.core.HandleSearchKey(core.Key{
		Code:        KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	b := a.core.CurText().Buf
	if a.core.Search.Open || b.Cur.Row != 2 || b.Cur.Col != 6 {
		t.Fatalf("open=%v cur=%+v", a.core.Search.Open, b.Cur)
	}
}

func TestSearchReplaceOne(t *testing.T) {
	a := newTestApp(t, "foo one\nbar\nfoo two\nfoo three\n")
	drive(a, cmdOf(a, a.core.OpenSearchArgs("foo => X", true)))
	if len(a.core.Search.Res.Hits) != 3 {
		t.Fatalf("hits = %d", len(a.core.Search.Res.Hits))
	}
	a.core.HandleSearchKey(core.Key{
		Code:        KeyDown,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	drive(a, cmdOf(a, a.core.HandleSearchKey(altKey(string('1')))))
	if !a.core.Search.Open {
		t.Fatal("panel must stay open")
	}
	if got := a.core.CurText().Buf.Text(); !strings.HasPrefix(got, "foo one\nbar\nX two\nfoo three") {
		t.Fatalf("text = %q", got)
	}
	if len(a.core.Search.Res.Hits) != 2 || a.core.Search.Cursor != 1 {
		t.Fatalf("hits=%d cursor=%d", len(a.core.Search.Res.Hits), a.core.Search.Cursor)
	}
	if h := a.core.Search.Cur(); h == nil || h.Row != 3 {
		t.Fatalf("cursor must be on the next hit: %+v", h)
	}
}

func TestSearchReplaceOneExcludedLine(t *testing.T) {
	a := newTestApp(t, "foo one\nfoo two\n")
	drive(a, cmdOf(a, a.core.OpenSearchArgs("foo => X", true)))
	a.core.HandleSearchKey(core.Key{
		Code:        'x',
		Mod:         core.ModCtrl,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Repeat:      false,
	})
	if !a.core.Search.Res.Hits[0].Skip {
		t.Fatal("ctrl+x must exclude the line")
	}
	drive(a, cmdOf(a, a.core.HandleSearchKey(altKey(string('1')))))
	if got := a.core.CurText().Buf.Text(); !strings.HasPrefix(got, "X one\nfoo two") {
		t.Fatalf("text = %q", got)
	}
	if len(a.core.Search.Skipped) != 0 {
		t.Fatalf("skipped = %v", a.core.Search.Skipped)
	}
}

func TestSearchReplaceOneStillMatching(t *testing.T) {
	a := newTestApp(t, "foo\nfoo\n")
	drive(a, cmdOf(a, a.core.OpenSearchArgs("foo => foobar", true)))
	drive(a, cmdOf(a, a.core.HandleSearchKey(altKey(string('1')))))
	if h := a.core.Search.Cur(); h == nil || h.Row != 1 {
		t.Fatalf("cursor must move past the replaced line: %+v", h)
	}
	if got := a.core.CurText().Buf.Text(); !strings.HasPrefix(got, "foobar\nfoo") {
		t.Fatalf("text = %q", got)
	}
}

// The foot of the search window lists the keys of its table and leaves out
// the ones that do not fit, never cutting one in half.
func TestSearchKeysLine(t *testing.T) {
	items := []core.KeyItem{{Key: "enter", Label: "areakey.search.open", Group: false}, {Key: "tab", Label: "areakey.search.next", Group: false}, {Key: "alt+enter", Label: "areakey.search.replaceall", Group: false}}
	full := ansi.Strip(draw.SearchKeysLine(items, 200))
	for _, want := range []string{"Enter", "Tab", "Alt+Enter"} {
		if !strings.Contains(full, want) {
			t.Errorf("missing %q in %q", want, full)
		}
	}
	w := ansi.StringWidth(" Enter " + i18n.T("areakey.search.open") + "  Tab " + i18n.T("areakey.search.next"))
	short := ansi.Strip(draw.SearchKeysLine(items, w+3))
	if !strings.Contains(short, "Tab") || strings.Contains(short, "Alt") || ansi.StringWidth(short) != w+3 {
		t.Errorf("narrow foot = %q", short)
	}
}
