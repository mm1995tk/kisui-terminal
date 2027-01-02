package main

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
)

// paneFrom reads which pane of kisui-terminal this process is a program of: nil when
// it is in none, or in a terminal that a multiplexer draws inside of one (the pane has
// the other terminals of the multiplexer in it too). argv is what the editor in the
// pane starts with.
func paneFrom(getenv func(string) string, environ func() []string, argv []string) *cli.Pane {
	terminal := getenv(cli.EnvGUIPrimary)
	multiplexed := slices.ContainsFunc([]string{"TMUX", "STY", "ZELLIJ", "HERDR_ENV"}, func(k string) bool { return getenv(k) != "" })
	if terminal == "" || multiplexed {
		return nil
	}
	// The editor in the pane is not a program of this terminal.
	env := slices.DeleteFunc(environ(), func(kv string) bool { return strings.HasPrefix(kv, cli.EnvGUIPrimary+"=") })
	pane := cli.Pane{Terminal: terminal, Args: argv, Env: env}
	return &pane
}

// targetFrom reads which editor a subcommand talks to.
func targetFrom(getenv func(string) string) ctlclient.Target {
	return ctlclient.Target{Workspace: getenv(cli.EnvGUIWorkspace), Otherwise: placeFrom(getenv)}
}

func placeFrom(getenv func(string) string) ctlclient.Place {
	if path := getenv(cli.EnvSocket); path != "" {
		return ctlclient.Socket{Path: path}
	}
	if ws := getenv(cli.EnvHerdrWorkspace); ws != "" {
		return ctlclient.Herdr{Workspace: ws, Pane: getenv(cli.EnvHerdrPane)}
	}
	return ctlclient.Only{}
}
