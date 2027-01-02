package held_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/tools/checks/editor/held"
)

// feature is a package of a feature for TestHeld.
const feature = `package part

type Row struct{ N int }

type State struct {
	Open bool
	list []int
	set  map[string]bool
	row  *Row
}

func PartsForTest(s *State) *bool { return &s.Open }

func (s *State) List() []int          { return s.list }
func (s *State) Set() map[string]bool { return s.set }
func (s *State) Row() *Row            { return s.row }
func (s *State) Rows() []*Row         { return nil }
`

// The lines that end in "// no" are the ones the check stops at.
const user = `package user

import (
	"slices"

	"m/internal/core/internal/feature/part"
)

type all struct {
	part part.State
	kept []int
	rows part.Row
}


func (a *all) direct() {
	a.part.Open = true // no
	_ = part.PartsForTest(&a.part) // no
	a.part.List()[0] = 1 // no
	a.part.Set()["x"] = true // no
	a.part.Row().N++ // no
	delete(a.part.Set(), "x") // no
	slices.Sort(a.part.List()) // no
	a.rows.N = 1 // no
}

func (a *all) later() {
	l := a.part.List()
	l[0] = 1 // no
	m := l[1:]
	m[0] = 1 // no
	for _, r := range a.part.Rows() {
		r.N = 1 // no
	}
	func() { l[0] = 2 }() // no
	l = []int{1}
	l[0] = 1
}

func (a *all) fine() []int {
	r := part.Row{N: 1}
	r.N = 2
	n := a.part.List()[0]
	n++
	own := slices.Clone(a.part.List())
	own[0] = n
	row := *a.part.Row()
	row.N = 3
	return append(a.part.List(), n)
}

func set(l []int) { l[0] = 1 }

// What the check does not see.
func (a *all) missed() {
	set(a.part.List())
	a.kept = a.part.List()
	a.kept[0] = 1
}
`

func TestHeld(t *testing.T) {
	t.Setenv("GOFLAGS", "") // the module made here has no vendor folder
	dir := t.TempDir()
	for path, text := range map[string]string{
		"go.mod": "module m\n\ngo 1.24\n",
		"internal/core/internal/feature/part/part.go": feature,
		"internal/core/internal/state/user.go":        user,
	} {
		file := filepath.Join(dir, path)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	found, err := held.Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got, want []string
	for _, x := range found {
		got = append(got, fmt.Sprintf("%s:%d", filepath.Base(x.Pos.Filename), x.Pos.Line))
	}
	for i, l := range strings.Split(user, "\n") {
		if strings.HasSuffix(l, "// no") {
			want = append(want, fmt.Sprintf("user.go:%d", i+1))
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("stopped at the lines %v, want %v", got, want)
	}
}

// The code of the editor keeps the rule.
func TestEditor(t *testing.T) {
	found, err := held.Check("../../../../pane-apps/editor")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Error(f)
	}
}
