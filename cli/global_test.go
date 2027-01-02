package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestWholeWindow(t *testing.T) {
	t.Parallel()
	sh := window(t, `{}`)
	sh.checkAsks(
		"",
		asks{[]string{"sidebar", "toggle"}, `{"cmd":"window","command":"sidebar.toggle"}`},
		asks{[]string{"scale", "in"}, `{"cmd":"window","command":"scale","args":{"action":"in"}}`},
		asks{[]string{"scale", "out"}, `{"cmd":"window","command":"scale","args":{"action":"out"}}`},
		asks{[]string{"scale", "reset"}, `{"cmd":"window","command":"scale","args":{"action":"reset"}}`},
		asks{[]string{"notice", "update"}, `{"cmd":"window","command":"notice.update"}`},
		asks{[]string{"notice", "dismiss"}, `{"cmd":"window","command":"notice.dismiss"}`},
		asks{[]string{"notice", "focus-notified"}, `{"cmd":"window","command":"notice.focusNotified"}`},
		asks{[]string{"mascot", "select", "cat"}, `{"cmd":"window","command":"mascot.select","args":{"name":"cat"}}`},
		asks{[]string{"mascot", "reload"}, `{"cmd":"window","command":"mascot.reload"}`},
	)
	d := dict.Current()
	checkUsage(t, "sidebar toggle", d.SidebarToggleUsage(), []string{"x"})
	checkUsage(t, "scale", d.ScaleUsage(), nil, []string{"bigger"}, []string{"in", "out"})
	checkUsage(t, "notice update", d.NoticeUpdateUsage(), []string{"x"})
	checkUsage(t, "notice dismiss", d.NoticeDismissUsage(), []string{"--all"})
	checkUsage(t, "notice focus-notified", d.NoticeFocusNotifiedUsage(), []string{"x"})
	checkUsage(t, "mascot select", d.MascotSelectUsage(), nil, []string{" "}, []string{"a", "b"})
	checkUsage(t, "mascot reload", d.MascotReloadUsage(), []string{"x"})
}

// The commands on the last download print the name of its file.
func TestNoticeDownload(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"name":"a\tb.pdf"}`)
	for _, c := range []asks{
		{[]string{"notice", "open-download", "a b.pdf"}, `{"cmd":"window","command":"notice.openDownload","args":{"name":"a b.pdf"}}`},
		{[]string{"notice", "reveal-download"}, `{"cmd":"window","command":"notice.revealDownload"}`},
	} {
		if r := sh.kisui(c.args...); r != (result{code: 0, out: "a b.pdf\n", err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.checkAsked(c.args, c.request)
	}
	d := dict.Current()
	checkUsage(t, "notice open-download", d.NoticeOpenDownloadUsage(), nil, []string{"a", "b"}, []string{" "})
	checkUsage(t, "notice reveal-download", d.NoticeRevealDownloadUsage(), []string{"x"})
}

func TestMascotList(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"current":"cat","entries":[{"name":"dog","error":"no image"},{"name":"cat","error":null}]}`)
	if r := sh.kisui("mascot", "list"); r != (result{code: 0, out: "  dog  (no image)\n* cat\n", err: ""}) {
		t.Errorf("%+v", r)
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"mascot.list"}`)
	if r := window(t, `{"current":null}`).kisui("mascot", "list", "--json"); r.out != "{\n  \"current\": null,\n  \"entries\": []\n}\n" {
		t.Errorf("no characters must be an empty list: %+v", r)
	}
	checkUsage(t, "mascot list", dict.Current().MascotListUsage(), []string{"x"})
}
