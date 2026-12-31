package language

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// goFile is a file in dir whose tab is open on the servers of s, in d.
func goFile(t *testing.T, s *State, d *desk.State, dir, name, src string) *desk.Tab {
	t.Helper()
	tab := tabOf(t, dir, name, src)
	d.Add(tab)
	for _, err := range s.Attach(tab) {
		t.Fatal(err)
	}
	cs, _ := s.clientsFor(tab)
	for _, c := range cs {
		select {
		case <-c.Ready():
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not initialize", c.Name)
		}
	}
	return tab
}

func tabOf(t *testing.T, dir, name, src string) *desk.Tab {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := buffer.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return desk.NewTab(b)
}

// served is the language servers of dir, a server that answers with answer in place of
// each, and an editor with nothing open.
func served(t *testing.T, dir string, answer lsptest.Answer) (*State, *desk.State) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, err := settings.Load(dir, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, dir)
	s.servers.Launch = lsptest.Start(map[string]any{
		"hoverProvider":              true,
		"completionProvider":         map[string]any{},
		"documentFormattingProvider": true,
	}, answer)
	t.Cleanup(s.Stop)
	d := desk.New(desk.Place{Root: dir, Top: "", Single: false}, nil)
	return &s, &d
}

// answer is what the one request of outs is answered with.
func answer(t *testing.T, outs []Outcome) Reply {
	t.Helper()
	if len(outs) != 1 {
		t.Fatalf("outcomes = %#v", outs)
	}
	a, ok := outs[0].(Ask)
	if !ok {
		t.Fatalf("outcomes = %#v", outs)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	return a.Run(ctx)
}

// An answer that comes after the person went to another file shows nothing there.
func TestLateAnswersShowNothingInAnotherFile(t *testing.T) {
	dir := t.TempDir()
	s, d := served(t, dir, func(method string, _ json.RawMessage) any {
		if method == "textDocument/hover" {
			return map[string]any{"contents": "about it"}
		}
		return []any{map[string]any{"label": "alpha"}}
	})
	first := goFile(t, s, d, dir, "a.go", "al\n")
	hover, completion := answer(t, s.Hover(d, first)), answer(t, s.Completion(d, first))

	d.Add(tabOf(t, dir, "b.go", "al\n"))
	if outs := s.Take(hover, d, true); s.HoverShown(d) || outs != nil {
		t.Errorf("the hover of a.go shows in b.go; %#v", outs)
	}
	if s.Take(completion, d, true); s.Completing(d) {
		t.Error("the candidates for a.go show in b.go")
	}

	d.Show(first)
	if s.Take(completion, d, false); s.Completing(d) {
		t.Error("the candidates show though typing has ended")
	}
	if s.Take(completion, d, true); !s.Completing(d) {
		t.Error("the candidates do not show in a.go")
	}
	if s.Take(hover, d, true); !s.Popups().Hover().Open() {
		t.Error("the hover does not show in a.go")
	}
}

// The text that is formatted is the one that was asked about, not the one shown now.
func TestFormattingGoesIntoItsOwnFile(t *testing.T) {
	dir := t.TempDir()
	s, d := served(t, dir, func(string, json.RawMessage) any {
		at := lspdata.Position{Line: 0, Character: 0}
		return []lspdata.TextEdit{{Range: lspdata.Range{Start: at, End: at}, NewText: "// new\n"}}
	})
	first := goFile(t, s, d, dir, "a.go", "one\n")
	reply := answer(t, s.Format(d, first, true))
	second := tabOf(t, dir, "b.go", "one\n")
	d.Add(second)

	outs := s.Take(reply, d, false)
	if len(outs) != 1 || outs[0] != (Formatted{Tab: first, Save: true}) {
		t.Errorf("outcomes = %#v", outs)
	}
	if got := first.Buf.Text(); got != "// new\none\n" || second.Buf.Text() != "one\n" {
		t.Errorf("a.go = %q, b.go = %q", got, second.Buf.Text())
	}
}

// The line of a place in a file that is not open is read from the file, which a
// device is not.
func TestLineOfReadsOnlyRegularFiles(t *testing.T) {
	zero := filepath.Join(t.TempDir(), "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if got := lineOf(nil, zero, 0); got != "" {
		t.Errorf("read /dev/zero: %q", got)
	}
}
