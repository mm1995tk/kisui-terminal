package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestWholeWindow(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{}`)
	sh.CheckAsks(`{"cmd":"window","command":"sidebar.toggle"}`, "sidebar", "toggle")
	sh.CheckAsks(`{"cmd":"window","command":"scale","args":{"action":"in"}}`, "scale", "in")
	sh.CheckAsks(`{"cmd":"window","command":"scale","args":{"action":"out"}}`, "scale", "out")
	sh.CheckAsks(`{"cmd":"window","command":"scale","args":{"action":"reset"}}`, "scale", "reset")
	sh.CheckAsks(`{"cmd":"window","command":"notice.update"}`, "notice", "update")
	sh.CheckAsks(`{"cmd":"window","command":"notice.dismiss"}`, "notice", "dismiss")
	sh.CheckAsks(`{"cmd":"window","command":"notice.focusNotified"}`, "notice", "focus-notified")
	sh.CheckAsks(`{"cmd":"window","command":"mascot.select","args":{"name":"cat"}}`, "mascot", "select", "cat")
	sh.CheckAsks(`{"cmd":"window","command":"mascot.reload"}`, "mascot", "reload")
	d := dict.Current()
	clitest.CheckUsage(t, "sidebar toggle", d.SidebarToggleUsage(), []string{"x"})
	clitest.CheckUsage(t, "scale", d.ScaleUsage(), nil, []string{"bigger"}, []string{"in", "out"})
	clitest.CheckUsage(t, "notice update", d.NoticeUpdateUsage(), []string{"x"})
	clitest.CheckUsage(t, "notice dismiss", d.NoticeDismissUsage(), []string{"--all"})
	clitest.CheckUsage(t, "notice focus-notified", d.NoticeFocusNotifiedUsage(), []string{"x"})
	clitest.CheckUsage(t, "mascot select", d.MascotSelectUsage(), nil, []string{" "}, []string{"a", "b"})
	clitest.CheckUsage(t, "mascot reload", d.MascotReloadUsage(), []string{"x"})
}

// The commands on the last download print the name of its file.
func TestNoticeDownload(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"name":"a\tb.pdf"}`)
	for _, c := range []struct {
		args    []string
		request string
	}{
		{[]string{"notice", "open-download", "a b.pdf"}, `{"cmd":"window","command":"notice.openDownload","args":{"name":"a b.pdf"}}`},
		{[]string{"notice", "reveal-download"}, `{"cmd":"window","command":"notice.revealDownload"}`},
	} {
		if r := sh.Kisui(c.args...); r != (clitest.Result{Code: 0, Out: "a b.pdf\n", Err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.CheckAsked(c.args, c.request)
	}
	d := dict.Current()
	clitest.CheckUsage(t, "notice open-download", d.NoticeOpenDownloadUsage(), nil, []string{"a", "b"}, []string{" "})
	clitest.CheckUsage(t, "notice reveal-download", d.NoticeRevealDownloadUsage(), []string{"x"})
}

func TestMascotList(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"current":"cat","entries":[{"name":"dog","error":"no image"},{"name":"cat","error":null}]}`)
	if r := sh.Kisui("mascot", "list"); r != (clitest.Result{Code: 0, Out: "  dog  (no image)\n* cat\n", Err: ""}) {
		t.Errorf("%+v", r)
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"mascot.list"}`)
	if r := clitest.Window(t, `{"current":null}`).Kisui("mascot", "list", "--json"); r.Out != "{\n  \"current\": null,\n  \"entries\": []\n}\n" {
		t.Errorf("no characters must be an empty list: %+v", r)
	}
	clitest.CheckUsage(t, "mascot list", dict.Current().MascotListUsage(), []string{"x"})
}
