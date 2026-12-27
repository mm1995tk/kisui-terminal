package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

func TestDefaultIsEnglish(t *testing.T) {
	SetLang("")
	if Lang() != English {
		t.Fatalf("default language = %q, want en", Lang())
	}
	SetLang("fr")
	if Lang() != English {
		t.Fatalf("unknown language = %q, want en", Lang())
	}
	SetLang(Japanese)
	t.Cleanup(func() { SetLang(Default) })
	if Lang() != Japanese || T("help.usage") != ja["help.usage"] {
		t.Fatalf("SetLang(ja) did not switch the table")
	}
}

func TestMissingKeyFallsBack(t *testing.T) {
	SetLang(Japanese)
	t.Cleanup(func() { SetLang(Default) })
	en["test.only.en"] = "english only"
	t.Cleanup(func() { delete(en, "test.only.en") })
	if got := T("test.only.en"); got != "english only" {
		t.Fatalf("fallback to English = %q", got)
	}
	if got := T("no.such.key"); got != "no.such.key" {
		t.Fatalf("unknown key = %q, want the key itself", got)
	}
}

func TestTablesHaveTheSameKeys(t *testing.T) {
	for k := range en {
		if _, ok := ja[k]; !ok {
			t.Errorf("key %q is missing from the Japanese table", k)
		}
	}
	for k := range ja {
		if _, ok := en[k]; !ok {
			t.Errorf("key %q is missing from the English table", k)
		}
	}
}

