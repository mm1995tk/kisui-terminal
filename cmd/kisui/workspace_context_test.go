package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/internal/i18n"
)

func TestUnsafeContextText(t *testing.T) {
	for _, c := range []string{"\x00", "\x07", "\t", "\n", "\x1b", "\x7f", "\u0080", "\u009b", "\u009f", "\u202a", "\u202e", "\u2066", "\u2069"} {
		if !unsafeContextText("a" + c + "b") {
			t.Errorf("%q must not be printed", c)
		}
	}
	for _, s := range []string{"", "abc", "日本語 の題", " ", "⁪"} {
		if unsafeContextText(s) {
			t.Errorf("%q may be printed", s)
		}
	}
}

// An item with a control character or a character that changes the direction
// of the text is not printed, in the table or in the JSON; neither is an item
// of a kind this command does not know.
func TestPrintableContext(t *testing.T) {
	good := []contextInfo{
		{Kind: "url", Title: "設計", URL: "https://example.com/a?x=1&y=2"},
		{Kind: "path", Machine: "dev", Path: "~/src/app"},
	}
	in := contextOutput{
		Workspace: contextWorkspace{ID: "gabcdefghij", Name: "w\x1b[2J"},
		Items: []contextInfo{
			good[0],
			{Kind: "url", Title: "a\x1b[2Jb", URL: "https://example.com/"},
			{Kind: "url", Title: "moc.live\u202e", URL: "https://example.com/"},
			{Kind: "url", URL: "https://example.com/\u2066x"},
			{Kind: "path", Machine: "dev", Path: "/tmp/a\u009bb"},
			{Kind: "path", Machine: "de\nv", Path: "/tmp"},
			{Kind: "path", Path: "/tmp"},
			{Kind: "url"},
			{Kind: "memo", Title: "later"},
			good[1],
		},
		Omitted: 1,
	}
	out := printableContext(in)
	if len(out.Items) != 2 || out.Items[0] != good[0] || out.Items[1] != good[1] {
		t.Fatalf("only the two good items stay: %+v", out.Items)
	}
	if out.Omitted != 9 {
		t.Errorf("omitted: %d, want 9 (1 by the window and 8 here)", out.Omitted)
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
		if unsafeContextText(strings.ReplaceAll(text, "\n", "")) {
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
	if err := writeWorkspaceContext(&gone, contextOutput{Items: []contextInfo{{Kind: "path", Machine: "gone-vm", Path: "/srv/old", Unlisted: true}}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gone.String(), "gone-vm "+i18n.T("workspace.context.unlisted")) {
		t.Errorf("an unlisted machine is marked: %q", gone.String())
	}
	var back contextOutput
	if err := json.Unmarshal([]byte(js.String()), &back); err != nil || len(back.Items) != 2 || back.Items[0] != good[0] || back.Omitted != 9 {
		t.Errorf("the JSON: %q %v", js.String(), err)
	}
}

func TestWorkspaceContextJSONEmpty(t *testing.T) {
	var b strings.Builder
	if err := writeWorkspaceContextJSON(&b, contextOutput{}); err != nil {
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
