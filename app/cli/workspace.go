package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// "kisui workspace": the workspaces of the window, which the window owns. Each
// command asks the window (package subcommand). <workspace> is the id of a workspace
// ("kisui workspace list" prints it) or its name; a name that two workspaces
// have is refused, with the ids to use instead. A workspace groups tabs, and
// may have none.

// workspaceInfo is one workspace in the answer to "workspace.list".
// "kisui workspace list --json" prints these as they are, so the names of the
// fields are what an agent reads.
type workspaceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Tabs is the number of tabs in it that the pane may reach.
	Tabs int `json:"tabs"`
	// Current is the workspace the window is in now.
	Current bool `json:"current,omitempty"`
	// Self is the workspace of the terminal tab of the pane that asked.
	Self bool `json:"self,omitempty"`
}

// runWorkspaceList is "kisui workspace list [--json]": the workspaces of the
// window that the pane may reach, with the number of their tabs, in the order
// of the sidebar. A workspace with no tab is listed too.
func runWorkspaceList(args []string) int {
	if subcommand.IsHelp(args) {
		fmt.Println(dict.Current().WorkspaceListUsage())
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--json"})
	if !ok || len(f.Rest) != 0 {
		fmt.Fprintln(os.Stderr, dict.Current().WorkspaceListUsage())
		return 2
	}
	var out struct {
		Workspaces []workspaceInfo `json:"workspaces"`
	}
	if code := subcommand.WindowRun("workspace list", "workspace.list", map[string]any{}, &out); code != 0 {
		return code
	}
	var err error
	if f.On["--json"] {
		err = writeWorkspaceListJSON(os.Stdout, out.Workspaces)
	} else {
		err = writeWorkspaceList(os.Stdout, out.Workspaces)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError("workspace list", err))
		return 1
	}
	return 0
}

// writeWorkspaceListJSON writes the workspaces as {"workspaces": [...]}, an
// empty list as [].
func writeWorkspaceListJSON(w io.Writer, list []workspaceInfo) error {
	if list == nil {
		list = []workspaceInfo{}
	}
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(struct {
		Workspaces []workspaceInfo `json:"workspaces"`
	}{list})
}

// writeWorkspaceList writes the workspaces as a table for a person: one line
// each, with a "*" in front of the workspace of the pane it runs in.
func writeWorkspaceList(w io.Writer, list []workspaceInfo) error {
	rows := [][]string{append([]string{" "}, dict.Current().WorkspaceListHeader()...)}
	for _, g := range list {
		mark := " "
		if g.Self {
			mark = "*"
		}
		note := ""
		if g.Current {
			note = dict.Current().WorkspaceListCurrent()
		}
		rows = append(rows, []string{mark, tableCell(g.ID), tableCell(g.Name), fmt.Sprint(g.Tabs), tableCell(note)})
	}
	_, err := io.WriteString(w, subcommand.AlignColumns(rows, 1))
	return err
}

// runWorkspaceNew is "kisui workspace new <name>": make a workspace with no
// tab at the end of the sidebar, as the n of the workspace switcher does (an
// empty name gives it a numbered name). The window stays where it is. It
// prints the id of the workspace.
func runWorkspaceNew(args []string) int {
	usage := dict.Current().WorkspaceNewUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, nil)
	if !ok || len(f.Rest) != 1 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	var out struct {
		ID string `json:"id"`
	}
	if code := subcommand.WindowRun("workspace new", "workspace.new", map[string]any{"name": f.Rest[0]}, &out); code != 0 {
		return code
	}
	fmt.Println(out.ID)
	return 0
}

// runWorkspaceRename is "kisui workspace rename <workspace> <name>": give the
// workspace the name. An empty name gives back its numbered name.
func runWorkspaceRename(args []string) int {
	return runWorkspaceTo(args, dict.Dict.WorkspaceRenameUsage, "rename", nil, 2, func(rq map[string]any, f subcommand.Flags) {
		rq["name"] = f.Rest[1]
	})
}

// runWorkspaceClose is "kisui workspace close [--force] <workspace>": close
// the workspace and all its tabs. One with a terminal tab that has a running
// program, or a database tab with SQL that has not been run, is refused, and
// closed with --force (the window does not ask).
func runWorkspaceClose(args []string) int {
	return runWorkspaceTo(args, dict.Dict.WorkspaceCloseUsage, "close", []string{"--force"}, 1, func(rq map[string]any, f subcommand.Flags) {
		if f.On["--force"] {
			rq["force"] = true
		}
	})
}

// runWorkspaceShow is "kisui workspace show <workspace>": go to the workspace
// in the window and turn the keys to the tab it shows.
func runWorkspaceShow(args []string) int {
	return runWorkspaceTo(args, dict.Dict.WorkspaceShowUsage, "show", nil, 1, func(map[string]any, subcommand.Flags) {})
}

// runWorkspaceMove is "kisui workspace move <workspace> --up|--down": one
// place up or down in the sidebar.
func runWorkspaceMove(args []string) int {
	usage := dict.Current().WorkspaceMoveUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--up", "--down"})
	if !ok || len(f.Rest) != 1 || f.Rest[0] == "" || f.On["--up"] == f.On["--down"] {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	dir := "down"
	if f.On["--up"] {
		dir = "up"
	}
	var out struct {
		Moved bool `json:"moved"`
	}
	if code := subcommand.WindowRun("workspace move", "workspace.move", map[string]any{"workspace": f.Rest[0], "dir": dir}, &out); code != 0 {
		return code
	}
	if !out.Moved { // the key does nothing at the end of the list either
		fmt.Fprintln(os.Stderr, dict.Current().WorkspaceMoveEdge())
	}
	return 0
}

// runWorkspaceTo runs a "kisui workspace <cmd> <workspace> ..." that acts on
// one workspace: args has words plain words (the first is the workspace) and
// at most the flags of toggle, and fill puts the rest in the request. It
// returns the process exit code.
func runWorkspaceTo(args []string, usageText dict.Sentence, cmd string, toggle []string, words int, fill func(rq map[string]any, f subcommand.Flags)) int {
	usage := usageText(dict.Current())
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, toggle)
	if !ok || len(f.Rest) != words || f.Rest[0] == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	rq := map[string]any{"workspace": f.Rest[0]}
	fill(rq, f)
	return subcommand.WindowRun("workspace "+cmd, "workspace."+cmd, rq, nil)
}
