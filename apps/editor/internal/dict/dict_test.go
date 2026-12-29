package dict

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

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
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
	if Lang() != Japanese || T("help.usage") != sentences["help.usage"].ja {
		t.Fatalf("SetLang(ja) did not switch the table")
	}
}

func TestUnknownKeyIsShown(t *testing.T) {
	if got := T("no.such.key"); got != "no.such.key" {
		t.Fatalf("unknown key = %q, want the key itself", got)
	}
}

// A key in two tables would have the string of the last one.
func TestKeysAreInOneTable(t *testing.T) {
	seen := map[string]bool{}
	for _, table := range subjects {
		for k := range table {
			if seen[k] {
				t.Errorf("key %q is in two tables", k)
			}
			seen[k] = true
		}
	}
}

// A string is empty in every language (a command without a key) or in none.
func TestNoLanguageIsLeftOut(t *testing.T) {
	for k, s := range sentences {
		if (s.ja == "") != (s.en == "") {
			t.Errorf("%s: one language is empty: ja %q, en %q", k, s.ja, s.en)
		}
	}
}

var verbRE = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z]`)

// Both languages are passed the same arguments, so they must take the same
// verbs in the same order.
func TestFormatVerbsMatch(t *testing.T) {
	for k, s := range sentences {
		ev, jv := verbRE.FindAllString(s.en, -1), verbRE.FindAllString(s.ja, -1)
		if strings.Join(ev, " ") != strings.Join(jv, " ") {
			t.Errorf("%s: verbs differ: en %v, ja %v", k, ev, jv)
		}
	}
}

func TestEnglishHasNoJapanese(t *testing.T) {
	for k, s := range sentences {
		for _, r := range s.en {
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
	err := filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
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
		// This package names the keys, but does not use them.
		isTable := strings.Contains(slash, "internal/dict/")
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
				if sel.Sel.Name != "T" || id0(sel) != "dict" {
					for _, s := range []string{sentences[key].en, sentences[key].ja} {
						if strings.Contains(s, "%w") {
							t.Errorf("%s: key %q has %%w, which Sprintf does not know; use %%s", fset.Position(n.Pos()), key)
						}
					}
				}
				if _, ok := sentences[key]; !ok {
					t.Errorf("%s: unknown key %q", fset.Position(n.Pos()), key)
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
	for k := range sentences {
		if !used[k] {
			t.Errorf("key %q is not used by any code", k)
		}
	}
}

// isKeyCall reports whether a call of sel with n arguments hands its first
// argument to the tables as a key: dict.T(key), msg.T(key, ...), msg.Err(key, ...),
// their names for the UIs (core.MsgT, core.MsgErr) and, in the core and the TUI,
// State.Info(key, ...).
func isKeyCall(sel *ast.SelectorExpr, n int, slash string) bool {
	id, _ := sel.X.(*ast.Ident)
	switch sel.Sel.Name {
	case "T":
		return id != nil && (id.Name == "dict" && n == 1 || id.Name == "msg")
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
	sentences["test.args"] = same("%s has %d")
	t.Cleanup(func() { delete(sentences, "test.args") })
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

// A name of an operation stays in English in the Japanese screen: both
// languages have the same string for every key that IsOperationName reports.
func TestOperationNamesStayEnglish(t *testing.T) {
	n := 0
	for k, s := range sentences {
		if !IsOperationName(k) {
			continue
		}
		n++
		if s.ja != s.en {
			t.Errorf("%s is a name of an operation, so it must be the English string %q in Japanese too, not %q (write it with same)", k, s.en, s.ja)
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
		if _, ok := sentences[k]; !ok {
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
		for k := range sentences {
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
	for k, s := range sentences {
		if IsOperationName(k) {
			continue
		}
		for _, r := range s.ja {
			if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
				n++
				break
			}
		}
	}
	if n < 300 {
		t.Errorf("only %d sentences are Japanese", n)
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
	for _, lang := range []string{English, Japanese} {
		for _, k := range keyHints {
			for part := range strings.SplitSeq(strings.TrimSpace(sentences[k].in(lang)), "  ") {
				if key, does, ok := strings.Cut(part, ":"); !ok || strings.TrimSpace(key) != key || key == "" || strings.TrimSpace(does) != does || does == "" {
					t.Errorf("%s: %s: %q is not \"key:name\"", lang, k, part)
				}
			}
		}
	}
}
