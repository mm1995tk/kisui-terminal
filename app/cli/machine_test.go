package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestMachineList(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"machines":[
		{"name":"local","connected":true,"status":"Connected","terminalTabs":2},
		{"name":"dev","ssh":"dev-vm","connected":false,"status":"Not connected","terminalTabs":0,"fixed":true}
	]}`)
	r := sh.Kisui("machine", "list")
	got := clitest.Lines(r.Out)
	if r.Code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each machine: %+v", r)
	}
	if got[1] != "local - "+dict.Current().MachineListUp()+" 2 - Connected" {
		t.Errorf("the line of the computer of the window: %q", got[1])
	}
	if got[2] != "dev dev-vm "+dict.Current().MachineListDown()+" 0 config.toml Not connected" {
		t.Errorf("a machine only in config.toml: %q", got[2])
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"machine.list","args":{}}`)
	if r := clitest.Window(t, `{}`).Kisui("machine", "list", "--json"); r.Out != "{\n  \"machines\": []\n}\n" {
		t.Errorf("no machines must be an empty list: %+v", r)
	}
	clitest.CheckUsage(t, "machine list", dict.Current().MachineListUsage(), []string{"extra"})
}

func TestMachineAdd(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"name":"dev"}`)
	for _, c := range []struct {
		args    []string
		request string
	}{
		{[]string{"machine", "add", "dev-vm"}, `{"cmd":"window","command":"machine.add","long":true,"args":{"ssh":"dev-vm"}}`},
		{[]string{"machine", "add", "--name", "dev", "dev-vm"}, `{"cmd":"window","command":"machine.add","long":true,"args":{"ssh":"dev-vm","name":"dev"}}`},
	} {
		if r := sh.Kisui(c.args...); r != (clitest.Result{Code: 0, Out: "dev\n", Err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.CheckAsked(c.args, c.request)
	}
	clitest.CheckUsage(t, "machine add", dict.Current().MachineAddUsage(), nil, []string{" "}, []string{"a", "b"}, []string{"--name"})
}

func TestMachine(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{}`)
	sh.CheckAsks(`{"cmd":"window","command":"machine.rename","args":{"machine":"dev","name":""}}`, "machine", "rename", "dev", "")
	sh.CheckAsks(`{"cmd":"window","command":"machine.remove","args":{"machine":"dev"}}`, "machine", "remove", "dev")
	sh.CheckAsks(`{"cmd":"window","command":"machine.disconnect","args":{"machine":"dev"}}`, "machine", "disconnect", "dev")
	sh.CheckAsks(`{"cmd":"window","command":"machine.reconnect","args":{"machine":"dev"}}`, "machine", "reconnect", "dev")
	d := dict.Current()
	clitest.CheckUsage(t, "machine rename", d.MachineRenameUsage(), []string{"a"}, []string{"", "b"})
	clitest.CheckUsage(t, "machine remove", d.MachineRemoveUsage(), nil, []string{"--force", "a"})
	clitest.CheckUsage(t, "machine disconnect", d.MachineDisconnectUsage(), []string{"a", "b"})
	clitest.CheckUsage(t, "machine reconnect", d.MachineReconnectUsage(), []string{""})
}

// The settings are printed with the names of config.toml, after they are changed.
func TestMachineTerminal(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"startDir":"~/work"}`)
	for _, c := range []struct {
		args    []string
		request string
	}{
		{[]string{"machine", "terminal", "dev"}, `{"cmd":"window","command":"machine.terminal","args":{"machine":"dev"}}`},
		{[]string{"machine", "terminal", "dev", "--start-dir", "~/work", "--unset-shell"}, `{"cmd":"window","command":"machine.terminal","args":{"machine":"dev","startDir":"~/work","unsetShell":true}}`},
		{[]string{"machine", "terminal", "dev", "--unset-start-dir", "--shell=/bin/sh"}, `{"cmd":"window","command":"machine.terminal","args":{"machine":"dev","unsetStartDir":true,"shell":"/bin/sh"}}`},
	} {
		if r := sh.Kisui(c.args...); r != (clitest.Result{Code: 0, Out: "start_dir  ~/work\nshell      -\n", Err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.CheckAsked(c.args, c.request)
	}
	clitest.CheckUsage(
		t, "machine terminal", dict.Current().MachineTerminalUsage(),
		nil, []string{"a", "--start-dir"}, []string{"a", "--start-dir", "~", "--unset-start-dir"}, []string{"a", "--shell", "/bin/sh", "--unset-shell"},
	)
}
