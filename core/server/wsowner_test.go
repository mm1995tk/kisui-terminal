package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ワークスペースの表とロックは wsManager だけが触る。ほかの型のメソッドが、x.ws.mu・x.ws.reg のように中のフィールドを使うと、ロックの順を
// 知っている場所が散らばるので、wsManager の操作を呼ぶ（テストは除く）。
func TestOnlyWSManagerTouchesItsFields(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	parsed := []*ast.File{}
	fields := []string{}
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, f)
		ast.Inspect(f, func(n ast.Node) bool {
			if ts, ok := n.(*ast.TypeSpec); ok && ts.Name.Name == "wsManager" {
				for _, x := range ts.Type.(*ast.StructType).Fields.List {
					for _, name := range x.Names {
						fields = append(fields, name.Name)
					}
				}
			}
			return true
		})
	}
	if len(fields) == 0 {
		t.Fatal("no fields of wsManager")
	}
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || !slices.Contains(fields, sel.Sel.Name) {
				return true
			}
			if in, ok := sel.X.(*ast.SelectorExpr); ok && in.Sel.Name == "ws" {
				t.Errorf("%s uses the field %s of wsManager", fset.Position(sel.Pos()), sel.Sel.Name)
			}
			return true
		})
	}
}
