package textview

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// message is any of the messages Serve writes.
type message struct {
	Event  string            `json:"event"`
	Error  string            `json:"error"`
	Total  int               `json:"total"`
	Cols   int               `json:"cols"`
	Colors map[string]string `json:"colors"`
	ID     int               `json:"id"`
	Rev    int               `json:"rev"`
	From   int               `json:"from"`
	Lines  []Line            `json:"lines"`
}

// serve runs Serve on a file named name that holds text.
func serve(t *testing.T, name, text string) (ask func(id, from, to int), next func() message) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := Serve(path, true, inR, outW, error.Error)
		outW.Close()
		done <- err
	}()
	t.Cleanup(func() {
		inW.Close()
		go io.Copy(io.Discard, outR) // what the test did not read must not hold Serve up
		if err := <-done; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	dec := json.NewDecoder(outR)
	return func(id, from, to int) {
			if err := json.NewEncoder(inW).Encode(Request{ID: id, From: from, To: to}); err != nil {
				t.Fatal(err)
			}
		}, func() message {
			var m message
			if err := dec.Decode(&m); err != nil {
				t.Fatal(err)
			}
			return m
		}
}

func textOf(l Line) string {
	var b strings.Builder
	for _, sp := range l.Text {
		b.WriteString(sp[1])
	}
	return b.String()
}

func TestServeGivesTheLinesAskedFor(t *testing.T) {
	ask, next := serve(t, "a.go", "package a\n\nfunc f() {\n\t// 全角\n}\n")
	m := next()
	if m.Event != "opened" || m.Total != 6 || m.Cols != 11 || m.Colors[string(core.StyleLineNo)] == "" {
		t.Fatalf("first message: %+v", m)
	}
	if m = next(); m.Event != "changed" || m.Rev != 1 {
		t.Fatalf("after the lexing: %+v", m)
	}
	ask(7, 2, 5)
	m = next()
	if m.ID != 7 || m.Rev != 1 || m.From != 2 || len(m.Lines) != 3 {
		t.Fatalf("answer: %+v", m)
	}
	if got := textOf(m.Lines[1]); got != "\t// 全角" {
		t.Errorf("line 3 = %q", got)
	}
	if first := m.Lines[0].Text[0]; first[0] != "syntax.keyword" || first[1] != "func" {
		t.Errorf("the first run = %q", first)
	}
	if g := m.Lines[1].Guides; len(g) != 1 || g[0] != 0 {
		t.Errorf("guides = %v", g)
	}
	// outside the file
	ask(8, 5, 900)
	if m = next(); len(m.Lines) != 1 {
		t.Errorf("past the end: %+v", m)
	}
	ask(9, -5, -1)
	if m = next(); len(m.Lines) != 0 {
		t.Errorf("before the start: %+v", m)
	}
}

func TestServeCutsWhatIsTooLong(t *testing.T) {
	ask, next := serve(t, "a.txt", strings.Repeat("x", maxRunes+1)+"\n"+strings.Repeat("y", maxRunes)+strings.Repeat("\n", 2*maxLines))
	next()
	ask(1, 0, 2*maxLines)
	m := next()
	if m.Event == "changed" { // the lexing may end first
		m = next()
	}
	if len(m.Lines) != maxLines {
		t.Errorf("%d lines in one answer", len(m.Lines))
	}
	if l := m.Lines[0]; len(textOf(l)) != maxRunes || !l.Cut {
		t.Errorf("a long line: %d, cut %v", len(textOf(l)), l.Cut)
	}
	if l := m.Lines[1]; len(textOf(l)) != maxRunes || l.Cut {
		t.Errorf("a line as long as it may be: %d, cut %v", len(textOf(l)), l.Cut)
	}
}

func TestServeSaysWhyAFileIsRefused(t *testing.T) {
	var out strings.Builder
	if err := Serve(t.TempDir(), true, strings.NewReader(""), &out, error.Error); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"event":"failed"`) {
		t.Errorf("a folder: %s", out.String())
	}
}
