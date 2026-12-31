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
			if ts, ok := n.(*ast.TypeSpec); ok && (ts.Name.Name == "wsManager" || ts.Name.Name == "wsDeps") {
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

// ワークスペースの表は Server を知らない。使うものは wsDeps の interface と値だけにする（Server を渡すと、表のどこからでも serve の
// 全部に手が届き、変更の影響が追えなくなる）。
func TestWSManagerDoesNotKnowServer(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	noServer := func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			if star, ok := n.(*ast.StarExpr); ok {
				if id, ok := star.X.(*ast.Ident); ok && (id.Name == "Server" || id.Name == "session") {
					t.Errorf("%s: wsManager uses *%s", fset.Position(id.Pos()), id.Name)
				}
			}
			return true
		})
	}
	types := []string{"wsManager", "wsDeps", "wsShells", "wsContents", "wsWindow", "wsServing"}
	seen := 0
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.TypeSpec:
				if slices.Contains(types, n.Name.Name) {
					seen++
					noServer(n)
				}
			case *ast.FuncDecl:
				if n.Recv == nil {
					return true
				}
				if star, ok := n.Recv.List[0].Type.(*ast.StarExpr); ok {
					if id, ok := star.X.(*ast.Ident); ok && id.Name == "wsManager" {
						noServer(n)
					}
				}
			}
			return true
		})
	}
	if seen != len(types) {
		t.Errorf("found %d of the types %v", seen, types)
	}
}
