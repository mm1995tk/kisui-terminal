package core

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// module is the import path of the repository.
const module = "github.com/mm1995tk/shijimi-editor/"

// The layers of core, from the top (AGENTS.md, "Layers of core"):
//
//	core                   connects the parts, and names for ui and cmd what they may use (api_*.go)
//	core/internal/feature  one package for each feature
//	core/internal/port     the connections to the outside
//	core/internal/base     what the others share
//
// feature and port may import base, and neither the other nor one another.

// notInBaseYet are packages of the base layer that still lie outside
// core/internal, where ui and cmd import them. Each moves to
// core/internal/base and leaves this list.
var notInBaseYet = []string{"core/cells", "core/config", "core/ctl", "core/input", "core/msg", "core/screen"}

// layerExceptions are the imports that break the layers today, as "package ->
// import". Each goes when its feature is changed to give and take values of
// its own; do not add one.
var layerExceptions = []string{
	"feature/gitdiff -> feature/agent",
	"feature/gitdiff -> port/prhost",
	"feature/lspui -> port/lsp",
}

// testHelpers hand tests what they need of core/internal, or stand in for the
// outside.
var testHelpers = []string{"core/coretest", "core/internal/port/prhost/glabfake"}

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
	return m
}

// layerOf is the layer a package of core is in and its name there, with the
// packages under it counted as the package itself (port/prhost/glabfake is
// port, prhost). The layer is "" for core and what is in no layer.
func layerOf(pkg string) (layer, name string) {
	if slices.Contains(notInBaseYet, pkg) {
		return "base", strings.TrimPrefix(pkg, "core/")
	}
	rest, ok := strings.CutPrefix(pkg, "core/internal/")
	if !ok {
		return "", pkg
	}
	layer, name, _ = strings.Cut(rest, "/")
	name, _, _ = strings.Cut(name, "/")
	return layer, name
}

// Every package under core/internal is in a layer and imports only what its
// layer may. An exception that is no longer needed fails too, so that the list
// only gets shorter.
func TestLayersOfCore(t *testing.T) {
	needed := map[string]bool{}
	for pkg, imports := range importsOf(t, true, "./...") {
		layer, name := layerOf(pkg)
		switch layer {
		case "feature", "port", "base":
		case "":
			continue
		default:
			t.Errorf("%s is in no layer: put it under core/internal/feature, port or base", pkg)
			continue
		}
		for _, imp := range imports {
			impLayer, impName := layerOf(imp)
			same := impLayer == layer && impName == name
			if same || impLayer == "base" || slices.Contains(testHelpers, imp) {
				continue
			}
			e := layer + "/" + name + " -> " + impLayer + "/" + impName
			if slices.Contains(layerExceptions, e) {
				needed[e] = true
				continue
			}
			t.Errorf("%s imports %s: a package of %s imports only packages of base", pkg, imp, layer)
		}
	}
	for _, e := range layerExceptions {
		if !needed[e] {
			t.Errorf("%s is not needed any more: take it out of layerExceptions", e)
		}
	}
}

// bannedDeps are the import path prefixes core must not depend on
// (docs/design/gui-protocol.md): the terminal UI libraries, and every UI (ui/, which includes the terminal image protocol).
var bannedDeps = []string{
	"charm.land/",
	"github.com/charmbracelet/",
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
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatalf("go list -deps: %v", err)
	}
next:
	for dep := range strings.FieldsSeq(string(out)) {
		for _, ok := range allowedDeps {
			if dep == ok || strings.HasPrefix(dep, ok+"/") {
				continue next
			}
		}
		for _, banned := range bannedDeps {
			if strings.HasPrefix(dep, banned) {
				t.Errorf("core depends on %s", dep)
			}
		}
	}
}

// The core and its parts say what they mean as a msg.Msg (a key and values);
// the UI translates it. So nothing under core/ imports a UI package (ui/, which
// holds the translation tables, the build information and the settings only
// the UIs read), and its tests do not either: they look at the keys and values
// of a message, not at words in a language.
func TestCoreAndPartsImportNoUI(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "./...") {
		for _, imp := range imports {
			if strings.HasPrefix(imp, "ui/") {
				t.Errorf("%s imports %s", pkg, imp)
			}
		}
	}
}

// ui and cmd see core and nothing under it: what they may use of the parts is
// named in core's api_*.go. Their tests may import core/coretest too.
func TestUIsImportOnlyCore(t *testing.T) {
	for pkg, imports := range importsOf(t, true, "../ui/...", "../cmd/...") {
		for _, imp := range imports {
			if !strings.HasPrefix(imp, "core/") || imp == "core/coretest" || slices.Contains(notInBaseYet, imp) {
				continue
			}
			t.Errorf("%s imports %s: name what it needs in core/api_*.go", pkg, imp)
		}
	}
}

// Only tests import the helpers for tests: no package's own files, under core,
// ui or cmd.
func TestOnlyTestsImportTestHelpers(t *testing.T) {
	for pkg, imports := range importsOf(t, false, "../...") {
		for _, imp := range imports {
			if slices.Contains(testHelpers, imp) {
				t.Errorf("%s imports %s outside its tests", pkg, imp)
			}
		}
	}
}

// core/api_*.go is the table of contents of what ui and cmd may use of the
// parts: aliases of types, constants, and functions that only pass their
// arguments on. What does more goes to another file of core.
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
		for _, d := range f.Decls {
			if !onlyNames(d) {
				t.Errorf("%s: only aliases, constants and functions that pass their arguments on go in api_*.go", fset.Position(d.Pos()))
			}
		}
	}
}

// onlyNames reports whether d gives a name to something of another package and
// does nothing else.
func onlyNames(d ast.Decl) bool {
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
		ret, ok := d.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return false
		}
		call, ok := ret.Results[0].(*ast.CallExpr)
		if !ok {
			return false
		}
		_, ok = call.Fun.(*ast.SelectorExpr)
		return ok && slices.EqualFunc(paramNames(d.Type), call.Args, func(p string, a ast.Expr) bool {
			id, ok := a.(*ast.Ident)
			return ok && id.Name == p
		})
	}
	return false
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
