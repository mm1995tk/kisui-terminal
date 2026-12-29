package dict_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// strs is every string of dict by the name of its method, in the language l, with
// samples of its arguments; args are those samples as they are written.
func strs(l dict.Lang) (texts map[string]string, args map[string][]string) {
	texts, args = map[string]string{}, map[string][]string{}
	for m := range reflect.TypeFor[dict.Dict]().Methods() {
		in := []reflect.Value{reflect.ValueOf(dict.New(l))}
		for n := 1; n < m.Type.NumIn(); n++ {
			v, written := dicttest.Sample(m.Type.In(n), n)
			in = append(in, v)
			args[m.Name] = append(args[m.Name], written)
		}
		texts[m.Name] = m.Func.Call(in)[0].String()
	}
	return texts, args
}

func japanese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) })
}

// Every string says something in both languages, with every argument in it, and
// the English one has no Japanese.
func TestStrings(t *testing.T) {
	for _, l := range []dict.Lang{dict.En, dict.Ja} {
		texts, args := strs(l)
		for name, text := range texts {
			if strings.TrimSpace(text) == "" || strings.Contains(text, "%!") {
				t.Errorf("%s in %s: %q", name, l, text)
			}
			for i, a := range args[name] {
				if !strings.Contains(text, a) {
					t.Errorf("%s in %s lacks the argument %d: %q", name, l, i+1, text)
				}
			}
			if l == dict.En && japanese(text) {
				t.Errorf("%s: the English text is %q", name, text)
			}
		}
	}
}

func TestSetLang(t *testing.T) {
	if dict.Current() != dict.New(dict.En) {
		t.Error("the default language is not English")
	}
	dicttest.Select(t, dict.Ja)
	if got := dict.Current().HelpUsage(); got != dict.New(dict.Ja).HelpUsage() || got == dict.New(dict.En).HelpUsage() {
		t.Errorf("Japanese is not selected: %q", got)
	}
}

func TestParseLang(t *testing.T) {
	for code, want := range map[string]bool{"en": true, "ja": true, "": false, "fr": false, "EN": false} {
		if lang, ok := dict.ParseLang(code); ok != want || ok && string(lang) != code {
			t.Errorf("ParseLang(%q) = %q, %v", code, lang, ok)
		}
	}
}

// Every string is used by some code, and code outside this package holds no
// Japanese string.
func TestCodeUsesOnlyDict(t *testing.T) {
	used := map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "manual" || p == filepath.Join("..", "..", "internal", "dict") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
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
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	texts, _ := strs(dict.En)
	for name := range texts {
		if !used[name] {
			t.Errorf("%s is not used by any code", name)
		}
	}
}

// A name of an operation stays in English in the Japanese screen too, so that the
// user and a coding agent point at an operation with the same word: both
// languages have the same English string, written with same. Names of
// operations are:
//
//   - the leaves and groups of the Space tree, and the headings of its guide
//   - the operations of the `?` list of each place, and its heading
//   - the entries of the command palette, and the keys shown beside them
//   - the key hints (`Enter:open`, `Esc cancel`, …), and buttons
//   - the headings of windows (a picker, a prompt, the search window, …) and
//     the labels of their fields
//
// Sentences (hints, notices, errors, confirmations, descriptions) are not
// listed here and are Japanese in the Japanese screen. When in doubt, ask
// whether the word names the operation: if it does, it is a name of an
// operation.
//
// A method is a name of an operation when its name starts with one of
// opPrefixes, or is in opNames. Give a new one of a kind that has a prefix that
// prefix; list the other ones in opNames.

// opPrefixes are the prefixes of methods that are only names of operations.
var opPrefixes = []string{
	"Space",       // the Space tree: leaves, groups and the headings of the groups
	"Pane",        // the panes, as leaves of the Space tree (Space e, t, i, g c)
	"WindowItem",  // the leaves of Space w
	"ReviewItem",  // the leaves of Space v
	"Key",         // the `?` lists of the places
	"Command",     // the command palette: the names and the keys beside them
	"DiffBar",     // the key hints of diff mode
	"DiffLayout",  // the two layouts of a diff
	"ReviewHint",  // the key hints of a review card and of its input
	"SearchSign",  // the signs of the conditions of a search
	"TrustChoice", // the answers to the question whether to trust the folder
	"Confirm",     // the answers to a question on the status line
	"Point",       // the heading and the key hints of the bubble of a pointing (shj point)
	"Hover",       // the hover popup: the headings of its sections, the severities and the keys
	"Tour",        // the heading and the key hints of the bubble of a tour (shj tour), and its mark on the status line
}

