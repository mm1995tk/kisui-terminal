package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

// The answer names no workspace, an item that must not be printed is counted
// and not printed, and no items are [].
func TestGlobalContext(t *testing.T) {
	t.Parallel()
	for answer, want := range map[string]string{
		`{}`: "{\n  \"items\": [],\n  \"omitted\": 0\n}\n",
		`{"items":[{"kind":"url","title":"","url":"https://example.com/?a=1&b=2"},{"kind":"url","title":"","url":"https://example.com/\u0007"}],"omitted":1}`: `{
  "items": [
    {
      "kind": "url",
      "title": "",
      "url": "https://example.com/?a=1&b=2"
    }
  ],
  "omitted": 2
}
`,
	} {
		sh := window(t, answer)
		if r := sh.kisui("global-context", "--json"); r != (result{code: 0, out: want, err: ""}) {
			t.Errorf("%s: %+v, want %s", answer, r, want)
		}
		sh.checkAsked(nil, `{"cmd":"window","command":"global.context","args":{}}`)
	}
	r := window(t, `{"items":[{"kind":"path","title":"app","machine":"dev","path":"/srv/app"}],"omitted":1}`).kisui("global-context")
	if got := lines(r.out); r.code != 0 || len(got) != 2 || got[1] != "path app dev /srv/app" || r.err != dict.Current().GlobalContextOmitted(1)+"\n" {
		t.Errorf("the table: %+v", r)
	}
	// It takes no workspace and no machine.
	checkUsage(t, "global-context", dict.Current().GlobalContextUsage(), []string{"x"}, []string{"--workspace", "w"}, []string{"--machine", "dev"})
}

// The line says whether it was added, and all of the item; a character that
// must not be printed is not printed.
func TestGlobalContextAdd(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct{ answer, want string }{
		{`{"status":"added","item":{"kind":"path","title":"app","machine":"dev","path":"/srv/app"}}`, d.GlobalContextAddAdded("dev: /srv/app (app)")},
		{`{"status":"had","item":{"kind":"path","title":"app","machine":"dev","path":"/srv/app"}}`, d.GlobalContextAddHad("dev: /srv/app (app)")},
		{`{"status":"added","item":{"kind":"path","title":"moc.live\u202e","machine":"dev","path":"/srv/\u2066a"}}`, d.GlobalContextAddAdded("dev:")},
	} {
		sh := window(t, c.answer)
		args := []string{"global-context", "add", "--title", "app", "."}
		if r := sh.kisui(args...); r != (result{code: 0, out: c.want + "\n", err: ""}) || unprintable(r.out) {
			t.Errorf("%s: %+v, want %q", c.answer, r, c.want)
		}
		sh.checkAsked(args, `{"cmd":"window","command":"global.context.add","long":true,"args":{"kind":"path","value":"$PWD","title":"app"}}`)
	}
	checkUsage(
		t, "global-context add", d.GlobalContextAddUsage(),
		nil, []string{" "}, []string{"a", "b"}, []string{"--machine", "dev", "/tmp"}, []string{"--workspace", "w", "/tmp"}, []string{"--title"},
	)
}
