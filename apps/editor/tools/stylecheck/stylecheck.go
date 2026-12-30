// Package stylecheck holds the checks of how this module writes values that no
// linter of golangci-lint makes (AGENTS.md, "How values are written"): a test
// of this package runs them over every package of the module.
//
//   - A struct literal names its fields: T{A: 1, B: 2}, never T{1, 2}.
//   - A pointer to a new struct is taken from a variable: x := T{...} and &x,
//     never &T{...}.
//   - A struct made in a function gets its fields in its literal: after
//     var x T, x := T{...} or x := new(T), no x.F = ... follows.
//   - What a feature holds is changed by the feature only (held.go).
package stylecheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// A Finding is one place that breaks a rule.
type Finding struct {
	Pos  token.Position
	Rule string
}

func (f Finding) String() string { return fmt.Sprintf("%s: %s", f.Pos, f.Rule) }

type listed struct {
	ImportPath   string
	Dir          string
	Export       string
	GoFiles      []string
	TestGoFiles  []string
	XTestGoFiles []string
	Module       *struct{ Main bool }
	DepOnly      bool
	Standard     bool
}

// Check type-checks every package of the module in dir, its tests too, and
// returns what breaks the rules.
func Check(dir string) ([]Finding, error) {
	cmd := exec.Command("go", "list", "-e", "-export", "-deps", "-test", "-json", "./...")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	exports := map[string]string{}
	var mine []listed
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listed
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if p.Module != nil && p.Module.Main && !p.DepOnly && !strings.HasSuffix(p.ImportPath, ".test") {
			mine = append(mine, p)
		}
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		f, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(f)
	})
	var found []Finding
	seen := map[string]bool{}
	for _, p := range mine {
		// "p [p.test]" (the package with its tests) and "p_test [p.test]" are
		// listed as well as p; check each of their files once
		for _, files := range [][]string{append(append([]string{}, p.GoFiles...), p.TestGoFiles...), p.XTestGoFiles} {
			if len(files) == 0 {
				continue
			}
			key := p.Dir + fmt.Sprint(files)
			if seen[key] {
				continue
			}
			seen[key] = true
			var syntax []*ast.File
			for _, f := range files {
				af, err := parser.ParseFile(fset, filepath.Join(p.Dir, f), nil, parser.SkipObjectResolution)
				if err != nil {
					return nil, err
				}
				syntax = append(syntax, af)
			}
			info2 := types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			info := &info2
			conf := types.Config{Importer: imp, Error: func(error) {}}
			path := p.ImportPath
			if files[0] == firstOf(p.XTestGoFiles) {
				path += "_test"
			}
			pkg, _ := conf.Check(path, fset, syntax, info)
			for _, af := range syntax {
				found = append(found, checkFile(fset, af, info)...)
				if !strings.HasSuffix(fset.Position(af.Pos()).Filename, "_test.go") {
					found = append(found, checkHeld(fset, af, pkg, info)...)
				}
			}
		}
	}
	// a file of a package is checked again with its tests; keep one of each
	uniq := map[string]Finding{}
	for _, f := range found {
		uniq[f.String()] = f
	}
	found = found[:0]
	for _, f := range uniq {
		found = append(found, f)
	}
	sort.Slice(found, func(i, j int) bool { return found[i].String() < found[j].String() })
	return found, nil
}

func firstOf(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func isStruct(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

func checkFile(fset *token.FileSet, f *ast.File, info *types.Info) []Finding {
	var out []Finding
	report := func(n ast.Node, rule string) {
		out = append(out, Finding{Pos: fset.Position(n.Pos()), Rule: rule})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if len(n.Elts) > 0 && isStruct(info.TypeOf(n)) {
				if _, ok := n.Elts[0].(*ast.KeyValueExpr); !ok {
					report(n, "a struct literal without the names of its fields")
				}
			}
		case *ast.UnaryExpr:
			if cl, ok := n.X.(*ast.CompositeLit); ok && n.Op == token.AND && isStruct(info.TypeOf(cl)) {
				report(n, "&T{...}: make the value with x := T{...} and pass &x")
			}
		case *ast.FuncDecl:
			if n.Body != nil {
				out = append(out, checkAssigns(fset, n.Body, info)...)
			}
		case *ast.FuncLit:
			out = append(out, checkAssigns(fset, n.Body, info)...)
		}
		return true
	})
	return out
}

// made reports whether e makes a new struct value: T{...} or new(T).
func made(e ast.Expr, info *types.Info) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return isStruct(info.TypeOf(e))
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "new" && len(e.Args) == 1 {
			if _, ok := info.Uses[id].(*types.Builtin); ok {
				return isStruct(info.TypeOf(e.Args[0]))
			}
		}
	}
	return false
}

// checkAssigns finds x.F = ... after x was made in body (var x T, x := T{...},
// x := new(T)). The literals of functions inside body are checked on their own.
func checkAssigns(fset *token.FileSet, body *ast.BlockStmt, info *types.Info) []Finding {
	fresh := map[types.Object]bool{}
	var out []Finding
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeclStmt:
			gd, ok := n.Decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				return true
			}
			for _, s := range gd.Specs {
				vs := s.(*ast.ValueSpec)
				for i, name := range vs.Names {
					obj := info.Defs[name]
					if obj == nil {
						continue
					}
					if len(vs.Values) == 0 && isStruct(obj.Type()) || i < len(vs.Values) && made(vs.Values[i], info) {
						fresh[obj] = true
					}
				}
			}
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE && len(n.Lhs) == len(n.Rhs) {
				for i, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						if obj := info.Defs[id]; obj != nil && made(n.Rhs[i], info) {
							fresh[obj] = true
						}
					}
				}
			}
			if n.Tok != token.ASSIGN {
				return true
			}
			for _, l := range n.Lhs {
				sel, ok := ast.Unparen(l).(*ast.SelectorExpr)
				if !ok {
					continue
				}
				root := sel.X
				for {
					if s, ok := ast.Unparen(root).(*ast.SelectorExpr); ok {
						root = s.X
						continue
					}
					break
				}
				if id, ok := ast.Unparen(root).(*ast.Ident); ok && fresh[info.Uses[id]] {
					if s := info.Selections[sel]; s != nil && s.Kind() == types.FieldVal {
						out = append(out, Finding{Pos: fset.Position(l.Pos()), Rule: id.Name + ".F = ... after " + id.Name + " was made: give the field in the literal"})
					}
				}
			}
		}
		return true
	})
	return out
}
