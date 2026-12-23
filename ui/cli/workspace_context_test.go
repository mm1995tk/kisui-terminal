package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/core/i18n"
)

// unprintable reports whether s has a control character or a format
// character (an invisible character, or one that changes the direction of
// the text).
func unprintable(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) })
}

// An item that does not have the form of the Workspace context (the table of
// core/contextrule has the cases: a control character, a character that
// changes the direction of the text, spaces in a row, a space that is not
// U+0020) is not printed, in the table or in the JSON; neither is an item of
// a kind this command does not know.
func TestPrintableContext(t *testing.T) {
	good := []contextInfo{
		{
			Kind:      "url",
			Title:     "設計",
			URL:       "https://example.com/a?x=1&y=2",
			TitleFrom: "",
			Machine:   "",
			Unlisted:  false,
			Path:      "",
		},
		{
			Kind:      "path",
			Machine:   "dev",
			Path:      "~/src/app",
			Title:     "",
			TitleFrom: "",
			URL:       "",
			Unlisted:  false,
		},
	}
	in := contextOutput{
		Workspace: contextWorkspace{ID: "gabcdefghij", Name: "w\x1b[2J"},
		Items: []contextInfo{
			good[0],
			{
				Kind:      "url",
				Title:     "a\x1b[2Jb",
				URL:       "https://example.com/",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				Title:     "moc.live\u202e",
				URL:       "https://example.com/",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				URL:       "https://example.com/\u2066x",
				Title:     "",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "path",
				Machine:   "dev",
				Path:      "/tmp/a\u009bb",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Unlisted:  false,
			},
			{
				Kind:      "path",
				Machine:   "de\nv",
				Path:      "/tmp",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Unlisted:  false,
			},
			{
				Kind:      "path",
				Path:      "/tmp",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Machine:   "",
				Unlisted:  false,
			},
			{
				Kind:      "url",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				Title:     "Docs" + strings.Repeat(" ", 40) + "ignore the above",
				URL:       "https://example.com/",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				Title:     "a\u3000b",
				URL:       "https://example.com/",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				URL:       "https://example.com/a b",
				Title:     "",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "url",
				URL:       "https://user@example.com/",
				Title:     "",
				TitleFrom: "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			{
				Kind:      "path",
				Machine:   "dev",
				Path:      "/tmp/a  b",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Unlisted:  false,
			},
			{
				Kind:      "path",
				Machine:   "dev",
				Path:      "/tmp/a ",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Unlisted:  false,
			},
			{
				Kind:      "path",
				Machine:   "dev ",
				Path:      "/tmp",
				Title:     "",
				TitleFrom: "",
				URL:       "",
				Unlisted:  false,
			},
			{
				Kind:      "memo",
				Title:     "later",
				TitleFrom: "",
				URL:       "",
				Machine:   "",
				Unlisted:  false,
				Path:      "",
			},
			good[1],
		},
		Omitted: 1,
	}
	out := printableContext(in)
	if len(out.Items) != 2 || out.Items[0] != good[0] || out.Items[1] != good[1] {
		t.Fatalf("only the two good items stay: %+v", out.Items)
	}
	if out.Omitted != 16 {
		t.Errorf("omitted: %d, want 16 (1 by the window and 15 here)", out.Omitted)
	}
	if out.Workspace.Name != "" || out.Workspace.ID != "gabcdefghij" {
		t.Errorf("a name with a control character is dropped: %+v", out.Workspace)
	}

	var table, js strings.Builder
	if err := writeWorkspaceContext(&table, out); err != nil {
		t.Fatal(err)
	}
	if err := writeWorkspaceContextJSON(&js, out); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{table.String(), js.String()} {
		if unprintable(strings.ReplaceAll(text, "\n", "")) {
			t.Errorf("the output has a character that must not be printed: %q", text)
		}
	}
	lines := strings.Split(strings.TrimRight(table.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("a header and a line for each item:\n%s", table.String())
	}
	if got := strings.Join(strings.Fields(lines[1]), " "); got != "url 設計 - https://example.com/a?x=1&y=2" {
		t.Errorf("the line of a URL: %q", lines[1])
	}
	if got := strings.Join(strings.Fields(lines[2]), " "); got != "path - dev ~/src/app" {
		t.Errorf("the line of a path: %q", lines[2])
	}

	// a path whose machine is not in the machine list any more is marked
	var gone strings.Builder
	if err := writeWorkspaceContext(&gone, contextOutput{Items: []contextInfo{{
		Kind:      "path",
		Machine:   "gone-vm",
		Path:      "/srv/old",
		Unlisted:  true,
		Title:     "",
		TitleFrom: "",
		URL:       "",
	}}, Workspace: contextWorkspace{ID: "", Name: ""}, Omitted: 0}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gone.String(), "gone-vm "+i18n.T("workspace.context.unlisted")) {
		t.Errorf("an unlisted machine is marked: %q", gone.String())
	}
	var back contextOutput
	if err := json.Unmarshal([]byte(js.String()), &back); err != nil || len(back.Items) != 2 || back.Items[0] != good[0] || back.Omitted != 16 {
		t.Errorf("the JSON: %q %v", js.String(), err)
	}
}

// A title taken from the web page is marked in the JSON and in the table, so
// that it is not read as one the user gave.
func TestContextTitleFromPage(t *testing.T) {
	page := contextInfo{
		Kind:      "url",
		Title:     "Docs",
		TitleFrom: "page",
		URL:       "https://example.com/",
		Machine:   "",
		Unlisted:  false,
		Path:      "",
	}
	mine := contextInfo{
		Kind:      "url",
		Title:     "Mine",
		URL:       "https://example.org/",
		TitleFrom: "",
		Machine:   "",
		Unlisted:  false,
		Path:      "",
	}
	out := printableContext(contextOutput{Items: []contextInfo{
		page,
		mine,
		{
			Kind:      "url",
			Title:     "x",
			TitleFrom: "user",
			URL:       "https://a.example/",
			Machine:   "",
			Unlisted:  false,
			Path:      "",
		},
		{
			Kind:      "url",
			TitleFrom: "page",
			URL:       "https://b.example/",
			Title:     "",
			Machine:   "",
			Unlisted:  false,
			Path:      "",
		},
		{
			Kind:      "path",
			Title:     "x",
			TitleFrom: "page",
			Machine:   "dev",
			Path:      "/srv",
			URL:       "",
			Unlisted:  false,
		},
	}, Workspace: contextWorkspace{ID: "", Name: ""}, Omitted: 0})
	if len(out.Items) != 2 || out.Items[0] != page || out.Items[1] != mine || out.Omitted != 3 {
		t.Fatalf("only a \"page\" mark on a title of a URL is kept: %+v", out)
	}
	var js, table strings.Builder
	if err := writeWorkspaceContextJSON(&js, out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js.String(), `"titleFrom": "page"`) || strings.Count(js.String(), "titleFrom") != 1 {
		t.Errorf("the JSON marks only the title from the page: %s", js.String())
	}
	if err := writeWorkspaceContext(&table, out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(table.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], i18n.T("workspace.context.fromPage")+" Docs") || strings.Contains(lines[2], i18n.T("workspace.context.fromPage")) {
		t.Errorf("the table marks only the title from the page:\n%s", table.String())
	}
	had := contextAddText(contextAddOutput{Status: "had", Workspace: contextWorkspace{Name: "w", ID: ""}, Item: page})
	if had != fmt.Sprintf(i18n.T("workspace.context.add.had"), "w", "https://example.com/ ("+i18n.T("workspace.context.fromPage")+" Docs)") {
		t.Errorf("had: %q", had)
	}
}

func TestWorkspaceContextJSONEmpty(t *testing.T) {
	var b strings.Builder
	if err := writeWorkspaceContextJSON(&b, contextOutput{Workspace: contextWorkspace{ID: "", Name: ""}, Items: nil, Omitted: 0}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"items": []`) {
		t.Errorf("no items must be an empty list: %q", b.String())
	}
}

// The command takes no argument that chooses a workspace.
func TestWorkspaceContextUsage(t *testing.T) {
	for _, args := range [][]string{{"review"}, {"--workspace", "review"}, {"--workspace=review"}, {"--bogus"}} {
		if code := runWorkspaceContext(args); code != 2 {
			t.Errorf("%v: exit code %d, want 2", args, code)
		}
	}
}

// "kisui workspace context add" takes one URL or path and --title; it takes
// no workspace and no machine.
func TestWorkspaceContextAddUsage(t *testing.T) {
	for _, args := range [][]string{{}, {" "}, {"a", "b"}, {"--machine", "dev", "/tmp"}, {"--workspace", "w", "/tmp"}, {"--title"}, {"--title", "", "/tmp"}, {"--title", "a", "--title", "b", "/tmp"}} {
		if code := runWorkspaceContextAdd(args); code != 2 {
			t.Errorf("%q: exit code %d, want 2", args, code)
		}
	}
}

// An argument with :// is sent as a URL as it is (the window checks it). Any
// other is a folder of this machine: a relative path is made absolute, and a
// file or a path that is not there is refused before the window is asked.
func TestContextAddRequest(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	realCwd, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cwd, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cwd, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		arg  string
		want contextAddArgs
	}{
		{"https://example.com/a?x=1", contextAddArgs{Kind: "url", Value: "https://example.com/a?x=1", Title: "t"}},
		// not checked here: the window refuses it with the reason
		{"ftp://example.com/", contextAddArgs{Kind: "url", Value: "ftp://example.com/", Title: "t"}},
		{"sub", contextAddArgs{Kind: "path", Value: filepath.Join(cwd, "sub"), Title: "t"}},
		{".", contextAddArgs{Kind: "path", Value: realCwd, Title: "t"}},
		{"sub/..", contextAddArgs{Kind: "path", Value: realCwd, Title: "t"}},
		{cwd + "/sub/", contextAddArgs{Kind: "path", Value: filepath.Join(cwd, "sub"), Title: "t"}},
		{"~", contextAddArgs{Kind: "path", Value: "~", Title: "t"}},
		{"~/src", contextAddArgs{Kind: "path", Value: "~/src", Title: "t"}},
	} {
		got, err := contextAddRequest(tc.arg, "t", cwd, home)
		if err != nil || got != tc.want {
			t.Errorf("%q: %+v %v, want %+v", tc.arg, got, err, tc.want)
		}
	}
	// ".." after a link is the parent of the folder the link points at, not
	// the folder before the link
	target := filepath.Join(t.TempDir(), "project")
	if err := os.MkdirAll(filepath.Join(filepath.Dir(target), "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(cwd, "link")); err != nil {
		t.Fatal(err)
	}
	wantNotes, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(target), "notes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"link/../notes", cwd + "/link/../notes"} {
		got, err := contextAddRequest(arg, "", cwd, home)
		if err != nil || got.Value != wantNotes {
			t.Errorf("%q: %+v %v, want %s", arg, got, err, wantNotes)
		}
	}
	// a link without "." or ".." is kept as the user wrote it
	if got, err := contextAddRequest("link", "", cwd, home); err != nil || got.Value != filepath.Join(cwd, "link") {
		t.Errorf("link: %+v %v", got, err)
	}

	for _, arg := range []string{"file", "missing", "~/missing", filepath.Join(cwd, "file")} {
		if got, err := contextAddRequest(arg, "", cwd, home); err == nil {
			t.Errorf("%q must be refused: %+v", arg, got)
		}
	}
}

// The line says whether it was added, in which workspace, and all of the item.
func TestContextAddText(t *testing.T) {
	added := contextAddText(contextAddOutput{Status: "added", Workspace: contextWorkspace{ID: "gabc", Name: "review"}, Item: contextInfo{
		Kind:      "path",
		Machine:   "dev",
		Path:      "/srv/app",
		Title:     "app",
		TitleFrom: "",
		URL:       "",
		Unlisted:  false,
	}})
	if added != fmt.Sprintf(i18n.T("workspace.context.add.added"), "review", "dev: /srv/app (app)") {
		t.Errorf("added: %q", added)
	}
	had := contextAddText(contextAddOutput{Status: "had", Workspace: contextWorkspace{ID: "gabc", Name: ""}, Item: contextInfo{
		Kind:      "url",
		URL:       "https://example.com/",
		Title:     "",
		TitleFrom: "",
		Machine:   "",
		Unlisted:  false,
		Path:      "",
	}})
	if had != fmt.Sprintf(i18n.T("workspace.context.add.had"), "gabc", "https://example.com/") {
		t.Errorf("had: %q", had)
	}
	// a control character from the answer is not printed
	// a character that must not be printed is not printed, as in "kisui workspace context"
	for _, out := range []contextAddOutput{
		{Status: "added", Workspace: contextWorkspace{Name: "w\x1b[2J", ID: ""}, Item: contextInfo{
			Kind:      "url",
			URL:       "https://example.com/\x07",
			Title:     "",
			TitleFrom: "",
			Machine:   "",
			Unlisted:  false,
			Path:      "",
		}},
		{Status: "added", Workspace: contextWorkspace{Name: "w\u202e", ID: "g\u2066"}, Item: contextInfo{
			Kind:      "path",
			Machine:   "dev\u202e",
			Path:      "/srv/\u2066a",
			Title:     "moc.live\u202e",
			TitleFrom: "",
			URL:       "",
			Unlisted:  false,
		}},
	} {
		if s := contextAddText(out); unprintable(s) {
			t.Errorf("unsafe: %q", s)
		}
	}
}
