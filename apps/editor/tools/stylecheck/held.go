package stylecheck

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// holders are in the paths of the packages that hold state: those of the features, and
// the desk.
var holders = []string{"/internal/core/internal/feature/", "/internal/core/internal/desk"}

// holds reports whether pkg is one of them.
func holds(pkg *types.Package) bool {
	return slices.ContainsFunc(holders, func(h string) bool { return strings.Contains(pkg.Path(), h) })
}

// writers are the functions that change the slice or map given first. append is not
// one of them: it is how a list made for the caller is added to.
var writers = map[string]bool{
	"delete": true, "clear": true, "copy": true,
	"slices.Sort": true, "slices.SortFunc": true, "slices.SortStableFunc": true, "slices.Reverse": true,
	"slices.Delete": true, "slices.DeleteFunc": true, "slices.Insert": true, "slices.Replace": true,
	"slices.Compact": true, "slices.CompactFunc": true,
	"sort.Slice": true, "sort.SliceStable": true, "sort.Strings": true, "sort.Ints": true, "sort.Sort": true, "sort.Stable": true,
	"maps.Copy": true, "maps.DeleteFunc": true,
}

// checkHeld finds the writes in f, a file of pkg, to what a feature holds: to a field
// of its state, and to the slice, map or pointer that a method of another package gave.
// A getter gives those without a copy, so a write to them would change the state
// behind its methods.
//
// It follows a value through the variables of one function. It does not see a write in
// a function the value is passed to, nor one after it was kept in a field: those are
// for the review.
func checkHeld(fset *token.FileSet, f *ast.File, pkg *types.Package, info *types.Info) []Finding {
	var out []Finding
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		h := held{pkg: pkg, info: info, given: map[types.Object]bool{}}
		report := func(n ast.Node, rule string) {
			out = append(out, Finding{Pos: fset.Position(n.Pos()), Rule: rule})
		}
		write := func(l ast.Expr) {
			switch {
			case h.ofFeature(l):
				report(l, "a write to a field of a feature's state: give the feature a method that says what happened")
			case h.ofGetter(l):
				report(l, "a write to what a method gave: it is the state itself, not a copy")
			}
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					write(l)
					if len(n.Lhs) == len(n.Rhs) {
						h.assign(l, n.Rhs[i])
					}
				}
			case *ast.IncDecStmt:
				write(n.X)
			case *ast.RangeStmt:
				if n.Value != nil {
					h.assign(n.Value, n.X)
				}
			case *ast.CallExpr:
				if forTests(n) && !strings.HasSuffix(pkg.Path(), "/coretest") {
					report(n, types.ExprString(n.Fun)+" is only for tests")
				}
				if len(n.Args) > 0 && writers[types.ExprString(n.Fun)] && (h.reaches(n.Args[0]) || h.ofFeature(n.Args[0])) {
					report(n, types.ExprString(n.Fun)+" of what a feature holds: it is the state itself, not a copy")
				}
			}
			return true
		})
	}
	return out
}

// forTests reports whether c calls a function that gives a test the insides of a
// feature: its name says so.
func forTests(c *ast.CallExpr) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	return ok && strings.HasSuffix(sel.Sel.Name, "ForTest")
}

// held follows, in one function of pkg, what methods of other packages gave.
type held struct {
	pkg   *types.Package
	info  *types.Info
	given map[types.Object]bool // the variables that hold a part of it
}

// assign notes whether the variable l holds from now on a part of what a method gave.
func (h held) assign(l, r ast.Expr) {
	id, ok := l.(*ast.Ident)
	if !ok {
		return
	}
	if obj := h.info.ObjectOf(id); obj != nil {
		h.given[obj] = shares(obj.Type()) && h.reaches(r)
	}
}

// shares reports whether a copy of a value of t still changes the same thing.
func shares(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Slice, *types.Map, *types.Pointer:
		return true
	}
	return false
}

// reaches reports whether e is a part of what a method of another package of the
// editor gave. What a field of a struct of pkg holds is pkg's, whoever gave the struct.
func (h held) reaches(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return h.given[h.info.ObjectOf(e)]
	case *ast.SelectorExpr:
		return !h.own(e) && h.reaches(e.X)
	case *ast.IndexExpr:
		return h.reaches(e.X)
	case *ast.SliceExpr:
		return h.reaches(e.X)
	case *ast.StarExpr:
		return h.reaches(e.X)
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		fn, ok := h.info.Uses[sel.Sel].(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() == h.pkg.Path() || !strings.Contains(fn.Pkg().Path(), "/internal/core/internal/") {
			return false
		}
		sig := fn.Signature()
		return sig.Recv() != nil && sig.Results().Len() == 1 && shares(sig.Results().At(0).Type())
	}
	return false
}

// own reports whether e is a field of a struct of pkg.
func (h held) own(e ast.Expr) bool {
	v := h.field(e)
	return v != nil && v.Pkg() == h.pkg
}

// ofGetter reports whether a write to l changes what a method gave.
func (h held) ofGetter(l ast.Expr) bool {
	l = ast.Unparen(l)
	if _, ok := l.(*ast.Ident); ok {
		return false // the variable, not what it holds
	}
	return h.reaches(l)
}

// ofFeature reports whether l is, or is a part of, a field of a struct of a feature that
// is not a copy in a variable of the function.
func (h held) ofFeature(l ast.Expr) bool {
	for {
		l = ast.Unparen(l)
		if v := h.field(l); v != nil && v.Pkg() != nil && v.Pkg() != h.pkg && holds(v.Pkg()) {
			return !h.copied(l)
		}
		switch e := l.(type) {
		case *ast.SelectorExpr:
			l = e.X
		case *ast.IndexExpr:
			l = e.X
		case *ast.SliceExpr:
			l = e.X
		case *ast.StarExpr:
			l = e.X
		default:
			return false
		}
	}
}

// field is the field that e selects, or nil.
func (h held) field(e ast.Expr) *types.Var {
	if sel, ok := e.(*ast.SelectorExpr); ok {
		if s := h.info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
			return s.Obj().(*types.Var)
		}
	}
	return nil
}

// copied reports whether the field l is in a struct that is the value of a variable, or
// an element of a list in one: outcomes and what is drawn are built like that.
func (h held) copied(l ast.Expr) bool {
	for {
		sel, ok := ast.Unparen(l).(*ast.SelectorExpr)
		if !ok {
			break
		}
		if _, ptr := h.info.TypeOf(sel.X).Underlying().(*types.Pointer); ptr {
			return false
		}
		l = sel.X
	}
	id, ok := ast.Unparen(l).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = h.info.ObjectOf(id).(*types.Var)
	return ok
}
