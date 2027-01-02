package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestMachineList(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"machines":[
		{"name":"local","connected":true,"status":"Connected","terminalTabs":2},
		{"name":"dev","ssh":"dev-vm","connected":false,"status":"Not connected","terminalTabs":0,"fixed":true}
	]}`)
	r := sh.kisui("machine", "list")
	got := lines(r.out)
	if r.code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each machine: %+v", r)
	}
	if got[1] != "local - "+dict.Current().MachineListUp()+" 2 - Connected" {
		t.Errorf("the line of the computer of the window: %q", got[1])
	}
	if got[2] != "dev dev-vm "+dict.Current().MachineListDown()+" 0 config.toml Not connected" {
		t.Errorf("a machine only in config.toml: %q", got[2])
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"machine.list","args":{}}`)
	if r := window(t, `{}`).kisui("machine", "list", "--json"); r.out != "{\n  \"machines\": []\n}\n" {
		t.Errorf("no machines must be an empty list: %+v", r)
	}
	checkUsage(t, "machine list", dict.Current().MachineListUsage(), []string{"extra"})
}

func TestMachineAdd(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"name":"dev"}`)
	for _, c := range []asks{
		{[]string{"machine", "add", "dev-vm"}, `{"cmd":"window","command":"machine.add","long":true,"args":{"ssh":"dev-vm"}}`},
		{[]string{"machine", "add", "--name", "dev", "dev-vm"}, `{"cmd":"window","command":"machine.add","long":true,"args":{"ssh":"dev-vm","name":"dev"}}`},
	} {
		if r := sh.kisui(c.args...); r != (result{code: 0, out: "dev\n", err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.checkAsked(c.args, c.request)
	}
	checkUsage(t, "machine add", dict.Current().MachineAddUsage(), nil, []string{" "}, []string{"a", "b"}, []string{"--name"})
}

func TestMachine(t *testing.T) {
	t.Parallel()
	sh := window(t, `{}`)
	sh.checkAsks(
		"machine",
		asks{[]string{"rename", "dev", ""}, `{"cmd":"window","command":"machine.rename","args":{"machine":"dev","name":""}}`},
		asks{[]string{"remove", "dev"}, `{"cmd":"window","command":"machine.remove","args":{"machine":"dev"}}`},
		asks{[]string{"disconnect", "dev"}, `{"cmd":"window","command":"machine.disconnect","args":{"machine":"dev"}}`},
		asks{[]string{"reconnect", "dev"}, `{"cmd":"window","command":"machine.reconnect","args":{"machine":"dev"}}`},
	)
	d := dict.Current()
	checkUsage(t, "machine rename", d.MachineRenameUsage(), []string{"a"}, []string{"", "b"})
	checkUsage(t, "machine remove", d.MachineRemoveUsage(), nil, []string{"--force", "a"})
	checkUsage(t, "machine disconnect", d.MachineDisconnectUsage(), []string{"a", "b"})
	checkUsage(t, "machine reconnect", d.MachineReconnectUsage(), []string{""})
}

// The settings are printed with the names of config.toml, after they are changed.
func TestMachineTerminal(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"startDir":"~/work"}`)
	for _, c := range []asks{
		{[]string{"machine", "terminal", "dev"}, `{"cmd":"window","command":"machine.terminal","args":{"machine":"dev"}}`},
		{[]string{"machine", "terminal", "dev", "--start-dir", "~/work", "--unset-shell"}, `{
			"cmd":"window","command":"machine.terminal","args":{"machine":"dev","startDir":"~/work","unsetShell":true}}`},
		{[]string{"machine", "terminal", "dev", "--unset-start-dir", "--shell=/bin/sh"}, `{
			"cmd":"window","command":"machine.terminal","args":{"machine":"dev","unsetStartDir":true,"shell":"/bin/sh"}}`},
	} {
		if r := sh.kisui(c.args...); r != (result{code: 0, out: "start_dir  ~/work\nshell      -\n", err: ""}) {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.checkAsked(c.args, c.request)
	}
	checkUsage(
		t, "machine terminal", dict.Current().MachineTerminalUsage(),
		nil, []string{"a", "--start-dir"}, []string{"a", "--start-dir", "~", "--unset-start-dir"}, []string{"a", "--shell", "/bin/sh", "--unset-shell"},
	)
}
