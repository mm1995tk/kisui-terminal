package ctlclient

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

func TestMarkRequest(t *testing.T) {
	wd, _ := os.Getwd()
	for _, c := range []struct {
		args []string
		want core.CtlRequest
		ok   bool
	}{
		{args: []string{"add", "a.go", "37", "check", "this"}, want: core.CtlRequest{
			Cmd:   "mark",
			Op:    "add",
			Path:  filepath.Join(wd, "a.go"),
			Line:  "37",
			Text:  "check this",
			Stops: nil,
		}, ok: true},
		{args: []string{"list"}, want: core.CtlRequest{
			Cmd:   "mark",
			Op:    "list",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: true},
		{args: []string{"clear"}, want: core.CtlRequest{
			Cmd:   "mark",
			Op:    "clear",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: true},
		{args: []string{"clear", "a.go"}, want: core.CtlRequest{
			Cmd:   "mark",
			Op:    "clear",
			Path:  filepath.Join(wd, "a.go"),
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: true},
		{args: nil, want: core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: false},
		{args: []string{"add", "a.go", "37"}, want: core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: false},
		{args: []string{"list", "x"}, want: core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: false},
		{args: []string{"clear", "a", "b"}, want: core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: false},
		{args: []string{"remove"}, want: core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, ok: false},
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
