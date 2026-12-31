package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// module is the import path of the repository.
const module = "github.com/mm1995tk/kisui-terminal/apps/editor/"

// The layers of core, from the top (AGENTS.md, "Layers of core"):
//
//	internal/core                   names for ui what they may use (api_*.go), and nothing else
//	internal/core/internal/state    the editor itself (State): connects the parts
//	internal/core/internal/scene    says what is on the screen, and changes nothing
//	internal/core/internal/stage    opens the files and moves the keys and the cursor
//	internal/core/internal/flow     one package for each exchange with the outside
//	internal/core/internal/shape    makes the shapes the UIs draw from the features
//	internal/core/internal/desk     what is open in the editor, built from the features
//	internal/core/internal/feature  one package for each feature
//	internal/core/internal/external the connections to the outside
//	internal/core/internal/...      the parts the others are built from (partFolders)
//
// state may import all below it. scene may import flow, shape, desk, the features and the
// parts, stage the same without shape, and neither the other nor the connections to the
// outside. flow may import desk, the features, the parts and the
// connections to the outside, and not another flow. desk may import the features, the parts and the
// connections to the outside. shape may import the features and the parts. feature
// and external may import the parts, and neither the other nor one another.

// partFolders are the folders of the parts under internal/core/internal, named
// after what is in them. A folder imports only those before it, and the packages
// of one folder may import one another.
var partFolders = []string{
	"msg",      // a message for the user (one package)
	"settings", // the settings (one package)
	"keys",     // what the user types (one package)
	"system",   // commands, files and git work trees
	"text",     // the text being edited, and searching and comparing it
	"color",    // the colors, and those of source code
	"protocol", // the values exchanged with the outside
	"screen",   // the form of what is shown
}

// inCore reports whether pkg is core or lies under it. The rest of internal/ is
// what the UIs share.
func inCore(pkg string) bool {
	return pkg == "internal/core" || strings.HasPrefix(pkg, "internal/core/")
}

// isTestHelper reports whether pkg is only for tests: internal/core/coretest,
// which hands the tests of ui what they need of internal/core/internal, or a fake
// that stands in for the outside, or internal/dict/dicttest, which says which string
// a text is. The name of the package says it.
func isTestHelper(pkg string) bool {
	return strings.HasSuffix(pkg, "test") || strings.HasSuffix(pkg, "fake")
}

// importsOf lists, for each package that patterns name, the packages of this
// module it imports, both without the module's path. tests adds what its tests
// import.
func importsOf(t *testing.T, tests bool, patterns ...string) map[string][]string {
	t.Helper()
	f := `{{.ImportPath}} {{join .Imports " "}}`
	if tests {
		f += ` {{join .TestImports " "}} {{join .XTestImports " "}}`
	}
	out, err := exec.Command("go", append([]string{"list", "-f", f}, patterns...)...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	m := map[string][]string{}
	for line := range strings.Lines(string(out)) {
		f := strings.Fields(line)
		pkg := strings.TrimPrefix(f[0], module)
		m[pkg] = nil
		for _, imp := range f[1:] {
			if p, ok := strings.CutPrefix(imp, module); ok {
				m[pkg] = append(m[pkg], p)
			}
		}
	}
	if len(m) == 0 {
		t.Fatalf("go list %v: no packages", patterns)
	}
	return m
}

// layerOf is the layer a package of core is in and its name there, with the
// packages under it counted as the package itself (external/prhost/glabfake is
// external, prhost). The name is "" for a layer that is one package, such as state,
// and the layer is "" for what is not under internal/core/internal.
func layerOf(pkg string) (layer, name string) {
	rest, ok := strings.CutPrefix(pkg, "internal/core/internal/")
	if !ok {
		return "", pkg
	}
	layer, name, _ = strings.Cut(rest, "/")
	name, _, _ = strings.Cut(name, "/")
	return layer, name
}

// isDict reports whether pkg is the strings, which every part of core uses, or the
// help of their tests (TestOnlyTestsImportTestHelpers keeps it in the tests).
func isDict(pkg string) bool {
	return pkg == "internal/dict" || pkg == "internal/dict/dicttest"
}

// Every package under internal/core/internal is in a layer and imports only what its
// layer may, in its tests too. All of them may use the strings (internal/dict), and
// the tests of external the fakes there. What lies under a package is a fake of it,
// so that nothing else passes for a part of that package.
func TestLayersOfCore(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "./...") {
		layer, name := layerOf(pkg)
		below := partFolders // what the layer may import
		switch at := slices.Index(partFolders, layer); {
		case layer == "":
			continue // TestOnlyCoreImportsExternal
		case layer == "state" || layer == "scene" || layer == "stage" || layer == "desk" || layer == "shape":
			if name != "" {
				t.Errorf("%s: internal/core/internal/%s is one package", pkg, layer)
			}
			if layer == "state" {
				continue // it may import every layer
			}
			below = append(slices.Clone(partFolders), "feature")
			switch layer {
			case "desk":
				below = append(below, "external")
			case "scene":
				below = append(below, "desk", "flow", "shape")
			case "stage":
				below = append(below, "desk", "flow")
			}
		case layer == "flow":
			below = append(slices.Clone(partFolders), "feature", "external", "desk")
		case at >= 0:
			below = partFolders[:at+1]
		case layer != "feature" && layer != "external":
			t.Errorf("%s is in no layer: put it in internal/core/internal/state, scene, stage, desk or shape, under flow, feature or external, or in one of partFolders", pkg)
			continue
		}
		if pkg != path.Join("internal/core/internal", layer, name) && !isTestHelper(pkg) {
			t.Errorf("%s lies under another package and its name does not say it is for tests (...test, ...fake)", pkg)
		}
		for _, imp := range imports {
			impLayer, impName := layerOf(imp)
			same := impLayer == layer && impName == name
			fake := (layer == "external" || layer == "flow") && impLayer == "external" && isTestHelper(imp)
			if same || slices.Contains(below, impLayer) || fake || isDict(imp) {
				continue
			}
			t.Errorf("%s imports %s: a package of %s imports only internal/dict and packages of %s", pkg, imp, layer, strings.Join(below, ", "))
		}
	}
}

