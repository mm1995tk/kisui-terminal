package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestBrowser(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{}`)
	sh.CheckAsks(`{"cmd":"window","command":"browser.url","args":{"tab":"t","url":"https://a.example"}}`, "browser", "url", "t", "https://a.example")
	sh.CheckAsks(`{"cmd":"window","command":"browser.back","args":{"tab":"t"}}`, "browser", "back", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.forward","args":{"tab":"t"}}`, "browser", "forward", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.reload","args":{"tab":"t"}}`, "browser", "reload", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.stop","args":{"tab":"t"}}`, "browser", "stop", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.close","args":{"tab":"t"}}`, "browser", "close", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.rename","args":{"tab":"t","name":""}}`, "browser", "rename", "t", "")
	sh.CheckAsks(`{"cmd":"window","command":"browser.external","args":{"tab":"t"}}`, "browser", "external", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.bookmark","args":{"tab":"t"}}`, "browser", "bookmark", "add", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.devtools","args":{"tab":"t"}}`, "browser", "devtools", "t")
	sh.CheckAsks(`{"cmd":"window","command":"browser.login","args":{"tab":"t"}}`, "browser", "login", "t")
	d := dict.Current()
	clitest.CheckUsage(t, "browser url", d.BrowserURLUsage(), []string{"tab"}, []string{"", "https://a.example"})
	clitest.CheckUsage(t, "browser rename", d.BrowserRenameUsage(), []string{"tab"})
	clitest.CheckUsage(t, "browser back", d.BrowserBackUsage(), nil)
	clitest.CheckUsage(t, "browser close", d.BrowserCloseUsage(), []string{"a", "b"})
	clitest.CheckUsage(t, "browser bookmark add", d.BrowserBookmarkAddUsage(), nil)
}

// The commands that print what the window answers.
func TestBrowserAnswers(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct {
		args            []string
		request, answer string
		out             string
	}{
		{[]string{"new"}, `{"cmd":"window","command":"browser.new","args":{}}`, `{"id":"tabc"}`, "tabc"},
		{[]string{"new", "--private", "https://a.example"}, `{"cmd":"window","command":"browser.new","args":{"private":true,"url":"https://a.example"}}`, `{"id":"tabc"}`, "tabc"},
		{[]string{"copy-url", "t"}, `{"cmd":"window","command":"browser.copyUrl","args":{"tab":"t"}}`, `{"url":"https://a.example/"}`, "https://a.example/"},
		{[]string{"find", "t", "word"}, `{"cmd":"window","command":"browser.find","args":{"tab":"t","text":"word"}}`, `{"found":true}`, d.BrowserFindFound()},
		{[]string{"find", "t", "word"}, `{"cmd":"window","command":"browser.find","args":{"tab":"t","text":"word"}}`, `{"found":false}`, d.BrowserFindNotFound()},
	} {
		sh := clitest.Window(t, c.answer)
		args := append([]string{"browser"}, c.args...)
		if r := sh.Kisui(args...); r != (clitest.Result{Code: 0, Out: c.out + "\n", Err: ""}) {
			t.Errorf("kisui %q: %+v", args, r)
		}
		sh.CheckAsked(args, c.request)
	}
	clitest.CheckUsage(t, "browser new", d.BrowserNewUsage(), []string{"a", "b"}, []string{"--bogus"}, []string{""})
	clitest.CheckUsage(t, "browser copy-url", d.BrowserCopyURLUsage(), nil)
	clitest.CheckUsage(t, "browser find", d.BrowserFindUsage(), []string{"tab"})
}

func TestBrowserBookmarkList(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"bookmarks":[{"url":"https://a.example/","title":""}]}`)
	r := sh.Kisui("browser", "bookmark", "list")
	if got := clitest.Lines(r.Out); r.Code != 0 || len(got) != 2 || got[1] != "https://a.example/ -" {
		t.Errorf("the table: %+v", r)
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"browser.bookmarks","args":{}}`)
	if r := clitest.Window(t, `{}`).Kisui("browser", "bookmark", "list", "--json"); r.Out != "{\n  \"bookmarks\": []\n}\n" {
		t.Errorf("no bookmarks must be an empty list: %+v", r)
	}
	clitest.CheckUsage(t, "browser bookmark list", dict.Current().BrowserBookmarkListUsage(), []string{"extra"})
}
