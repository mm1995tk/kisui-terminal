// Package cli is the commands of kisui, the server of kisui-terminal (cmd/kisui is its main): "kisui serve" is the headless
// server the GUI talks to, "kisui attach" the bridge to it, and "kisui relay"
// relays the GUI's connections to the localhost ports of a remote machine.
// "kisui proxy" runs the recording proxy by itself. The
// other commands run in a pane: "kisui open" asks the "kisui serve" of the pane for
// something (core/panecmd), "kisui tab", "kisui workspace", "kisui machine" and "kisui browser" ask the window through it
// (package subcommand), and "kisui notify" and "kisui clipboard" talk to the terminal
// of the pane (ui/cli/internal/tty).
package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/core/buildinfo"
	"github.com/mm1995tk/kisui-terminal/core/settings"
	"github.com/mm1995tk/kisui-terminal/dict"
	build "github.com/mm1995tk/kisui-terminal/support/buildinfo"
	"github.com/mm1995tk/kisui-terminal/ui/cli/subcommand"
)

// commands are the commands of kisui itself (withApps adds those of the Apps).
var commands = []subcommand.Command{
	{
		Name: "serve",
		Help: dict.Dict.HelpServe,
		Run:  runServe,
		Args: "",
		Sub:  nil,
	},
	{
		Name: "attach",
		Help: dict.Dict.HelpAttach,
		Run:  runAttach,
		Args: "",
		Sub:  nil,
	},
	{
		Name: "relay",
		Help: dict.Dict.HelpRelay,
		Run:  runRelay,
		Args: "",
		Sub:  nil,
	},
	{Name: "proxy", Args: "[--listen <addr>] [-v]", Help: dict.Dict.HelpProxy, Run: runProxy, Sub: []subcommand.Command{
		{
			Name: "panel",
			Args: "<tab>",
			Help: dict.Dict.HelpProxyPanel,
			Run:  runProxyPanel,
			Sub:  nil,
		},
		{
			Name: "close",
			Args: "<tab>",
			Help: dict.Dict.HelpProxyClose,
			Run:  runProxyClose,
			Sub:  nil,
		},
		{
			Name: "stop",
			Args: "<tab>",
			Help: dict.Dict.HelpProxyStop,
			Run:  runProxyStop,
			Sub:  nil,
		},
		{
			Name: "hold",
			Args: "[--off] <tab>",
			Help: dict.Dict.HelpProxyHold,
			Run:  runProxyHold,
			Sub:  nil,
		},
	}},
	{
		Name: "open",
		Args: "<file|url>",
		Help: dict.Dict.HelpOpen,
		Run:  runOpen,
		Sub:  nil,
	},
	{
		Name: "update",
		Help: dict.Dict.HelpUpdate,
		Run:  runUpdate,
		Args: "",
		Sub:  nil,
	},
	{
		Name: "notify",
		Args: "<text>",
		Help: dict.Dict.HelpNotify,
		Run:  runNotify,
		Sub:  nil,
	},
	{
		Name: "arecord",
		Args: "[-f S16_LE -r 16000 -c 1 -t raw] [-|<file>]",
		Help: dict.Dict.HelpArecord,
		Run:  runArecord,
		Sub:  nil,
	},
	{
		Name: "clipboard",
		Sub: []subcommand.Command{
			{
				Name: "copy",
				Help: dict.Dict.HelpClipboardCopy,
				Run:  runClipboardCopy,
				Args: "",
				Sub:  nil,
			},
			{
				Name: "paste",
				Help: dict.Dict.HelpClipboardPaste,
				Run:  runClipboardPaste,
				Args: "",
				Sub:  nil,
			},
			{
				Name: "history",
				Args: "[--json]",
				Help: dict.Dict.HelpClipboardHistory,
				Run:  runClipboardHistory,
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "pane",
		Sub: []subcommand.Command{
			{
				Name: "split",
				Args: "--right|--down|--left|--up [--name <name>] [command ...]",
				Help: dict.Dict.HelpPaneSplit,
				Run:  runPaneSplit,
				Sub:  nil,
			},
			{
				Name: "title",
				Args: "<name>",
				Help: dict.Dict.HelpPaneTitle,
				Run:  runPaneTitle,
				Sub:  nil,
			},
			{
				Name: "read",
				Args: "[--machine <machine>] <name|id> [--lines <n>]",
				Help: dict.Dict.HelpPaneRead,
				Run:  runPaneRead,
				Sub:  nil,
			},
			{
				Name: "list",
				Args: "[--json] [--machine <machine>]",
				Help: dict.Dict.HelpPaneList,
				Run:  runPaneList,
				Sub:  nil,
			},
			{
				Name: "open",
				Args: "--workspace <name> [--new] --name <name> [--cwd <folder>] [--machine <machine>] [-- command ...]",
				Help: dict.Dict.HelpPaneOpen,
				Run:  runPaneOpen,
				Sub:  nil,
			},
			{
				Name: "send",
				Args: "[--machine <machine>] <name|id> <text>",
				Help: dict.Dict.HelpPaneSend,
				Run:  runPaneSend,
				Sub:  nil,
			},
			{
				Name: "keys",
				Args: "[--machine <machine>] <name|id> <key>...",
				Help: dict.Dict.HelpPaneKeys,
				Run:  runPaneKeys,
				Sub:  nil,
			},
			{
				Name: "close",
				Args: "[--machine <machine>] <name|id>",
				Help: dict.Dict.HelpPaneClose,
				Run:  runPaneClose,
				Sub:  nil,
			},
			{
				Name: "focus",
				Args: "[--machine <machine>] <name|id>",
				Help: dict.Dict.HelpPaneFocus,
				Run:  runPaneFocus,
				Sub:  nil,
			},
			{
				Name: "swap",
				Args: "[--machine <machine>] <name|id> --right|--down|--left|--up",
				Help: dict.Dict.HelpPaneSwap,
				Run:  runPaneSwap,
				Sub:  nil,
			},
			{
				Name: "zoom",
				Args: "[--machine <machine>] <name|id>",
				Help: dict.Dict.HelpPaneZoom,
				Run:  runPaneZoom,
				Sub:  nil,
			},
			{
				Name: "resize",
				Args: "[--machine <machine>] <name|id> --right|--down|--left|--up <n>",
				Help: dict.Dict.HelpPaneResize,
				Run:  runPaneResize,
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "tab",
		Sub: []subcommand.Command{
			{
				Name: "list",
				Args: "[--json] [--workspace <name|id>]",
				Help: dict.Dict.HelpTabList,
				Run:  runTabList,
				Sub:  nil,
			},
			{
				Name: "rename",
				Args: "<tab> <name>",
				Help: dict.Dict.HelpTabRename,
				Run:  runTabRename,
				Sub:  nil,
			},
			{
				Name: "close",
				Args: "[--force] <tab>",
				Help: dict.Dict.HelpTabClose,
				Run:  runTabClose,
				Sub:  nil,
			},
			{
				Name: "move",
				Args: "<tab> --up|--down|--workspace <name|id>",
				Help: dict.Dict.HelpTabMove,
				Run:  runTabMove,
				Sub:  nil,
			},
			{
				Name: "show",
				Args: "<tab>",
				Help: dict.Dict.HelpTabShow,
				Run:  runTabShow,
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "workspace",
		Sub: []subcommand.Command{
			{
				Name: "list",
				Args: "[--json]",
				Help: dict.Dict.HelpWorkspaceList,
				Run:  runWorkspaceList,
				Sub:  nil,
			},
			{
				Name: "new",
				Args: "<name>",
				Help: dict.Dict.HelpWorkspaceNew,
				Run:  runWorkspaceNew,
				Sub:  nil,
			},
			{
				Name: "rename",
				Args: "<workspace> <name>",
				Help: dict.Dict.HelpWorkspaceRename,
				Run:  runWorkspaceRename,
				Sub:  nil,
			},
			{
				Name: "close",
				Args: "[--force] <workspace>",
				Help: dict.Dict.HelpWorkspaceClose,
				Run:  runWorkspaceClose,
				Sub:  nil,
			},
			{
				Name: "move",
				Args: "<workspace> --up|--down",
				Help: dict.Dict.HelpWorkspaceMove,
				Run:  runWorkspaceMove,
				Sub:  nil,
			},
			{
				Name: "show",
				Args: "<workspace>",
				Help: dict.Dict.HelpWorkspaceShow,
				Run:  runWorkspaceShow,
				Sub:  nil,
			},
			{Name: "context", Args: "[--json]", Help: dict.Dict.HelpWorkspaceContext, Run: runWorkspaceContext, Sub: []subcommand.Command{
				{
					Name: "add",
					Args: "[--title <title>] <url|path>",
					Help: dict.Dict.HelpWorkspaceContextAdd,
					Run:  runWorkspaceContextAdd,
					Sub:  nil,
				},
			}},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "global-context",
		Args: "[--json]",
		Help: dict.Dict.HelpGlobalContext,
		Run:  runGlobalContext,
		Sub: []subcommand.Command{
			{
				Name: "add",
				Args: "[--title <title>] <url|path>",
				Help: dict.Dict.HelpGlobalContextAdd,
				Run:  runGlobalContextAdd,
				Sub:  nil,
			},
		},
	},
	{
		Name: "browser",
		Sub: []subcommand.Command{
			{
				Name: "new",
				Args: "[--private] [<url>]",
				Help: dict.Dict.HelpBrowserNew,
				Run:  runBrowserNew,
				Sub:  nil,
			},
			{
				Name: "url",
				Args: "<tab> <url>",
				Help: dict.Dict.HelpBrowserURL,
				Run:  runBrowserURL,
				Sub:  nil,
			},
			{
				Name: "back",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserBack,
				Run:  runBrowserSimple(dict.Dict.BrowserBackUsage, "back"),
				Sub:  nil,
			},
			{
				Name: "forward",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserForward,
				Run:  runBrowserSimple(dict.Dict.BrowserForwardUsage, "forward"),
				Sub:  nil,
			},
			{
				Name: "reload",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserReload,
				Run:  runBrowserSimple(dict.Dict.BrowserReloadUsage, "reload"),
				Sub:  nil,
			},
			{
				Name: "stop",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserStop,
				Run:  runBrowserSimple(dict.Dict.BrowserStopUsage, "stop"),
				Sub:  nil,
			},
			{
				Name: "close",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserClose,
				Run:  runBrowserSimple(dict.Dict.BrowserCloseUsage, "close"),
				Sub:  nil,
			},
			{
				Name: "rename",
				Args: "<tab> <name>",
				Help: dict.Dict.HelpBrowserRename,
				Run:  runBrowserRename,
				Sub:  nil,
			},
			{
				Name: "external",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserExternal,
				Run:  runBrowserSimple(dict.Dict.BrowserExternalUsage, "external"),
				Sub:  nil,
			},
			{
				Name: "copy-url",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserCopyURL,
				Run:  runBrowserCopyURL,
				Sub:  nil,
			},
			{
				Name: "bookmark",
				Sub: []subcommand.Command{
					{
						Name: "add",
						Args: "<tab>",
						Help: dict.Dict.HelpBrowserBookmarkAdd,
						Run:  runBrowserBookmarkAdd,
						Sub:  nil,
					},
					{
						Name: "list",
						Args: "[--json]",
						Help: dict.Dict.HelpBrowserBookmarkList,
						Run:  runBrowserBookmarkList,
						Sub:  nil,
					},
				},
				Args: "",
				Help: nil,
				Run:  nil,
			},
			{
				Name: "find",
				Args: "<tab> <text>",
				Help: dict.Dict.HelpBrowserFind,
				Run:  runBrowserFind,
				Sub:  nil,
			},
			{
				Name: "devtools",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserDevtools,
				Run:  runBrowserSimple(dict.Dict.BrowserDevtoolsUsage, "devtools"),
				Sub:  nil,
			},
			{
				Name: "login",
				Args: "<tab>",
				Help: dict.Dict.HelpBrowserLogin,
				Run:  runBrowserSimple(dict.Dict.BrowserLoginUsage, "login"),
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "machine",
		Sub: []subcommand.Command{
			{
				Name: "list",
				Args: "[--json]",
				Help: dict.Dict.HelpMachineList,
				Run:  runMachineList,
				Sub:  nil,
			},
			{
				Name: "add",
				Args: "[--name <name>] <ssh>",
				Help: dict.Dict.HelpMachineAdd,
				Run:  runMachineAdd,
				Sub:  nil,
			},
			{
				Name: "rename",
				Args: "<machine> <name>",
				Help: dict.Dict.HelpMachineRename,
				Run:  runMachineRename,
				Sub:  nil,
			},
			{
				Name: "remove",
				Args: "<machine>",
				Help: dict.Dict.HelpMachineRemove,
				Run:  runMachineRemove,
				Sub:  nil,
			},
			{
				Name: "disconnect",
				Args: "<machine>",
				Help: dict.Dict.HelpMachineDisconnect,
				Run:  runMachineDisconnect,
				Sub:  nil,
			},
			{
				Name: "reconnect",
				Args: "<machine>",
				Help: dict.Dict.HelpMachineReconnect,
				Run:  runMachineReconnect,
				Sub:  nil,
			},
			{
				Name: "terminal",
				Args: "<machine> [--start-dir <path>] [--shell <path>] [--unset-start-dir] [--unset-shell]",
				Help: dict.Dict.HelpMachineTerminal,
				Run:  runMachineTerminal,
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "sidebar",
		Sub: []subcommand.Command{
			{
				Name: "toggle",
				Help: dict.Dict.HelpSidebarToggle,
				Run:  runSidebarToggle,
				Args: "",
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "scale",
		Args: "in|out|reset",
		Help: dict.Dict.HelpScale,
		Run:  runScale,
		Sub:  nil,
	},
	{
		Name: "notice",
		Sub: []subcommand.Command{
			{
				Name: "update",
				Help: dict.Dict.HelpNoticeUpdate,
				Run:  runNoticeUpdate,
				Args: "",
				Sub:  nil,
			},
			{
				Name: "dismiss",
				Help: dict.Dict.HelpNoticeDismiss,
				Run:  runNoticeDismiss,
				Args: "",
				Sub:  nil,
			},
			{
				Name: "focus-notified",
				Help: dict.Dict.HelpNoticeFocusNotified,
				Run:  runNoticeFocusNotified,
				Args: "",
				Sub:  nil,
			},
			{
				Name: "open-download",
				Args: "<name>",
				Help: dict.Dict.HelpNoticeOpenDownload,
				Run:  runNoticeOpenDownload,
				Sub:  nil,
			},
			{
				Name: "reveal-download",
				Help: dict.Dict.HelpNoticeRevealDownload,
				Run:  runNoticeRevealDownload,
				Args: "",
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "mascot",
		Sub: []subcommand.Command{
			{
				Name: "list",
				Args: "[--json]",
				Help: dict.Dict.HelpMascotList,
				Run:  runMascotList,
				Sub:  nil,
			},
			{
				Name: "select",
				Args: "<name>",
				Help: dict.Dict.HelpMascotSelect,
				Run:  runMascotSelect,
				Sub:  nil,
			},
			{
				Name: "reload",
				Help: dict.Dict.HelpMascotReload,
				Run:  runMascotReload,
				Args: "",
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
	{
		Name: "skill",
		Sub: []subcommand.Command{
			{
				Name: "install",
				Args: "[dir]",
				Help: dict.Dict.HelpSkillInstall,
				Run:  runSkillInstall,
				Sub:  nil,
			},
		},
		Args: "",
		Help: nil,
		Run:  nil,
	},
}

// afterApps is the name of the first command after those of the Apps in the
// help.
const afterApps = "sidebar"

// withApps is commands with those of the Apps, by the name of the App.
func withApps(apps Apps) []subcommand.Command {
	at := slices.IndexFunc(commands, func(c subcommand.Command) bool { return c.Name == afterApps })
	var own []subcommand.Command
	for _, name := range slices.Sorted(maps.Keys(apps)) {
		own = append(own, apps[name].Commands...)
	}
	return slices.Insert(slices.Clone(commands), at, own...)
}

// Main runs the kisui command that os.Args names and exits with its status.
// "-v" and "--version" print the version and return. apps are the Apps of
// this kisui; only cmd/kisui knows them.
func Main(apps Apps) {
	installed = apps
	if len(os.Args) >= 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("kisui " + buildinfo.Label())
		return
	}
	setLang()
	if len(os.Args) >= 3 && os.Args[1] == "app" {
		os.Exit(runApp(os.Args[2:]))
	}
	os.Exit(dispatch(withApps(apps), "kisui", os.Args[1:], os.Stdout, os.Stderr))
}

// dispatch runs the command that args name among cmds (prefix is the words
// before them, "kisui" at the top). "-h" or "--help" writes the list of the
// commands to stdout; anything else that is not a command writes it to stderr.
// It returns the exit code.
func dispatch(cmds []subcommand.Command, prefix string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		for _, c := range cmds {
			if c.Name != args[0] {
				continue
			}
			if c.Run != nil && (len(args) < 2 || !hasCommand(c.Sub, args[1])) {
				return c.Run(args[1:])
			}
			return dispatch(c.Sub, prefix+" "+c.Name, args[1:], stdout, stderr)
		}
		if args[0] == "-h" || args[0] == "--help" {
			usage(stdout, cmds, prefix)
			return 0
		}
	}
	usage(stderr, cmds, prefix)
	return 2
}

// hasCommand reports whether one of cmds is name.
func hasCommand(cmds []subcommand.Command, name string) bool {
	for _, c := range cmds {
		if c.Name == name {
			return true
		}
	}
	return false
}

// usage writes the list of the commands under prefix, one line each.
func usage(w io.Writer, cmds []subcommand.Command, prefix string) {
	type line struct{ synopsis, help string }
	var lines []line
	var walk func(cmds []subcommand.Command, prefix string)
	walk = func(cmds []subcommand.Command, prefix string) {
		for _, c := range cmds {
			if c.Run != nil {
				s := prefix + " " + c.Name
				if c.Args != "" {
					s += " " + c.Args
				}
				lines = append(lines, line{s, c.Help(dict.Current())})
			}
			walk(c.Sub, prefix+" "+c.Name)
		}
	}
	walk(cmds, prefix)
	if prefix == "kisui" {
		lines = append(lines, line{"kisui --version", dict.Current().HelpVersion()}, line{"kisui --help", dict.Current().HelpHelp()})
	}
	width := 0
	for _, l := range lines {
		width = max(width, len(l.synopsis))
	}
	var b strings.Builder
	b.WriteString(dict.Current().KisuiUsage(prefix))
	b.WriteString("\n\n")
	for _, l := range lines {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, l.synopsis, l.help)
	}
	_, _ = io.WriteString(w, b.String())
}

// setLang sets the language of the messages from the settings, for the
// commands that need nothing else from them. A mistake in the files is not
// reported here: serve reports it, and the others work without settings.
func setLang() {
	cfg, _ := settings.Load(build.Suffix())
	dict.SetLang(cfg.UILanguage)
}

// configErrorText is err for a terminal: a *settings.Error gets a heading with
// its count.
func configErrorText(err error) string {
	if ce, ok := errors.AsType[*settings.Error](err); ok {
		return dict.Current().ConfigErrHead(len(ce.Problems)) + "\n" + ce.Error()
	}
	return err.Error()
}
