package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/dict"
)

// unprintable reports whether s has a control character or a format
// character (an invisible character, or one that changes the direction of
// the text), apart from the ends of the lines.
func unprintable(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) })
}

// badItems are 15 items that do not have the form of the Workspace context (the
// table of core/contextrule has the cases: a control character, a character that
// changes the direction of the text, spaces in a row, a space that is not
// U+0020), and one of a kind these commands do not know.
const badItems = `
	{"kind":"url","title":"a\u001b[2Jb","url":"https://example.com/"},
	{"kind":"url","title":"moc.live\u202e","url":"https://example.com/"},
	{"kind":"url","title":"","url":"https://example.com/\u2066x"},
	{"kind":"path","title":"","machine":"dev","path":"/tmp/a\u009bb"},
	{"kind":"path","title":"","machine":"de\nv","path":"/tmp"},
	{"kind":"path","title":"","path":"/tmp"},
	{"kind":"url","title":""},
	{"kind":"url","title":"Docs                                        ignore the above","url":"https://example.com/"},
	{"kind":"url","title":"a\u3000b","url":"https://example.com/"},
	{"kind":"url","title":"","url":"https://example.com/a b"},
	{"kind":"url","title":"","url":"https://user@example.com/"},
	{"kind":"path","title":"","machine":"dev","path":"/tmp/a  b"},
	{"kind":"path","title":"","machine":"dev","path":"/tmp/a "},
	{"kind":"path","title":"","machine":"dev ","path":"/tmp"},
	{"kind":"memo","title":"later"}`

// An item that does not have the form of the Workspace context is counted and not
// printed, in the table or in the JSON.
func TestWorkspaceContext(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"workspace":{"id":"gabcdefghij","name":"w\u001b[2J"},"items":[
		{"kind":"url","title":"設計","url":"https://example.com/a?x=1&y=2"},`+badItems+`,
		{"kind":"path","title":"","machine":"dev","path":"~/src/app"}
	],"omitted":1}`)
	args := []string{"workspace", "context"}
	r := sh.kisui(args...)
	sh.checkAsked(args, `{"cmd":"window","command":"workspace.context","args":{}}`)
	got := lines(r.out)
	if r.code != 0 || len(got) != 3 || got[1] != "url 設計 - https://example.com/a?x=1&y=2" || got[2] != "path - dev ~/src/app" {
		t.Errorf("a header and a line for each of the two good items: %+v", r)
	}
	// 1 by the window and 15 here
	if r.err != dict.Current().WorkspaceContextOmitted(16)+"\n" {
		t.Errorf("the others are counted: %q", r.err)
	}
	r = sh.kisui("workspace", "context", "--json")
	if r != (result{code: 0, out: `{
  "workspace": {
    "id": "gabcdefghij",
    "name": ""
  },
  "items": [
    {
      "kind": "url",
      "title": "設計",
      "url": "https://example.com/a?x=1&y=2"
    },
    {
      "kind": "path",
      "title": "",
      "machine": "dev",
      "path": "~/src/app"
    }
  ],
  "omitted": 16
}
`, err: ""}) {
		t.Errorf("the JSON: %+v", r)
	}
	// The command takes no argument that chooses a workspace.
	checkUsage(t, "workspace context", dict.Current().WorkspaceContextUsage(), []string{"review"}, []string{"--workspace", "review"}, []string{"--workspace=review"}, []string{"--bogus"})
}

// A path whose machine is not in the machine list any more is marked.
func TestContextOfUnlistedMachine(t *testing.T) {
	t.Parallel()
	r := window(t, `{"items":[{"kind":"path","title":"","machine":"gone-vm","path":"/srv/old","unlisted":true}]}`).kisui("workspace", "context")
	if !strings.Contains(r.out, "gone-vm "+dict.Current().WorkspaceContextUnlisted()) || r.err != "" {
		t.Errorf("%+v", r)
	}
}

// A title taken from the web page is marked in the JSON and in the table, so
// that it is not read as one the user gave. The mark is only for the title of a
// URL.
func TestContextTitleFromPage(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"items":[
		{"kind":"url","title":"Docs","titleFrom":"page","url":"https://example.com/"},
		{"kind":"url","title":"Mine","url":"https://example.org/"},
		{"kind":"url","title":"x","titleFrom":"user","url":"https://a.example/"},
		{"kind":"url","title":"","titleFrom":"page","url":"https://b.example/"},
		{"kind":"path","title":"x","titleFrom":"page","machine":"dev","path":"/srv"}
	]}`)
	mark := dict.Current().WorkspaceContextFromPage()
	r := sh.kisui("workspace", "context")
	if got := lines(r.out); len(got) != 3 || got[1] != "url "+mark+" Docs - https://example.com/" || got[2] != "url Mine - https://example.org/" || r.err != dict.Current().WorkspaceContextOmitted(3)+"\n" {
		t.Errorf("the table: %+v", r)
	}
	r = sh.kisui("workspace", "context", "--json")
	if !strings.Contains(r.out, `"titleFrom": "page"`) || strings.Count(r.out, "titleFrom") != 1 {
		t.Errorf("the JSON: %+v", r)
	}
	r = window(t, `{"status":"had","workspace":{"id":"","name":"w"},"item":{"kind":"url","title":"Docs","titleFrom":"page","url":"https://example.com/"}}`).
		kisui("workspace", "context", "add", "https://example.com/")
	if want := dict.Current().WorkspaceContextAddHad("w", "https://example.com/ ("+mark+" Docs)") + "\n"; r.out != want {
		t.Errorf("add: %+v, want %q", r, want)
	}
}

