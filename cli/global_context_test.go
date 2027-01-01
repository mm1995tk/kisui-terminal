package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

// The answer names no workspace, an item that must not be printed is counted
// and not printed, and no items are [].
func TestGlobalContextJSON(t *testing.T) {
	url := func(u string) contextInfo {
		return contextInfo{Kind: "url", Title: "", TitleFrom: "", URL: u, Machine: "", Unlisted: false, Path: ""}
	}
	for _, tc := range []struct {
		in   globalContextOutput
		want string
	}{
		{
			globalContextOutput{Items: nil, Omitted: 0},
			"{\n  \"items\": [],\n  \"omitted\": 0\n}\n",
		},
		{
			globalContextOutput{Items: []contextInfo{url("https://example.com/?a=1&b=2"), url("https://example.com/\x07")}, Omitted: 1},
			"{\n  \"items\": [\n    {\n      \"kind\": \"url\",\n      \"title\": \"\",\n      \"url\": \"https://example.com/?a=1&b=2\"\n    }\n  ],\n  \"omitted\": 2\n}\n",
		},
	} {
		var b bytes.Buffer
		if err := writeContextJSON(&b, printableGlobalContext(tc.in)); err != nil {
			t.Fatal(err)
		}
		if b.String() != tc.want {
			t.Errorf("got %s, want %s", b.String(), tc.want)
		}
	}
}

// The commands take no workspace and no machine.
func TestGlobalContextUsage(t *testing.T) {
	for _, args := range [][]string{{"x"}, {"--workspace", "w"}, {"--machine", "dev"}} {
		if code := runGlobalContext(args); code != 2 {
			t.Errorf("%q: exit code %d, want 2", args, code)
		}
	}
	for _, args := range [][]string{{}, {" "}, {"a", "b"}, {"--machine", "dev", "/tmp"}, {"--workspace", "w", "/tmp"}, {"--title"}} {
		if code := runGlobalContextAdd(args); code != 2 {
			t.Errorf("add %q: exit code %d, want 2", args, code)
		}
	}
	for _, run := range []func([]string) int{runGlobalContext, runGlobalContextAdd} {
		if code := run([]string{"--help"}); code != 0 {
			t.Errorf("--help: exit code %d, want 0", code)
		}
	}
}

// The line says whether it was added, and all of the item; a character that
// must not be printed is not printed.
func TestGlobalContextAddText(t *testing.T) {
	item := contextInfo{Kind: "path", Title: "app", TitleFrom: "", URL: "", Machine: "dev", Unlisted: false, Path: "/srv/app"}
	if s := globalContextAddText(globalContextAddOutput{Status: "added", Item: item}); s != dict.Current().GlobalContextAddAdded("dev: /srv/app (app)") {
		t.Errorf("added: %q", s)
	}
	if s := globalContextAddText(globalContextAddOutput{Status: "had", Item: item}); s != dict.Current().GlobalContextAddHad("dev: /srv/app (app)") {
		t.Errorf("had: %q", s)
	}
	item.Path = "/srv/\u2066a"
	item.Title = "moc.live\u202e"
	if s := globalContextAddText(globalContextAddOutput{Status: "added", Item: item}); unprintable(s) || strings.Contains(s, "moc") {
		t.Errorf("unsafe: %q", s)
	}
}
