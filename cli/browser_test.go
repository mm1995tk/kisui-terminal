package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestBrowser(t *testing.T) {
	t.Parallel()
	sh := window(t, `{}`)
	sh.checkAsks(
		"browser",
		asks{[]string{"url", "t", "https://a.example"}, `{"cmd":"window","command":"browser.url","args":{"tab":"t","url":"https://a.example"}}`},
		asks{[]string{"back", "t"}, `{"cmd":"window","command":"browser.back","args":{"tab":"t"}}`},
		asks{[]string{"forward", "t"}, `{"cmd":"window","command":"browser.forward","args":{"tab":"t"}}`},
		asks{[]string{"reload", "t"}, `{"cmd":"window","command":"browser.reload","args":{"tab":"t"}}`},
		asks{[]string{"stop", "t"}, `{"cmd":"window","command":"browser.stop","args":{"tab":"t"}}`},
		asks{[]string{"close", "t"}, `{"cmd":"window","command":"browser.close","args":{"tab":"t"}}`},
		asks{[]string{"rename", "t", ""}, `{"cmd":"window","command":"browser.rename","args":{"tab":"t","name":""}}`},
		asks{[]string{"external", "t"}, `{"cmd":"window","command":"browser.external","args":{"tab":"t"}}`},
		asks{[]string{"bookmark", "add", "t"}, `{"cmd":"window","command":"browser.bookmark","args":{"tab":"t"}}`},
		asks{[]string{"devtools", "t"}, `{"cmd":"window","command":"browser.devtools","args":{"tab":"t"}}`},
		asks{[]string{"login", "t"}, `{"cmd":"window","command":"browser.login","args":{"tab":"t"}}`},
	)
	d := dict.Current()
	checkUsage(t, "browser url", d.BrowserURLUsage(), []string{"tab"}, []string{"", "https://a.example"})
	checkUsage(t, "browser rename", d.BrowserRenameUsage(), []string{"tab"})
	checkUsage(t, "browser back", d.BrowserBackUsage(), nil)
	checkUsage(t, "browser close", d.BrowserCloseUsage(), []string{"a", "b"})
	checkUsage(t, "browser bookmark add", d.BrowserBookmarkAddUsage(), nil)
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
		sh := window(t, c.answer)
		args := append([]string{"browser"}, c.args...)
		if r := sh.kisui(args...); r != (result{code: 0, out: c.out + "\n", err: ""}) {
			t.Errorf("kisui %q: %+v", args, r)
		}
		sh.checkAsked(args, c.request)
	}
	checkUsage(t, "browser new", d.BrowserNewUsage(), []string{"a", "b"}, []string{"--bogus"}, []string{""})
	checkUsage(t, "browser copy-url", d.BrowserCopyURLUsage(), nil)
	checkUsage(t, "browser find", d.BrowserFindUsage(), []string{"tab"})
}

func TestBrowserBookmarkList(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"bookmarks":[{"url":"https://a.example/","title":""}]}`)
	r := sh.kisui("browser", "bookmark", "list")
	if got := lines(r.out); r.code != 0 || len(got) != 2 || got[1] != "https://a.example/ -" {
		t.Errorf("the table: %+v", r)
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"browser.bookmarks","args":{}}`)
	if r := window(t, `{}`).kisui("browser", "bookmark", "list", "--json"); r.out != "{\n  \"bookmarks\": []\n}\n" {
		t.Errorf("no bookmarks must be an empty list: %+v", r)
	}
	checkUsage(t, "browser bookmark list", dict.Current().BrowserBookmarkListUsage(), []string{"extra"})
}