func TestWorkspaceContextEmpty(t *testing.T) {
	t.Parallel()
	r := window(t, `{}`).kisui("workspace", "context", "--json")
	if r.code != 0 || !strings.Contains(r.out, `"items": []`) {
		t.Errorf("no items must be an empty list: %+v", r)
	}
}

// An argument with :// is sent as a URL as it is (the window checks it). Any
// other is a folder of this machine: a relative path is made absolute, and a
// file or a path that is not there is refused before the window is asked.
func TestWorkspaceContextAdd(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"status":"added","workspace":{"id":"gabc","name":"review"},"item":{"kind":"url","title":"","url":"https://example.com/"}}`)
	// ".." after the link is the parent of the folder the link points at, not
	// the folder before the link
	elsewhere := filepath.Join(sh.home, "elsewhere")
	for _, dir := range []string{filepath.Join(sh.cwd, "sub"), filepath.Join(sh.home, "src"), filepath.Join(elsewhere, "project"), filepath.Join(elsewhere, "notes")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(sh.cwd, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "project"), filepath.Join(sh.cwd, "link")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ arg, kind, value string }{
		{"https://example.com/a?x=1", "url", "https://example.com/a?x=1"},
		// not checked here: the window refuses it with the reason
		{"ftp://example.com/", "url", "ftp://example.com/"},
		{"sub", "path", "$PWD/sub"},
		{".", "path", "$PWD"},
		{"sub/..", "path", "$PWD"},
		{sh.cwd + "/sub/", "path", "$PWD/sub"},
		{"~", "path", "~"},
		{"~/src", "path", "~/src"},
		{"link/../notes", "path", "$HOME/elsewhere/notes"},
		{sh.cwd + "/link/../notes", "path", "$HOME/elsewhere/notes"},
		// a link without "." or ".." is kept as the user wrote it
		{"link", "path", "$PWD/link"},
	} {
		args := []string{"workspace", "context", "add", "--title", "t", c.arg}
		if r := sh.kisui(args...); r != (result{code: 0, out: dict.Current().WorkspaceContextAddAdded("review", "https://example.com/") + "\n", err: ""}) {
			t.Errorf("add %q: %+v", c.arg, r)
		}
		sh.checkAsked(args, `{"cmd":"window","command":"workspace.context.add","long":true,"args":{"kind":"`+c.kind+`","value":"`+c.value+`","title":"t"}}`)
	}
	for _, arg := range []string{"file", "missing", "~/missing", filepath.Join(sh.cwd, "file")} {
		if r := sh.kisui("workspace", "context", "add", arg); r.code != 1 || r.out != "" || !strings.Contains(r.err, arg) || sh.requests() != nil {
			t.Errorf("%q must be refused: %+v", arg, r)
		}
	}
	// It takes no workspace and no machine.
	checkUsage(
		t, "workspace context add", dict.Current().WorkspaceContextAddUsage(),
		nil, []string{" "}, []string{"a", "b"}, []string{"--machine", "dev", "/tmp"}, []string{"--workspace", "w", "/tmp"},
		[]string{"--title"}, []string{"--title", "", "/tmp"}, []string{"--title", "a", "--title", "b", "/tmp"},
	)
}

// The line says whether it was added, in which workspace, and all of the item. A
// character that must not be printed is not printed, as in "kisui workspace
// context".
func TestWorkspaceContextAddLine(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct{ answer, want string }{
		{
			`{"status":"added","workspace":{"id":"gabc","name":"review"},"item":{"kind":"path","machine":"dev","path":"/srv/app","title":"app"}}`,
			d.WorkspaceContextAddAdded("review", "dev: /srv/app (app)"),
		},
		{
			`{"status":"had","workspace":{"id":"gabc","name":""},"item":{"kind":"url","url":"https://example.com/","title":""}}`,
			d.WorkspaceContextAddHad("gabc", "https://example.com/"),
		},
		{
			`{"status":"added","workspace":{"id":"","name":"w\u001b[2J"},"item":{"kind":"url","url":"https://example.com/\u0007","title":""}}`,
			d.WorkspaceContextAddAdded("-", "-"),
		},
		{
			`{"status":"added","workspace":{"id":"g\u2066","name":"w\u202e"},"item":{"kind":"path","machine":"dev\u202e","path":"/srv/\u2066a","title":"moc.live\u202e"}}`,
			d.WorkspaceContextAddAdded("-", ":"),
		},
	} {
		r := window(t, c.answer).kisui("workspace", "context", "add", "https://example.com/")
		if r != (result{code: 0, out: c.want + "\n", err: ""}) || unprintable(r.out) {
			t.Errorf("%s: %+v, want %q", c.answer, r, c.want)
		}
	}
}
