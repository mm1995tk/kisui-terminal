package cli_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// A line of the history is its number, when it was copied and the text on one
// line, cut when long.
func TestClipboardHistory(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"entries":[{"text":"a\n  b","copiedAt":0},{"text":"`+strings.Repeat("あ", 105)+`","copiedAt":60000}]}`)
	if r := sh.Kisui("clipboard", "history"); r != (clitest.Result{
		Code: 0, Out: "1  1970-01-01 00:00  a b\n2  1970-01-01 00:01  " + strings.Repeat("あ", 100) + "…\n", Err: "",
	}) {
		t.Errorf("%+v", r)
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"clipboard.history","long":true}`)
	if r := sh.Kisui("clipboard", "history", "--json"); r.Code != 0 || !strings.Contains(r.Out, `"text": "a\n  b"`) || !strings.Contains(r.Out, strings.Repeat("あ", 105)) {
		t.Errorf("--json: %+v", r)
	}
	none := clitest.Window(t, `{}`)
	if r := none.Kisui("clipboard", "history"); r != (clitest.Result{Code: 0, Out: "", Err: ""}) {
		t.Errorf("empty: %+v", r)
	}
	if r := none.Kisui("clipboard", "history", "--json"); r.Out != "{\n  \"entries\": []\n}\n" {
		t.Errorf("empty --json: %+v", r)
	}
	clitest.CheckUsage(t, "clipboard history", dict.Current().ClipboardHistoryUsage(), []string{"x"}, []string{"--all"})
}