// Outside external itself only the editor, its flows and its desk, and core for the names it gives, import
// the connections to the outside, and only tests of the editor use their fakes
// (TestOnlyTestsImportTestHelpers).
func TestOnlyCoreImportsExternal(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "../../...") {
		if layer, _ := layerOf(pkg); pkg == "internal/core" || layer == "state" || layer == "flow" || layer == "desk" || layer == "external" {
			continue
		}
		for _, imp := range imports {
			if layer, _ := layerOf(imp); layer == "external" {
				t.Errorf("%s imports %s: only the editor connects the parts to the outside", pkg, imp)
			}
		}
	}
}

// bannedDeps are the import path prefixes core must not depend on
// (docs/design/core-and-ui.md): the terminal UI libraries, every UI (ui/, which
// includes the terminal image protocol), and what the UIs share (the rest of
// internal/, but for the strings, internal/dict).
var bannedDeps = []string{
	"charm.land/",
	"github.com/charmbracelet/",
	module + "internal/",
	module + "ui/",
}

// allowedDeps are exceptions to bannedDeps. github.com/charmbracelet/x/ansi
// still measures text in terminal cells in the Markdown preview, the agent
// panel and a few more places that build rows to draw; those go to the front
// end in a later step.
var allowedDeps = []string{
	"github.com/charmbracelet/x/ansi",
}

func TestNoTerminalDeps(t *testing.T) {
	noDeps(t, ".", bannedDeps, append([]string{module + "internal/core", module + "internal/dict"}, allowedDeps...))
}

// The App in a pane of kisui-terminal is drawn by the window: it needs nothing
// of a terminal, nor the UI that has one.
func TestAppHasNoTerminalUI(t *testing.T) {
	noDeps(t, "../../ui/gui/backend", []string{"charm.land/", "github.com/charmbracelet/", module + "ui/tui"}, allowedDeps)
}

// What the UIs share (internal/, but for core) is below them and above core: it
// imports no UI, and core does not import it (TestCoreAndPartsImportNoUI) but for the
// strings (internal/dict), which import nothing of this repository. Its
// tests do not import a UI either.
func TestSharedImportsNoUI(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "../...") {
		for _, imp := range imports {
			if !strings.HasPrefix(imp, "internal/") {
				t.Errorf("%s imports %s", pkg, imp)
			}
		}
	}
}

// noDeps fails for each package that pkg depends on whose path begins with one
// of banned, but for allowed and what is under them.
func noDeps(t *testing.T, pkg string, banned, allowed []string) {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", pkg).Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
next:
	for dep := range strings.FieldsSeq(string(out)) {
		for _, ok := range allowed {
			if dep == ok || strings.HasPrefix(dep, ok+"/") {
				continue next
			}
		}
		for _, b := range banned {
			if strings.HasPrefix(dep, b) {
				t.Errorf("%s depends on %s", pkg, dep)
			}
		}
	}
}

// The core and its parts say what they mean as a msg.Msg: a string of internal/dict
// and values, whose language is chosen when it is shown. So nothing under
// internal/core/ imports a UI package (ui/) nor what the UIs share (the rest of
// internal/ but for internal/dict: the build information and the settings only the
// UIs read), and its tests do not either.
func TestCoreAndPartsImportNoUI(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "./...") {
		for _, imp := range imports {
			if !inCore(imp) && !isDict(imp) {
				t.Errorf("%s imports %s", pkg, imp)
			}
		}
	}
}

