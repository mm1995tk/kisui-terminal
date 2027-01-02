package ctlclient_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

func TestRunMark(t *testing.T) {
	sock := filepath.Join(isolate(t), "1.sock")
	var got []core.CtlRequest
	srv, err := core.ListenCtl(sock, func(r core.CtlRequest) core.CtlResponse {
		got = append(got, r)
		return core.CtlResponse{OK: true, Error: "", Message: "done"}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	wd, _ := os.Getwd()
	run := func(args ...string) (code int, out, errOut []string) {
		code = ctlclient.Run(append([]string{"mark"}, args...), nil, func(s string) { out = append(out, s) }, func(s string) { errOut = append(errOut, s) })
		return code, out, errOut
	}
	for _, c := range []struct {
		args           []string
		op, path, line string
		text           string
	}{
		{args: []string{"add", "a.go", "37", "check", "this"}, op: "add", path: filepath.Join(wd, "a.go"), line: "37", text: "check this"},
		{args: []string{"list"}, op: "list", path: "", line: "", text: ""},
		{args: []string{"clear"}, op: "clear", path: "", line: "", text: ""},
		{args: []string{"clear", "a.go"}, op: "clear", path: filepath.Join(wd, "a.go"), line: "", text: ""},
	} {
		got = nil
		if code, out, errOut := run(c.args...); code != 0 || !reflect.DeepEqual(out, []string{"done"}) || errOut != nil {
			t.Errorf("mark %q: %d %q %q", c.args, code, out, errOut)
		}
		if want := []core.CtlRequest{{Cmd: "mark", Op: c.op, Path: c.path, Line: c.line, Text: c.text, Stops: nil}}; !reflect.DeepEqual(got, want) {
			t.Errorf("mark %q asked for %+v, want %+v", c.args, got, want)
		}
	}
	got = nil
	for _, args := range [][]string{nil, {"add", "a.go"}, {"add", "a.go", "37"}, {"list", "x"}, {"clear", "a", "b"}, {"remove"}} {
		if code, _, errOut := run(args...); code != 2 || !reflect.DeepEqual(errOut, []string{dict.Current().ControlUsageMark()}) || got != nil {
			t.Errorf("mark %q: %d %q, asked for %+v", args, code, errOut, got)
		}
	}
}
