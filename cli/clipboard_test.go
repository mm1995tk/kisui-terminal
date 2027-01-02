package cli_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

// A line of the history is its number, when it was copied and the text on one
// line, cut when long.
func TestClipboardHistory(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"entries":[{"text":"a\n  b","copiedAt":0},{"text":"`+strings.Repeat("あ", 105)+`","copiedAt":60000}]}`)
	if r := sh.kisui("clipboard", "history"); r != (result{
		code: 0, out: "1  1970-01-01 00:00  a b\n2  1970-01-01 00:01  " + strings.Repeat("あ", 100) + "…\n", err: "",
	}) {
		t.Errorf("%+v", r)
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"clipboard.history","long":true}`)
	if r := sh.kisui("clipboard", "history", "--json"); r.code != 0 || !strings.Contains(r.out, `"text": "a\n  b"`) || !strings.Contains(r.out, strings.Repeat("あ", 105)) {
		t.Errorf("--json: %+v", r)
	}
	none := window(t, `{}`)
	if r := none.kisui("clipboard", "history"); r != (result{code: 0, out: "", err: ""}) {
		t.Errorf("empty: %+v", r)
	}
	if r := none.kisui("clipboard", "history", "--json"); r.out != "{\n  \"entries\": []\n}\n" {
		t.Errorf("empty --json: %+v", r)
	}
	checkUsage(t, "clipboard history", dict.Current().ClipboardHistoryUsage(), []string{"x"}, []string{"--all"})
}
