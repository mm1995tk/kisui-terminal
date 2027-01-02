// Package held checks that what a feature of shijimi-editor holds is changed by the
// feature only (pane-apps/editor/AGENTS.md, "Who changes the state of a feature"): a test of
// this package runs it over the code of the editor, tests excepted.
package held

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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// A Finding is one place that breaks a rule.
type Finding struct {
	Pos  token.Position
	Rule string
}

func (f Finding) String() string { return fmt.Sprintf("%s: %s", f.Pos, f.Rule) }

type listed struct {
	ImportPath string
	Dir        string
	Export     string
	GoFiles    []string
	Module     *struct{ Main bool }
	DepOnly    bool
}

// Check type-checks every package under dir, but for its tests, and returns what
// breaks the rule.
func Check(dir string) ([]Finding, error) {
	// go test keeps its last result while the files and folders the test itself opened are
	// the same; it does not know what go list read. Look at each folder, so that a new file counts.
	if err := filepath.WalkDir(dir, func(_ string, _ fs.DirEntry, err error) error { return err }); err != nil {
		return nil, err
	}
	cmd := exec.Command("go", "list", "-export", "-deps", "-json", "./...")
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
		if p.Module != nil && p.Module.Main && !p.DepOnly {
			mine = append(mine, p)
		}
	}
	if len(mine) == 0 {
		return nil, fmt.Errorf("no packages under %s", dir)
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
	for _, p := range mine {
		var syntax []*ast.File
		for _, f := range p.GoFiles {
			af, err := parser.ParseFile(fset, filepath.Join(p.Dir, f), nil, parser.SkipObjectResolution)
			if err != nil {
				return nil, err
			}
			syntax = append(syntax, af)
		}
		info := types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Defs:       map[*ast.Ident]types.Object{},
			Uses:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		conf := types.Config{Importer: imp}
		pkg, err := conf.Check(p.ImportPath, fset, syntax, &info)
		if err != nil {
			return nil, err
		}
		for _, af := range syntax {
			found = append(found, checkHeld(fset, af, pkg, &info)...)
		}
	}
	return found, nil
}