// opNames are the other methods that are names of operations.
var opNames = []string{
	// the heading of a group of the Space tree
	"WindowHint",
	// leaves of the Space tree that are also the headings of their pickers
	"LSPCodeActions",
	// the key hints of the question whether to trust the folder
	"TrustHint",
	// the hint after the summary of a <details> in the Markdown preview
	"PreviewDetailsOpen", "PreviewDetailsClose",
	// the key hints of a line with a mark (shj mark), and the heading of the list of marks
	"MarkHint", "MarkListTitle",
	// the headings of pickers and prompts
	"LSPDefinition", "LSPReferences", "AgentContextDiagnostics", "SymbolsTitle", "ThemeTitle", "EditingBuffers",
	"YankTitle", "YankKeys", "YankKeysScroll", "DiffPRs", "NewFile", "NewFolder", "NewName", "SaveAs",
	"ReviewCommentLabel", "ReviewEditLabel", "ReviewFileCommentLabel", "ReviewReplyLabel", "ReviewPreview",
	"PaletteFilter", "PaletteGoToLine",
	// the find box and the search window: headings, field labels, key hints
	"FindTitle", "FindLabel", "SearchTitle", "SearchReplace", "SearchInclude", "SearchExclude",
	// the headings of windows, with their key hints
	"AgentContextTitle", "ProposalTitle", "AgentContextKeys", "ProposalKeys",
	// key hints and buttons
	"TitleCopy", "TitleCopied", "ResizeHint", "ReviewApplySuggestion", "ReviewResolve", "ReviewUnresolve",
	// the kinds of review to submit (Space v A / R / S)
	"ReviewEventApprove", "ReviewEventRequest", "ReviewEventComment",
}

func hasOpPrefix(name string) bool {
	return slices.ContainsFunc(opPrefixes, func(p string) bool { return strings.HasPrefix(name, p) })
}

func TestOperationNamesStayEnglish(t *testing.T) {
	en, _ := strs(dict.En)
	ja, _ := strs(dict.Ja)
	ops, sentences := 0, 0
	for name := range en {
		if !hasOpPrefix(name) && !slices.Contains(opNames, name) {
			if japanese(ja[name]) {
				sentences++
			}
			continue
		}
		ops++
		if ja[name] != en[name] {
			t.Errorf("%s is a name of an operation, so it must be the English string %q in Japanese too, not %q (write it with same)", name, en[name], ja[name])
		}
	}
	// a prefix that is too wide would swallow the sentences
	if ops < 200 || sentences < 300 {
		t.Errorf("%d names of operations and %d Japanese sentences", ops, sentences)
	}
}

// Every entry of the lists of names of operations still means something: a
// listed method exists and is not already covered by a prefix, and each prefix
// covers some method.
func TestOperationNameListsAreCurrent(t *testing.T) {
	en, _ := strs(dict.En)
	for i, name := range opNames {
		if _, ok := en[name]; !ok || hasOpPrefix(name) || slices.Contains(opNames[:i], name) {
			t.Errorf("%s in opNames is no method, or is listed twice, or has a prefix of opPrefixes", name)
		}
	}
	for _, p := range opPrefixes {
		found := false
		for name := range en {
			found = found || strings.HasPrefix(name, p)
		}
		if !found {
			t.Errorf("no method starts with %q of opPrefixes", p)
		}
	}
}

// Key hints are cut into the key and the name at the first ":" of each part
// (core's hintsIn).
func TestKeyHintsAreWrittenInOneWay(t *testing.T) {
	for _, l := range []dict.Lang{dict.En, dict.Ja} {
		d := dict.New(l)
		for _, hints := range []string{
			d.DiffBarPR(), d.DiffBarPRReview(), d.DiffBarList(), d.DiffBarClose(), d.MarkHint(), d.HoverKeys(), d.PointHint(),
			d.TourKeyNext(), d.TourKeyPrev(), d.TourKeyEnd(), d.TrustHint(), d.ReviewHintInput(), d.ReviewHintInputSuggestion(),
			d.ReviewHintOwn(), d.AgentContextKeys(), d.ProposalKeys(), d.WelcomeOpenFile(), d.WelcomePalette(), d.WelcomeTree(),
			d.WelcomeDiffPR(), d.WelcomeDiffHead(), d.WelcomeTerminal(), d.WelcomeQuit(),
		} {
			for part := range strings.SplitSeq(strings.TrimSpace(hints), "  ") {
				if key, does, ok := strings.Cut(part, ":"); !ok || strings.TrimSpace(key) != key || key == "" || strings.TrimSpace(does) != does || does == "" {
					t.Errorf("%s: %q is not \"key:name\"", l, part)
				}
			}
		}
	}
}
