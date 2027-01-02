package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// unprintable reports whether s has a control character or a format
// character (an invisible character, or one that changes the direction of
// the text), apart from the ends of the lines.
func unprintable(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) })
}

// badItems are 15 items that do not have the form of the Workspace context (the
// table of app/core/contextrule has the cases: a control character, a character that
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
	sh := clitest.Window(t, `{"workspace":{"id":"gabcdefghij","name":"w\u001b[2J"},"items":[
		{"kind":"url","title":"設計","url":"https://example.com/a?x=1&y=2"},`+badItems+`,
		{"kind":"path","title":"","machine":"dev","path":"~/src/app"}
	],"omitted":1}`)
	args := []string{"workspace", "context"}
	r := sh.Kisui(args...)
	sh.CheckAsked(args, `{"cmd":"window","command":"workspace.context","args":{}}`)
	got := clitest.Lines(r.Out)
	if r.Code != 0 || len(got) != 3 || got[1] != "url 設計 - https://example.com/a?x=1&y=2" || got[2] != "path - dev ~/src/app" {
		t.Errorf("a header and a line for each of the two good items: %+v", r)
	}
	// 1 by the window and 15 here
	if r.Err != dict.Current().WorkspaceContextOmitted(16)+"\n" {
		t.Errorf("the others are counted: %q", r.Err)
	}
	r = sh.Kisui("workspace", "context", "--json")
	if r != (clitest.Result{Code: 0, Out: `{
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
`, Err: ""}) {
		t.Errorf("the JSON: %+v", r)
	}
	// The command takes no argument that chooses a workspace.
	clitest.CheckUsage(t, "workspace context", dict.Current().WorkspaceContextUsage(), []string{"review"}, []string{"--workspace", "review"}, []string{"--workspace=review"}, []string{"--bogus"})
}

// A path whose machine is not in the machine list any more is marked.
func TestContextOfUnlistedMachine(t *testing.T) {
	t.Parallel()
	r := clitest.Window(t, `{"items":[{"kind":"path","title":"","machine":"gone-vm","path":"/srv/old","unlisted":true}]}`).Kisui("workspace", "context")
	if !strings.Contains(r.Out, "gone-vm "+dict.Current().WorkspaceContextUnlisted()) || r.Err != "" {
		t.Errorf("%+v", r)
	}
}

// A title taken from the web page is marked in the JSON and in the table, so
// that it is not read as one the user gave. The mark is only for the title of a
// URL.
func TestContextTitleFromPage(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"items":[
		{"kind":"url","title":"Docs","titleFrom":"page","url":"https://example.com/"},
		{"kind":"url","title":"Mine","url":"https://example.org/"},
		{"kind":"url","title":"x","titleFrom":"user","url":"https://a.example/"},
		{"kind":"url","title":"","titleFrom":"page","url":"https://b.example/"},
		{"kind":"path","title":"x","titleFrom":"page","machine":"dev","path":"/srv"}
	]}`)
	mark := dict.Current().WorkspaceContextFromPage()
	r := sh.Kisui("workspace", "context")
	if got := clitest.Lines(r.Out); len(got) != 3 || got[1] != "url "+mark+" Docs - https://example.com/" || got[2] != "url Mine - https://example.org/" || r.Err != dict.Current().WorkspaceContextOmitted(3)+"\n" {
		t.Errorf("the table: %+v", r)
	}
	r = sh.Kisui("workspace", "context", "--json")
	if !strings.Contains(r.Out, `"titleFrom": "page"`) || strings.Count(r.Out, "titleFrom") != 1 {
		t.Errorf("the JSON: %+v", r)
	}
	r = clitest.Window(t, `{"status":"had","workspace":{"id":"","name":"w"},"item":{"kind":"url","title":"Docs","titleFrom":"page","url":"https://example.com/"}}`).
		Kisui("workspace", "context", "add", "https://example.com/")
	if want := dict.Current().WorkspaceContextAddHad("w", "https://example.com/ ("+mark+" Docs)") + "\n"; r.Out != want {
		t.Errorf("add: %+v, want %q", r, want)
	}
}

func TestWorkspaceContextEmpty(t *testing.T) {
	t.Parallel()
	r := clitest.Window(t, `{}`).Kisui("workspace", "context", "--json")
	if r.Code != 0 || !strings.Contains(r.Out, `"items": []`) {
		t.Errorf("no items must be an empty list: %+v", r)
	}
}

// An argument with :// is sent as a URL as it is (the window checks it). Any
// other is a folder of this machine: a relative path is made absolute, and a
// file or a path that is not there is refused before the window is asked.
func TestWorkspaceContextAdd(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"status":"added","workspace":{"id":"gabc","name":"review"},"item":{"kind":"url","title":"","url":"https://example.com/"}}`)
	// ".." after the link is the parent of the folder the link points at, not
	// the folder before the link
	elsewhere := filepath.Join(sh.Home, "elsewhere")
	for _, dir := range []string{filepath.Join(sh.Cwd, "sub"), filepath.Join(sh.Home, "src"), filepath.Join(elsewhere, "project"), filepath.Join(elsewhere, "notes")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(sh.Cwd, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "project"), filepath.Join(sh.Cwd, "link")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ arg, kind, value string }{
		{"https://example.com/a?x=1", "url", "https://example.com/a?x=1"},
		// not checked here: the window refuses it with the reason
		{"ftp://example.com/", "url", "ftp://example.com/"},
		{"sub", "path", "$PWD/sub"},
		{".", "path", "$PWD"},
		{"sub/..", "path", "$PWD"},
		{sh.Cwd + "/sub/", "path", "$PWD/sub"},
		{"~", "path", "~"},
		{"~/src", "path", "~/src"},
		{"link/../notes", "path", "$HOME/elsewhere/notes"},
		{sh.Cwd + "/link/../notes", "path", "$HOME/elsewhere/notes"},
		// a link without "." or ".." is kept as the user wrote it
		{"link", "path", "$PWD/link"},
	} {
		args := []string{"workspace", "context", "add", "--title", "t", c.arg}
		if r := sh.Kisui(args...); r != (clitest.Result{Code: 0, Out: dict.Current().WorkspaceContextAddAdded("review", "https://example.com/") + "\n", Err: ""}) {
			t.Errorf("add %q: %+v", c.arg, r)
		}
		sh.CheckAsked(args, `{"cmd":"window","command":"workspace.context.add","long":true,"args":{"kind":"`+c.kind+`","value":"`+c.value+`","title":"t"}}`)
	}
	for _, arg := range []string{"file", "missing", "~/missing", filepath.Join(sh.Cwd, "file")} {
		if r := sh.Kisui("workspace", "context", "add", arg); r.Code != 1 || r.Out != "" || !strings.Contains(r.Err, arg) || sh.Requests() != nil {
			t.Errorf("%q must be refused: %+v", arg, r)
		}
	}
	// It takes no workspace and no machine.
	clitest.CheckUsage(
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
		r := clitest.Window(t, c.answer).Kisui("workspace", "context", "add", "https://example.com/")
		if r != (clitest.Result{Code: 0, Out: c.want + "\n", Err: ""}) || unprintable(r.Out) {
			t.Errorf("%s: %+v, want %q", c.answer, r, c.want)
		}
	}
}
