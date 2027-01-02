package palette_test

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

func newState() *palette.State {
	s := palette.New()
	return &s
}

func rowsOf(labels ...string) []palette.Item {
	rows := make([]palette.Item, len(labels))
	for i, l := range labels {
		rows[i] = palette.Item{Label: msg.S(l), Detail: msg.S(""), About: nil}
	}
	return rows
}

func key(code rune, mod keys.Mod) keys.Key {
	return keys.Key{Code: code, Mod: mod, Text: "", ShiftedCode: 0, BaseCode: 0, Repeat: false}
}

var enter = key(keys.KeyEnter, 0)

// listed is the labels of the rows shown.
func listed(s *palette.State) []string {
	var out []string
	_, items, _ := s.InView()
	for _, it := range items {
		out = append(out, it.Label.String())
	}
	return out
}

// typeIn types v, and answers with what the palette then gives back for Enter.
func typeIn(s *palette.State, v string, commands []palette.Command) []palette.Outcome {
	s.Take(keys.Paste{Content: v}, commands)
	return s.Take(enter, commands)
}

func wantOutcomes(t *testing.T, got []palette.Outcome, want ...palette.Outcome) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("outcomes %#v, want %#v", got, want)
	}
}

// The files under the root are listed without the folders that are skipped, and
// Enter opens the one that matches.
func TestShowOpensAFile(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"a.go", "sub/b.go", ".git/config"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := newState()
	s.Show(root, "")
	s.Fit(nil, 60)
	if got := listed(s); !slices.Equal(got, []string{"a.go", "b.go"}) {
		t.Errorf("listed %v", got)
	}
	wantOutcomes(t, typeIn(s, "b.go", nil), palette.Open{File: filepath.Join("sub", "b.go"), Line: 0, Col: 0})
	if s.Open() {
		t.Error("still open")
	}

	s.Show(root, "")
	wantOutcomes(t, typeIn(s, "zzz", nil))
}

// A line, and a column, typed after the name go with the file that matches the
// name. A name that has a ":" in it still matches as it is.
func TestShowOpensAFileAtALine(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"main.go", "odd:12.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		typed string
		want  palette.Open
	}{
		{typed: "main.go:120", want: palette.Open{File: "main.go", Line: 120, Col: 0}},
		{typed: "mago:120:8", want: palette.Open{File: "main.go", Line: 120, Col: 8}},
		{typed: " main.go:7: ", want: palette.Open{File: "main.go", Line: 7, Col: 0}},
		{typed: "main.go:", want: palette.Open{File: "main.go", Line: 0, Col: 0}},
		{typed: "main.go:99999999999999999999", want: palette.Open{File: "main.go", Line: math.MaxInt, Col: 0}},
		{typed: "odd:12", want: palette.Open{File: "odd:12.txt", Line: 0, Col: 0}},
		{typed: "odd:12.txt:3", want: palette.Open{File: "odd:12.txt", Line: 3, Col: 0}},
	} {
		s := newState()
		s.Show(root, "")
		wantOutcomes(t, typeIn(s, c.typed, nil), c.want)
	}
	s := newState()
	s.Show(root, "")
	wantOutcomes(t, typeIn(s, "main.go:x", nil))
}

// ">" lists the commands and runs the one that matches, by its place among all.
func TestShowRunsACommand(t *testing.T) {
	commands := []palette.Command{{Name: msg.S("Save"), Key: msg.S("Ctrl+S"), Cmd: "", Ex: "w"}, {Name: msg.S("Quit"), Key: msg.S("Ctrl+Q"), Cmd: "", Ex: "q"}}
	s := newState()
	s.Show(t.TempDir(), ">")
	s.Fit(commands, 60)
	if got := listed(s); !slices.Equal(got, []string{"Save", "Quit"}) {
		t.Errorf("listed %v", got)
	}
	wantOutcomes(t, typeIn(s, "qt", commands), palette.Run{Index: 1})
}

// ":" gives the line after it.
func TestShowGivesALine(t *testing.T) {
	s := newState()
	s.Show(t.TempDir(), "")
	wantOutcomes(t, typeIn(s, ": 12 ", nil), palette.Line{Text: "12"})
}

// A list is filtered by what is typed, and the pick is the index in all of it.
func TestPick(t *testing.T) {
	s := newState()
	s.Pick(msg.S("Theme"), rowsOf("dark", "light", "solar"))
	s.Fit(nil, 60)
	if got := listed(s); !slices.Equal(got, []string{"dark", "light", "solar"}) {
		t.Errorf("listed %v", got)
	}
	wantOutcomes(t, typeIn(s, "sol", nil), palette.Picked{Index: 2, Key: "enter"})

	s.Pick(msg.S("Theme"), rowsOf("dark", "light"))
	s.Fit(nil, 60)
	down := key('j', keys.ModCtrl)
	for range 3 { // stops at the last row
		s.Take(down, nil)
	}
	wantOutcomes(t, s.Take(enter, nil), palette.Picked{Index: 1, Key: "enter"})

	s.Pick(msg.S("Theme"), rowsOf("dark"))
	wantOutcomes(t, typeIn(s, "zzz", nil))
}

// A question gives back what is entered, spaces and all, and Esc gives nothing.
func TestAsk(t *testing.T) {
	s := newState()
	s.Ask(msg.S("name"), "a")
	wantOutcomes(t, typeIn(s, " b ", nil), palette.Answered{Text: "a b "})

	s.Ask(msg.S("name"), "a")
	wantOutcomes(t, s.Take(key(keys.KeyEscape, 0), nil))
	if s.Open() {
		t.Error("still open after Esc")
	}
}

// A live list is not filtered here: each change of the query is told, and the
// rows are the ones it is given.
func TestPickLive(t *testing.T) {
	s := newState()
	s.PickLive(msg.S("Symbols"))
	if !s.Live() {
		t.Fatal("not live")
	}
	wantOutcomes(t, s.Take(keys.Paste{Content: "x"}, nil), palette.Typed{})
	wantOutcomes(t, s.Take(key(keys.KeyLeft, 0), nil)) // the query is the same
	s.Relist(rowsOf("one", "two"))
	s.Fit(nil, 60)
	if got := listed(s); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("listed %v", got)
	}
	s.Take(key(keys.KeyDown, 0), nil)
	wantOutcomes(t, s.Take(enter, nil), palette.Picked{Index: 1, Key: "enter"})
	if s.Live() {
		t.Error("live after it closed")
	}
}
