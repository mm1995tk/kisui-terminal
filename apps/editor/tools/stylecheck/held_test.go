package stylecheck

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"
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
	fset := token.NewFileSet()
	std := importer.ForCompiler(fset, "source", nil)
	made := map[string]*types.Package{}
	check := func(path, src string) (*ast.File, *types.Package, *types.Info) {
		f, err := parser.ParseFile(fset, path+".go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		conf := types.Config{Importer: importerFunc(func(p string) (*types.Package, error) {
			if pkg := made[p]; pkg != nil {
				return pkg, nil
			}
			return std.Import(p)
		})}
		pkg, err := conf.Check(path, fset, []*ast.File{f}, &info)
		if err != nil {
			t.Fatal(err)
		}
		made[path] = pkg
		return f, pkg, &info
	}
	check("m/internal/core/internal/feature/part", feature)
	f, pkg, info := check("m/internal/core/internal/state", user)
	var got, want []string
	for _, x := range checkHeld(fset, f, pkg, info) {
		got = append(got, fmt.Sprint(x.Pos.Line))
	}
	for i, l := range strings.Split(user, "\n") {
		if strings.HasSuffix(l, "// no") {
			want = append(want, fmt.Sprint(i+1))
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("stopped at the lines %v, want %v", got, want)
	}
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }
