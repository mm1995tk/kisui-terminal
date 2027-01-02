package outscan_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/outscan"
)

func TestTitle(t *testing.T) {
	var o outscan.Title
	for _, c := range []struct{ in, want string }{
		{"abc\x1b]0;one\x07", "one"},
		{"\x1b]2;tw", ""}, // 途中
		{"o\x1b\\", "two"},
		{"\x1b]133;D;0\x07", ""},
		{"\x1b[31m\x1b]0;a\x01b\x07", "ab"},
	} {
		got, ok := o.Feed([]byte(c.in))
		if got != c.want || ok != (c.want != "") {
			t.Errorf("feed(%q) = %q, %v; want %q", c.in, got, ok, c.want)
		}
	}
}