var verbRE = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z]`)

// Both languages are passed the same arguments, so they must take the same
// verbs in the same order.
func TestFormatVerbsMatch(t *testing.T) {
	for k, e := range en {
		j, ok := ja[k]
		if !ok {
			continue
		}
		ev, jv := verbRE.FindAllString(e, -1), verbRE.FindAllString(j, -1)
		if strings.Join(ev, " ") != strings.Join(jv, " ") {
			t.Errorf("%s: verbs differ: en %v, ja %v", k, ev, jv)
		}
	}
}

func TestEnglishHasNoJapanese(t *testing.T) {
	for k, e := range en {
		for _, r := range e {
			if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
				t.Errorf("%s: the English text contains %q", k, r)
				break
			}
		}
	}
}

// goFiles lists the non-test Go files of the module.
func goFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir("../../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "manual") {
			return filepath.SkipDir
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	return files
}

// Every key handed to T exists in the tables, and code outside the tables
// holds no Japanese string literal.
func TestSourceUsesTablesOnly(t *testing.T) {
	used := map[string]bool{}
	fset := token.NewFileSet()
	for _, p := range goFiles(t) {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, p, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		slash := filepath.ToSlash(p)
		// The list of names of operations (opnames.go) names keys, but does
		// not use them.
		isTable := strings.HasSuffix(slash, "ui/internal/i18n/ja.go") || strings.HasSuffix(slash, "ui/internal/i18n/en.go") ||
			strings.HasSuffix(slash, "ui/internal/i18n/opnames.go")
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || len(n.Args) == 0 {
					return true
				}
				if !isKeyCall(sel, len(n.Args), slash) {
					return true
				}
				lit, ok := n.Args[0].(*ast.BasicLit)
				if !ok {
					// A key taken from a table (menu items, symbol kinds);
					// the unused-key check below covers those.
					return true
				}
				key, _ := strconv.Unquote(lit.Value)
				if sel.Sel.Name != "T" || id0(sel) != "i18n" {
					for _, tbl := range []map[string]string{en, ja} {
						if strings.Contains(tbl[key], "%w") {
							t.Errorf("%s: key %q has %%w, which Sprintf does not know; use %%s", fset.Position(n.Pos()), key)
						}
					}
				}
				if _, ok := en[key]; !ok {
					t.Errorf("%s: unknown i18n key %q", fset.Position(n.Pos()), key)
				}
			case *ast.BasicLit:
				if n.Kind != token.STRING || isTable {
					return true
				}
				if s, err := strconv.Unquote(n.Value); err == nil {
					used[s] = true
				}
				for _, r := range n.Value {
					if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
						t.Errorf("%s: Japanese string literal in code: %s", fset.Position(n.Pos()), n.Value)
						break
					}
				}
			}
			return true
		})
	}
	for k := range en {
		if !used[k] {
			t.Errorf("key %q is not used by any code", k)
		}
	}
}

// isKeyCall reports whether a call of sel with n arguments hands its first
// argument to the tables as a key: i18n.T(key), msg.T(key, ...), msg.Err(key, ...),
// their names for the UIs (core.MsgT, core.MsgErr) and, in the core and the TUI,
// Core.Info(key, ...).
func isKeyCall(sel *ast.SelectorExpr, n int, slash string) bool {
	id, _ := sel.X.(*ast.Ident)
	switch sel.Sel.Name {
	case "T":
		return id != nil && (id.Name == "i18n" && n == 1 || id.Name == "msg")
	case "Err":
		return id != nil && id.Name == "msg"
	case "MsgT", "MsgErr":
		return id != nil && id.Name == "core"
	case "Info":
		return strings.Contains(slash, "core/") || strings.Contains(slash, "ui/tui/")
	}
	return false
}

func TestMsgTextFillsArgs(t *testing.T) {
	SetLang(English)
	en["test.args"] = "%s has %d"
	t.Cleanup(func() { delete(en, "test.args") })
	m := core.MsgT("test.args", core.MsgCat("a", "b"), 3)
	if got := Text(m); got != "ab has 3" {
		t.Errorf("Text = %q", got)
	}
	if got := ErrText(core.MsgErr("test.args", core.MsgS("x"), 1)); got != "x has 1" {
		t.Errorf("ErrText = %q", got)
	}
	if got := Text(core.MsgT("test.args", core.MsgErr("test.args", "y", 2), 3)); got != "y has 2 has 3" {
		t.Errorf("nested error = %q", got)
	}
	if got := Text(core.MsgS("plain").Add(" ", core.MsgT("test.args", "z", 4))); got != "plain z has 4" {
		t.Errorf("Add = %q", got)
	}
}

func id0(sel *ast.SelectorExpr) string {
	id, _ := sel.X.(*ast.Ident)
	if id == nil {
		return ""
	}
	return id.Name
}

// Table is the selected language over English, so the GUI is never blank where
// a language lacks a string.
func TestTableFallsBackToEnglish(t *testing.T) {
	t.Cleanup(func() { SetLang(Default) })
	SetLang(Japanese)
	tb := Table()
	if len(tb) < len(en) || tb["acp.notfound"] != ja["acp.notfound"] {
		t.Errorf("table: %d keys, %q", len(tb), tb["acp.notfound"])
	}
	delete(ja, "acp.notfound")
	defer func() { ja["acp.notfound"] = tb["acp.notfound"] }()
	if got := Table()["acp.notfound"]; got != en["acp.notfound"] {
		t.Errorf("fallback = %q", got)
	}
}

// A name of an operation stays in English in the Japanese screen: ja.go has
// the same string as en.go for every key that IsOperationName reports.
func TestOperationNamesStayEnglish(t *testing.T) {
	n := 0
	for k, e := range en {
		if !IsOperationName(k) {
			continue
		}
		n++
		if ja[k] != e {
			t.Errorf("%s is a name of an operation, so ja.go must have the English string %q, not %q", k, e, ja[k])
		}
	}
	if n < 200 {
		t.Errorf("only %d keys are names of operations; is the table in opnames.go read?", n)
	}
}

// Every entry of the table of names of operations still means something: a
// listed key exists and is not already covered by a prefix, and each prefix
// covers some key.
func TestOperationNameTableIsCurrent(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range operationNameKeys {
		if seen[k] {
			t.Errorf("%s is listed twice in operationNameKeys", k)
		}
		seen[k] = true
		if _, ok := en[k]; !ok {
			t.Errorf("%s is in operationNameKeys but not in the tables", k)
		}
		for _, p := range operationNamePrefixes {
			if strings.HasPrefix(k, p) {
				t.Errorf("%s is in operationNameKeys but the prefix %q covers it already", k, p)
			}
		}
	}
	for _, p := range operationNamePrefixes {
		found := false
		for k := range en {
			if strings.HasPrefix(k, p) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no key starts with the prefix %q of operationNamePrefixes", p)
		}
	}
}

// The sentences stay Japanese: the table of names of operations does not
// swallow them (a prefix that is too wide would).
func TestSentencesStayJapanese(t *testing.T) {
	n := 0
	for k := range en {
		if IsOperationName(k) {
			continue
		}
		for _, r := range ja[k] {
			if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
				n++
				break
			}
		}
	}
	if n < 300 {
		t.Errorf("only %d sentences are Japanese in ja.go", n)
	}
}

// The keys whose strings are key hints. The editor cuts them into the key and the
// name at the first ":" of each part (core's hintsIn).
var keyHints = []string{
	"gd.bar.pr", "gd.bar.prreview", "gd.bar.list", "gd.bar.close", "mark.hint", "hover.keys", "point.hint", "tour.key.next", "tour.key.prev",
	"tour.key.end", "trust.hint", "rv.hint.input", "rv.hint.inputsugg", "rv.hint.own", "ctx.keys", "idep.keys", "help.vs.openfile", "help.vs.palette",
	"help.vs.tree", "help.vs.diffpr", "help.vs.diffhead", "help.vs.terminal", "help.vs.quit",
}

func TestKeyHintsAreWrittenInOneWay(t *testing.T) {
	for name, table := range map[string]map[string]string{"en": en, "ja": ja} {
		for _, k := range keyHints {
			for part := range strings.SplitSeq(strings.TrimSpace(table[k]), "  ") {
				if key, does, ok := strings.Cut(part, ":"); !ok || strings.TrimSpace(key) != key || key == "" || strings.TrimSpace(does) != does || does == "" {
					t.Errorf("%s: %s: %q is not \"key:name\"", name, k, part)
				}
			}
		}
	}
}
