package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// "kisui machine": the machines of the window, what the machine dialog of the
// window (leader m) lists and does. Each command asks the window (package subcommand),
// which writes config.local.toml as the dialog does. The window takes these
// only from a pane of the computer it runs on: they change where the window
// connects and its settings, so a pane of a remote machine is refused, whatever
// it is allowed. <machine> is the name of a machine (the one "--machine"
// takes; "local" is the computer of the window) or its ssh destination.

// machineInfo is one machine in the answer to "machine.list". "kisui machine
// list --json" prints these as they are, so the names of the fields are what
// an agent reads.
type machineInfo struct {
	Name string `json:"name"`
	// SSH is the ssh destination; empty for the computer of the window.
	SSH       string `json:"ssh,omitempty"`
	Connected bool   `json:"connected"`
	// Status is the line of the machine dialog about the connection.
	Status       string `json:"status"`
	TerminalTabs int    `json:"terminalTabs"`
	// Fixed is a machine only in config.toml, which the window does not change.
	Fixed bool `json:"fixed,omitempty"`
}

// terminalInfo is the answer to "machine.terminal": the folder a new terminal
// of the machine starts in and its shell, empty when not set.
type terminalInfo struct {
	StartDir string `json:"startDir,omitempty"`
	Shell    string `json:"shell,omitempty"`
}

// runMachineList is "kisui machine list [--json]": the machines in the order
// of the machine dialog.
func runMachineList(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().MachineListUsage())
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--json"})
	if !ok || len(f.Rest) != 0 {
		fmt.Fprintln(os.Stderr, dict.Current().MachineListUsage())
		return 2
	}
	var out struct {
		Machines []machineInfo `json:"machines"`
	}
	if code := subcommand.WindowRun("machine list", "machine.list", map[string]any{}, &out); code != 0 {
		return code
	}
	var err error
	if f.On["--json"] {
		err = writeMachineListJSON(os.Stdout, out.Machines)
	} else {
		err = writeMachineList(os.Stdout, out.Machines)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError("machine list", err))
		return 1
	}
	return 0
}

// writeMachineListJSON writes the machines as {"machines": [...]}, an empty
// list as [].
func writeMachineListJSON(w io.Writer, list []machineInfo) error {
	if list == nil {
		list = []machineInfo{}
	}
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(struct {
		Machines []machineInfo `json:"machines"`
	}{list})
}

// writeMachineList writes the machines as a table for a person, one line each.
func writeMachineList(w io.Writer, list []machineInfo) error {
	rows := [][]string{dict.Current().MachineListHeader()}
	for _, m := range list {
		state := dict.Current().MachineListDown()
		if m.Connected {
			state = dict.Current().MachineListUp()
		}
		note := ""
		if m.Fixed {
			note = "config.toml"
		}
		rows = append(rows, []string{tableCell(m.Name), tableCell(m.SSH), state, fmt.Sprint(m.TerminalTabs), tableCell(note), tableCell(m.Status)})
	}
	_, err := io.WriteString(w, subcommand.AlignColumns(rows))
	return err
}

// runMachineAdd is "kisui machine add [--name <name>] <ssh>": connect to the
// ssh destination and, once connected, add it to config.local.toml, as the
// add dialog does. The window may ask the person (to install kisui there, or
// a password of ssh), so it waits longer. It prints the name of the machine.
func runMachineAdd(args []string) int {
	usage := dict.Current().MachineAddUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, []string{"--name"}, nil)
	if !ok || len(f.Rest) != 1 || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	rq := map[string]any{"ssh": f.Rest[0]}
	if n, ok := f.Value["--name"]; ok {
		rq["name"] = n
	}
	var out struct {
		Name string `json:"name"`
	}
	if code := subcommand.WindowRunWith("machine add", panecmd.Request{
		Command:    "machine.add",
		Long:       true,
		Cmd:        "",
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Args:       nil,
		Probe:      false,
		Program:    "",
	}, rq, &out); code != 0 {
		return code
	}
	fmt.Println(out.Name)
	return 0
}

// runMachineRename is "kisui machine rename <machine> <name>". An empty name
// gives back the ssh destination as the name.
func runMachineRename(args []string) int {
	return runMachineTo(args, dict.Dict.MachineRenameUsage, "rename", 2, func(rq map[string]any, rest []string) {
		rq["name"] = rest[1]
	})
}

// runMachineRemove is "kisui machine remove <machine>": take it out of
// config.local.toml and disconnect it ("kisui serve" there keeps running).
func runMachineRemove(args []string) int {
	return runMachineTo(args, dict.Dict.MachineRemoveUsage, "remove", 1, nil)
}

// runMachineDisconnect is "kisui machine disconnect <machine>".
func runMachineDisconnect(args []string) int {
	return runMachineTo(args, dict.Dict.MachineDisconnectUsage, "disconnect", 1, nil)
}

// runMachineReconnect is "kisui machine reconnect <machine>": connect again,
// or now when it is waiting to.
func runMachineReconnect(args []string) int {
	return runMachineTo(args, dict.Dict.MachineReconnectUsage, "reconnect", 1, nil)
}

// runMachineTo runs a "kisui machine <cmd> <machine> ..." that takes words
// plain words (the first is the machine) and no flag; fill puts the rest in
// the request.
func runMachineTo(args []string, usageText dict.Sentence, cmd string, words int, fill func(rq map[string]any, rest []string)) int {
	usage := usageText(dict.Current())
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, nil)
	if !ok || len(f.Rest) != words || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	rq := map[string]any{"machine": f.Rest[0]}
	if fill != nil {
		fill(rq, f.Rest)
	}
	return subcommand.WindowRun("machine "+cmd, "machine."+cmd, rq, nil)
}

// runMachineTerminal is "kisui machine terminal <machine> [--start-dir <path>]
// [--shell <path>] [--unset-start-dir] [--unset-shell]": the terminal settings
// of the machine dialog (t). With no flag it prints them; a flag changes that
// one and keeps the other. It prints them as they are then.
func runMachineTerminal(args []string) int {
	usage := dict.Current().MachineTerminalUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, []string{"--start-dir", "--shell"}, []string{"--unset-start-dir", "--unset-shell"})
	if !ok || len(f.Rest) != 1 || strings.TrimSpace(f.Rest[0]) == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	_, setDir := f.Value["--start-dir"]
	_, setShell := f.Value["--shell"]
	if (setDir && f.On["--unset-start-dir"]) || (setShell && f.On["--unset-shell"]) {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	rq := map[string]any{"machine": f.Rest[0]}
	if setDir {
		rq["startDir"] = f.Value["--start-dir"]
	}
	if setShell {
		rq["shell"] = f.Value["--shell"]
	}
	if f.On["--unset-start-dir"] {
		rq["unsetStartDir"] = true
	}
	if f.On["--unset-shell"] {
		rq["unsetShell"] = true
	}
	var out terminalInfo
	if code := subcommand.WindowRun("machine terminal", "machine.terminal", rq, &out); code != 0 {
		return code
	}
	if err := writeTerminalInfo(os.Stdout, out); err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError("machine terminal", err))
		return 1
	}
	return 0
}

// writeTerminalInfo writes the settings a line each, with the names of
// config.toml ("-" for one that is not set).
func writeTerminalInfo(w io.Writer, t terminalInfo) error {
	_, err := io.WriteString(w, subcommand.AlignColumns([][]string{
		{"start_dir", tableCell(t.StartDir)},
		{"shell", tableCell(t.Shell)},
	}))
	return err
}
