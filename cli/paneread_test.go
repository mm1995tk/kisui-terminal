package cli

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

func TestParseRead(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want read
		ok   bool
	}{
		{[]string{"foo"}, read{target: "foo", machine: "", lines: 0}, true},
		{[]string{"foo", "--lines", "200"}, read{target: "foo", lines: 200, machine: ""}, true},
		{[]string{"--lines=5", "t3"}, read{target: "t3", lines: 5, machine: ""}, true},
		{[]string{"--lines", "0", "--", "-x"}, read{target: "-x", machine: "", lines: 0}, true},
		{[]string{"--machine", "dev", "bar"}, read{target: "bar", machine: "dev", lines: 0}, true},
		{[]string{"bar", "--machine=local", "--lines", "3"}, read{target: "bar", machine: "local", lines: 3}, true},
		{nil, read{target: "", machine: "", lines: 0}, false},
		{[]string{""}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "bar"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--lines"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--lines", "-1"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--lines", "x"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--lines=1", "--lines=2"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--json"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"--", "a", "b"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--machine"}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--machine="}, read{target: "", machine: "", lines: 0}, false},
		{[]string{"foo", "--machine", "a", "--machine", "b"}, read{target: "", machine: "", lines: 0}, false},
	} {
		got, ok := parseRead(tc.args)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("parseRead(%q) = %+v %v, want %+v %v", tc.args, got, ok, tc.want, tc.ok)
		}
	}
}

// A wrong argument is a usage error (2) before asking anything; the right ones
// outside a pane are an error (1).
func TestRunPaneReadOutsidePane(t *testing.T) {
	t.Setenv(panecmd.EnvSocket, "")
	for _, c := range []struct {
		args []string
		want int
	}{
		{nil, 2},
		{[]string{"foo", "--lines", "-3"}, 2},
		{[]string{"foo"}, 1},
		{[]string{"foo", "--lines", "200"}, 1},
	} {
		if got := runPaneRead(c.args); got != c.want {
			t.Errorf("%q: %d, want %d", c.args, got, c.want)
		}
	}
}
