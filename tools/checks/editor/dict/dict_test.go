// Package dict checks how the code of shijimi-editor uses its strings
// (pane-apps/editor/internal/dict).
package dict_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

const (
	editor  = "../../../../pane-apps/editor"
	strs    = editor + "/internal/dict"
	command = "../../../../cmd/shj" // says the sentences of the shj command
	manual  = "manual"              // the folder of the manual on the web, which is no code of the editor
	minimum = 500                   // fewer strings than this mean that the test does not find them
)

func japanese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) })
}

// walk calls each with every Go file under dir that is no test, but for those in skip.
func walk(t *testing.T, dir, skip string, each func(*token.FileSet, *ast.File)) {
	t.Helper()
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == manual || filepath.Clean(p) == filepath.Clean(skip)) {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		each(fset, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Every string of dict is used by some code, and code outside dict holds no
// Japanese string.
func TestCodeUsesOnlyDict(t *testing.T) {
	used := map[string]bool{}
	code := func(fset *token.FileSet, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				used[n.Sel.Name] = true
			case *ast.BasicLit:
				if n.Kind == token.STRING && japanese(n.Value) {
					t.Errorf("%s: Japanese string literal in code: %s", fset.Position(n.Pos()), n.Value)
				}
			}
			return true
		})
	}
	walk(t, editor, strs, code)
	walk(t, command, "", code)
	found := 0
	walk(t, strs, "", func(_ *token.FileSet, f *ast.File) {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || !fd.Name.IsExported() {
				continue
			}
			if recv, ok := fd.Recv.List[0].Type.(*ast.Ident); !ok || recv.Name != "Dict" {
				continue
			}
			found++
			if !used[fd.Name.Name] {
				t.Errorf("%s is not used by any code", fd.Name.Name)
			}
		}
	})
	if found < minimum {
		t.Errorf("found only %d strings of dict", found)
	}
}