// ui and what its packages share (the rest of internal/) see core and nothing under
// it: what they may use of the parts is named in core's api_*.go. Their tests may import internal/core/coretest too.
func TestUIsImportOnlyCore(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "../../ui/...", "../...") {
		if inCore(pkg) {
			continue
		}
		for _, imp := range imports {
			if !strings.HasPrefix(imp, "internal/core/") || imp == "internal/core/coretest" {
				continue
			}
			t.Errorf("%s imports %s: name what it needs in internal/core/api_*.go", pkg, imp)
		}
	}
}

// Only tests import the helpers for tests: no package's own files, under core,
// ui or internal.
func TestOnlyTestsImportTestHelpers(t *testing.T) {
	for pkg, imports := range importsOf(t, false, "../../...") {
		for _, imp := range imports {
			if isTestHelper(imp) {
				t.Errorf("%s imports %s outside its tests", pkg, imp)
			}
		}
	}
}

// Directly under internal/core there is only what gives names: api_*.go, the
// description of the package and this test. What does something goes in
// internal/core/internal, the editor itself in state.
func TestCoreOnlyNames(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if !strings.HasPrefix(name, "api_") && name != "doc.go" && name != "deps_test.go" {
			t.Errorf("internal/core/%s: only api_*.go goes directly under internal/core; put it in internal/core/internal/state", name)
		}
	}
}

// api_*.go is the table of contents of what ui may use of the
// parts, one file for each package: aliases of types, constants, and functions
// that only pass their arguments on. What does more goes to the package itself.
func TestAPIFilesOnlyName(t *testing.T) {
	files, err := filepath.Glob("api_*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("api_*.go: %v, %d files", err, len(files))
	}
	for _, name := range files {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parts := partsOf(f)
		if part := strings.TrimSuffix(strings.TrimPrefix(name, "api_"), ".go"); !slices.Contains(parts, part) {
			t.Errorf("%s imports no package %s of internal/core/internal: the file is named after the package it gives names to", name, part)
		}
		for _, d := range f.Decls {
			if !onlyNames(d, parts) {
				t.Errorf("%s: only aliases, constants and functions that pass their arguments on go in api_*.go", fset.Position(d.Pos()))
			}
		}
	}
}

// partsOf is the names of the packages under internal/core/internal that f imports.
func partsOf(f *ast.File) []string {
	var out []string
	for _, imp := range f.Imports {
		if p := strings.Trim(imp.Path.Value, `"`); strings.HasPrefix(p, module+"internal/core/internal/") {
			out = append(out, path.Base(p))
		}
	}
	return out
}

// onlyNames reports whether d gives a name to something of another package,
// one of parts if it is a function, and does nothing else.
func onlyNames(d ast.Decl, parts []string) bool {
	switch d := d.(type) {
	case *ast.GenDecl:
		return d.Tok != token.VAR && !slices.ContainsFunc(d.Specs, func(s ast.Spec) bool {
			ts, ok := s.(*ast.TypeSpec)
			return ok && !ts.Assign.IsValid()
		})
	case *ast.FuncDecl:
		if d.Recv != nil || d.Body == nil || len(d.Body.List) != 1 {
			return false
		}
		call, ok := onlyCall(d.Body.List[0])
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		from, ok := sel.X.(*ast.Ident)
		return ok && slices.Contains(parts, from.Name) && slices.EqualFunc(paramNames(d.Type), call.Args, func(p string, a ast.Expr) bool {
			id, ok := a.(*ast.Ident)
			return ok && id.Name == p
		})
	}
	return false
}

// onlyCall is the call a statement consists of: the one it returns, or the one it
// makes when there is nothing to return.
func onlyCall(s ast.Stmt) (*ast.CallExpr, bool) {
	var e ast.Expr
	switch s := s.(type) {
	case *ast.ReturnStmt:
		if len(s.Results) != 1 {
			return nil, false
		}
		e = s.Results[0]
	case *ast.ExprStmt:
		e = s.X
	}
	call, ok := e.(*ast.CallExpr)
	return call, ok
}

// paramNames is the names of the parameters of a function, in order.
func paramNames(f *ast.FuncType) []string {
	var out []string
	for _, p := range f.Params.List {
		for _, n := range p.Names {
			out = append(out, n.Name)
		}
	}
	return out
}

// The strings are under everything else: they import nothing of this repository.
func TestDictImportsNothing(t *testing.T) {
	for pkg, imports := range importsOf(t, false, "../dict") {
		for _, imp := range imports {
			t.Errorf("%s imports %s", pkg, imp)
		}
	}
}
