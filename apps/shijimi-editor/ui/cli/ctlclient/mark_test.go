package ctlclient

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
)

func TestMarkRequest(t *testing.T) {
	wd, _ := os.Getwd()
	for _, c := range []struct {
		args []string
		want ctl.Request
		ok   bool
	}{
		{[]string{"add", "a.go", "37", "check", "this"}, ctl.Request{Cmd: "mark", Op: "add", Path: filepath.Join(wd, "a.go"), Line: "37", Text: "check this"}, true},
		{[]string{"list"}, ctl.Request{Cmd: "mark", Op: "list"}, true},
		{[]string{"clear"}, ctl.Request{Cmd: "mark", Op: "clear"}, true},
		{[]string{"clear", "a.go"}, ctl.Request{Cmd: "mark", Op: "clear", Path: filepath.Join(wd, "a.go")}, true},
		{nil, ctl.Request{}, false},
		{[]string{"add", "a.go", "37"}, ctl.Request{}, false},
		{[]string{"list", "x"}, ctl.Request{}, false},
		{[]string{"clear", "a", "b"}, ctl.Request{}, false},
		{[]string{"remove"}, ctl.Request{}, false},
	} {
		got, ok, err := markRequest(c.args)
		if err != nil || ok != c.ok || got.Cmd != c.want.Cmd || got.Op != c.want.Op || got.Path != c.want.Path || got.Line != c.want.Line || got.Text != c.want.Text {
			t.Errorf("%q = %+v %v %v, want %+v %v", c.args, got, ok, err, c.want, c.ok)
		}
	}
}

func TestRunMarkUsage(t *testing.T) {
	var errOut []string
	if Run([]string{"mark", "add", "a.go"}, func(string) {}, func(s string) { errOut = append(errOut, s) }) != 2 || len(errOut) != 1 {
		t.Errorf("usage: %v", errOut)
	}
}
