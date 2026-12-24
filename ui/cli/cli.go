// Package cli is the commands of kisui, the server of kisui-terminal (cmd/kisui is its main): "kisui serve" is the headless
// server the GUI talks to, "kisui attach" the bridge to it, and "kisui relay"
// relays the GUI's connections to the localhost ports of a remote machine.
// "kisui proxy" runs the recording proxy by itself. The
// other commands run in a pane: "kisui open" asks the "kisui serve" of the pane for
// something (core/panecmd), "kisui tab", "kisui workspace", "kisui machine" and "kisui browser" ask the window through it
// (window.go), and "kisui notify" and "kisui clipboard" talk to the terminal
// of the pane (ui/internal/kittyterm).
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mm1995tk/kisui-terminal/core/buildinfo"
	"github.com/mm1995tk/kisui-terminal/core/config"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// command is a subcommand of kisui. A command has run, or sub: the commands
// under it ("kisui <group> <command>", such as "kisui pane split"), or both
// (run takes the arguments that do not start with the name of one of sub, as
// "kisui proxy" does). To add one, add it to commands (or to the sub of its
// group) and its line of the help to dict.
type command struct {
	name string
	args string        // the arguments in the help, such as "<file|url>"
	help dict.Sentence // its line in the help
	run  func(args []string) int
	sub  []command
}

var commands = []command{
	{
		name: "serve",
		help: dict.Dict.HelpServe,
		run:  runServe,
		args: "",
		sub:  nil,
	},
	{
		name: "attach",
		help: dict.Dict.HelpAttach,
		run:  runAttach,
		args: "",
		sub:  nil,
	},
	{
		name: "relay",
		help: dict.Dict.HelpRelay,
		run:  runRelay,
		args: "",
		sub:  nil,
	},
	{name: "proxy", args: "[--listen <addr>] [-v]", help: dict.Dict.HelpProxy, run: runProxy, sub: []command{
		{
			name: "panel",
			args: "<tab>",
			help: dict.Dict.HelpProxyPanel,
			run:  runProxyPanel,
			sub:  nil,
		},
		{
			name: "close",
			args: "<tab>",
			help: dict.Dict.HelpProxyClose,
			run:  runProxyClose,
			sub:  nil,
		},
		{
			name: "stop",
			args: "<tab>",
			help: dict.Dict.HelpProxyStop,
			run:  runProxyStop,
			sub:  nil,
		},
		{
			name: "hold",
			args: "[--off] <tab>",
			help: dict.Dict.HelpProxyHold,
			run:  runProxyHold,
			sub:  nil,
		},
	}},
	{
		name: "open",
		args: "<file|url>",
		help: dict.Dict.HelpOpen,
		run:  runOpen,
		sub:  nil,
	},
	{
		name: "update",
		help: dict.Dict.HelpUpdate,
		run:  runUpdate,
		args: "",
		sub:  nil,
	},
	{
		name: "notify",
		args: "<text>",
		help: dict.Dict.HelpNotify,
		run:  runNotify,
		sub:  nil,
	},
	{
		name: "arecord",
		args: "[-f S16_LE -r 16000 -c 1 -t raw] [-|<file>]",
		help: dict.Dict.HelpArecord,
		run:  runArecord,
		sub:  nil,
	},
	{
		name: "clipboard",
		sub: []command{
			{
				name: "copy",
				help: dict.Dict.HelpClipboardCopy,
				run:  runClipboardCopy,
				args: "",
				sub:  nil,
			},
			{
				name: "paste",
				help: dict.Dict.HelpClipboardPaste,
				run:  runClipboardPaste,
				args: "",
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json]",
				help: dict.Dict.HelpClipboardHistory,
				run:  runClipboardHistory,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "pane",
		sub: []command{
			{
				name: "split",
				args: "--right|--down|--left|--up [--name <name>] [command ...]",
				help: dict.Dict.HelpPaneSplit,
				run:  runPaneSplit,
				sub:  nil,
			},
			{
				name: "title",
				args: "<name>",
				help: dict.Dict.HelpPaneTitle,
				run:  runPaneTitle,
				sub:  nil,
			},
			{
				name: "read",
				args: "[--machine <machine>] <name|id> [--lines <n>]",
				help: dict.Dict.HelpPaneRead,
				run:  runPaneRead,
				sub:  nil,
			},
			{
				name: "list",
				args: "[--json] [--machine <machine>]",
				help: dict.Dict.HelpPaneList,
				run:  runPaneList,
				sub:  nil,
			},
			{
				name: "open",
				args: "--workspace <name> [--new] --name <name> [--cwd <folder>] [--machine <machine>] [-- command ...]",
				help: dict.Dict.HelpPaneOpen,
				run:  runPaneOpen,
				sub:  nil,
			},
			{
				name: "send",
				args: "[--machine <machine>] <name|id> <text>",
				help: dict.Dict.HelpPaneSend,
				run:  runPaneSend,
				sub:  nil,
			},
			{
				name: "keys",
				args: "[--machine <machine>] <name|id> <key>...",
				help: dict.Dict.HelpPaneKeys,
				run:  runPaneKeys,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--machine <machine>] <name|id>",
				help: dict.Dict.HelpPaneClose,
				run:  runPaneClose,
				sub:  nil,
			},
			{
				name: "focus",
				args: "[--machine <machine>] <name|id>",
				help: dict.Dict.HelpPaneFocus,
				run:  runPaneFocus,
				sub:  nil,
			},
			{
				name: "swap",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up",
				help: dict.Dict.HelpPaneSwap,
				run:  runPaneSwap,
				sub:  nil,
			},
			{
				name: "zoom",
				args: "[--machine <machine>] <name|id>",
				help: dict.Dict.HelpPaneZoom,
				run:  runPaneZoom,
				sub:  nil,
			},
			{
				name: "resize",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up <n>",
				help: dict.Dict.HelpPaneResize,
				run:  runPaneResize,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "tab",
		sub: []command{
			{
				name: "list",
				args: "[--json] [--workspace <name|id>]",
				help: dict.Dict.HelpTabList,
				run:  runTabList,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: dict.Dict.HelpTabRename,
				run:  runTabRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <tab>",
				help: dict.Dict.HelpTabClose,
				run:  runTabClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<tab> --up|--down|--workspace <name|id>",
				help: dict.Dict.HelpTabMove,
				run:  runTabMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<tab>",
				help: dict.Dict.HelpTabShow,
				run:  runTabShow,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "workspace",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: dict.Dict.HelpWorkspaceList,
				run:  runWorkspaceList,
				sub:  nil,
			},
			{
				name: "new",
				args: "<name>",
				help: dict.Dict.HelpWorkspaceNew,
				run:  runWorkspaceNew,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<workspace> <name>",
				help: dict.Dict.HelpWorkspaceRename,
				run:  runWorkspaceRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <workspace>",
				help: dict.Dict.HelpWorkspaceClose,
				run:  runWorkspaceClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<workspace> --up|--down",
				help: dict.Dict.HelpWorkspaceMove,
				run:  runWorkspaceMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<workspace>",
				help: dict.Dict.HelpWorkspaceShow,
				run:  runWorkspaceShow,
				sub:  nil,
			},
			{name: "context", args: "[--json]", help: dict.Dict.HelpWorkspaceContext, run: runWorkspaceContext, sub: []command{
				{
					name: "add",
					args: "[--title <title>] <url|path>",
					help: dict.Dict.HelpWorkspaceContextAdd,
					run:  runWorkspaceContextAdd,
					sub:  nil,
				},
			}},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "global-context",
		args: "[--json]",
		help: dict.Dict.HelpGlobalContext,
		run:  runGlobalContext,
		sub: []command{
			{
				name: "add",
				args: "[--title <title>] <url|path>",
				help: dict.Dict.HelpGlobalContextAdd,
				run:  runGlobalContextAdd,
				sub:  nil,
			},
		},
	},
	{
		name: "browser",
		sub: []command{
			{
				name: "new",
				args: "[--private] [<url>]",
				help: dict.Dict.HelpBrowserNew,
				run:  runBrowserNew,
				sub:  nil,
			},
			{
				name: "url",
				args: "<tab> <url>",
				help: dict.Dict.HelpBrowserURL,
				run:  runBrowserURL,
				sub:  nil,
			},
			{
				name: "back",
				args: "<tab>",
				help: dict.Dict.HelpBrowserBack,
				run:  runBrowserSimple(dict.Dict.BrowserBackUsage, "back"),
				sub:  nil,
			},
			{
				name: "forward",
				args: "<tab>",
				help: dict.Dict.HelpBrowserForward,
				run:  runBrowserSimple(dict.Dict.BrowserForwardUsage, "forward"),
				sub:  nil,
			},
			{
				name: "reload",
				args: "<tab>",
				help: dict.Dict.HelpBrowserReload,
				run:  runBrowserSimple(dict.Dict.BrowserReloadUsage, "reload"),
				sub:  nil,
			},
			{
				name: "stop",
				args: "<tab>",
				help: dict.Dict.HelpBrowserStop,
				run:  runBrowserSimple(dict.Dict.BrowserStopUsage, "stop"),
				sub:  nil,
			},
			{
				name: "close",
				args: "<tab>",
				help: dict.Dict.HelpBrowserClose,
				run:  runBrowserSimple(dict.Dict.BrowserCloseUsage, "close"),
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: dict.Dict.HelpBrowserRename,
				run:  runBrowserRename,
				sub:  nil,
			},
			{
				name: "external",
				args: "<tab>",
				help: dict.Dict.HelpBrowserExternal,
				run:  runBrowserSimple(dict.Dict.BrowserExternalUsage, "external"),
				sub:  nil,
			},
			{
				name: "copy-url",
				args: "<tab>",
				help: dict.Dict.HelpBrowserCopyURL,
				run:  runBrowserCopyURL,
				sub:  nil,
			},
			{
				name: "bookmark",
				sub: []command{
					{
						name: "add",
						args: "<tab>",
						help: dict.Dict.HelpBrowserBookmarkAdd,
						run:  runBrowserBookmarkAdd,
						sub:  nil,
					},
					{
						name: "list",
						args: "[--json]",
						help: dict.Dict.HelpBrowserBookmarkList,
						run:  runBrowserBookmarkList,
						sub:  nil,
					},
				},
				args: "",
				help: nil,
				run:  nil,
			},
			{
				name: "find",
				args: "<tab> <text>",
				help: dict.Dict.HelpBrowserFind,
				run:  runBrowserFind,
				sub:  nil,
			},
			{
				name: "devtools",
				args: "<tab>",
				help: dict.Dict.HelpBrowserDevtools,
				run:  runBrowserSimple(dict.Dict.BrowserDevtoolsUsage, "devtools"),
				sub:  nil,
			},
			{
				name: "login",
				args: "<tab>",
				help: dict.Dict.HelpBrowserLogin,
				run:  runBrowserSimple(dict.Dict.BrowserLoginUsage, "login"),
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "machine",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: dict.Dict.HelpMachineList,
				run:  runMachineList,
				sub:  nil,
			},
			{
				name: "add",
				args: "[--name <name>] <ssh>",
				help: dict.Dict.HelpMachineAdd,
				run:  runMachineAdd,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<machine> <name>",
				help: dict.Dict.HelpMachineRename,
				run:  runMachineRename,
				sub:  nil,
			},
			{
				name: "remove",
				args: "<machine>",
				help: dict.Dict.HelpMachineRemove,
				run:  runMachineRemove,
				sub:  nil,
			},
			{
				name: "disconnect",
				args: "<machine>",
				help: dict.Dict.HelpMachineDisconnect,
				run:  runMachineDisconnect,
				sub:  nil,
			},
			{
				name: "reconnect",
				args: "<machine>",
				help: dict.Dict.HelpMachineReconnect,
				run:  runMachineReconnect,
				sub:  nil,
			},
			{
				name: "terminal",
				args: "<machine> [--start-dir <path>] [--shell <path>] [--unset-start-dir] [--unset-shell]",
				help: dict.Dict.HelpMachineTerminal,
				run:  runMachineTerminal,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "db",
		sub: []command{
			{
				name: "connections",
				args: "[--json]",
				help: dict.Dict.HelpDBConnections,
				run:  runDBConnections,
				sub:  nil,
			},
			{
				name: "schema",
				args: "[--variant <variant>] [--json] <connection> [<table>]",
				help: dict.Dict.HelpDBSchema,
				run:  runDBSchema,
				sub:  nil,
			},
			{
				name: "query",
				args: "[--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->",
				help: dict.Dict.HelpDBQuery,
				run:  runDBQuery,
				sub:  nil,
			},
			{
				name: "propose",
				args: "[--variant <variant>] <connection> <sql|->",
				help: dict.Dict.HelpDBPropose,
				run:  runDBPropose,
				sub:  nil,
			},
			{
				name: "open",
				args: "[--variant <variant>] [--workspace <name|id>] <connection>",
				help: dict.Dict.HelpDBOpen,
				run:  runDBOpen,
				sub:  nil,
			},
			{
				name: "refresh",
				args: "<tab>",
				help: dict.Dict.HelpDBRefresh,
				run:  runDBRefresh,
				sub:  nil,
			},
			{
				name: "export",
				args: "<tab> --format csv|tsv|json [--out <file>]",
				help: dict.Dict.HelpDBExport,
				run:  runDBExport,
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json] <tab>",
				help: dict.Dict.HelpDBHistory,
				run:  runDBHistory,
				sub:  nil,
			},
			{
				name: "page",
				args: "<tab> --next|--prev",
				help: dict.Dict.HelpDBPage,
				run:  runDBPage,
				sub:  nil,
			},
			{
				name: "view",
				args: "<tab> data|structure",
				help: dict.Dict.HelpDBView,
				run:  runDBView,
				sub:  nil,
			},
			{
				name: "result",
				args: "<tab> --next|--prev|--close",
				help: dict.Dict.HelpDBResult,
				run:  runDBResult,
				sub:  nil,
			},
			{
				name: "elevate-end",
				args: "<tab>",
				help: dict.Dict.HelpDBElevateEnd,
				run:  runDBElevateEnd,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "sidebar",
		sub: []command{
			{
				name: "toggle",
				help: dict.Dict.HelpSidebarToggle,
				run:  runSidebarToggle,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "scale",
		args: "in|out|reset",
		help: dict.Dict.HelpScale,
		run:  runScale,
		sub:  nil,
	},
	{
		name: "notice",
		sub: []command{
			{
				name: "update",
				help: dict.Dict.HelpNoticeUpdate,
				run:  runNoticeUpdate,
				args: "",
				sub:  nil,
			},
			{
				name: "dismiss",
				help: dict.Dict.HelpNoticeDismiss,
				run:  runNoticeDismiss,
				args: "",
				sub:  nil,
			},
			{
				name: "focus-notified",
				help: dict.Dict.HelpNoticeFocusNotified,
				run:  runNoticeFocusNotified,
				args: "",
				sub:  nil,
			},
			{
				name: "open-download",
				args: "<name>",
				help: dict.Dict.HelpNoticeOpenDownload,
				run:  runNoticeOpenDownload,
				sub:  nil,
			},
			{
				name: "reveal-download",
				help: dict.Dict.HelpNoticeRevealDownload,
				run:  runNoticeRevealDownload,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "mascot",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: dict.Dict.HelpMascotList,
				run:  runMascotList,
				sub:  nil,
			},
			{
				name: "select",
				args: "<name>",
				help: dict.Dict.HelpMascotSelect,
				run:  runMascotSelect,
				sub:  nil,
			},
			{
				name: "reload",
				help: dict.Dict.HelpMascotReload,
				run:  runMascotReload,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
	{
		name: "skill",
		sub: []command{
			{
				name: "install",
				args: "[dir]",
				help: dict.Dict.HelpSkillInstall,
				run:  runSkillInstall,
				sub:  nil,
			},
		},
		args: "",
		help: nil,
		run:  nil,
	},
}

// Main runs the kisui command that os.Args names and exits with its status.
// "-v" and "--version" print the version and return. apps are the apps that
// kisui can run in a pane; only cmd/kisui knows them.
func Main(apps Apps) {
	installed = apps
	if len(os.Args) >= 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("kisui " + buildinfo.Label())
		return
	}
	setLang()
	if len(os.Args) >= 3 && os.Args[1] == "app" {
		os.Exit(runApp(os.Args[2], os.Args[3:]))
	}
	os.Exit(dispatch(commands, "kisui", os.Args[1:], os.Stdout, os.Stderr))
}

// dispatch runs the command that args name among cmds (prefix is the words
// before them, "kisui" at the top). "-h" or "--help" writes the list of the
// commands to stdout; anything else that is not a command writes it to stderr.
// It returns the exit code.
func dispatch(cmds []command, prefix string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		for _, c := range cmds {
			if c.name != args[0] {
				continue
			}
			if c.run != nil && (len(args) < 2 || !hasCommand(c.sub, args[1])) {
				return c.run(args[1:])
			}
			return dispatch(c.sub, prefix+" "+c.name, args[1:], stdout, stderr)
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
func hasCommand(cmds []command, name string) bool {
	for _, c := range cmds {
		if c.name == name {
			return true
		}
	}
	return false
}

// usage writes the list of the commands under prefix, one line each.
func usage(w io.Writer, cmds []command, prefix string) {
	type line struct{ synopsis, help string }
	var lines []line
	var walk func(cmds []command, prefix string)
	walk = func(cmds []command, prefix string) {
		for _, c := range cmds {
			if c.run != nil {
				s := prefix + " " + c.name
				if c.args != "" {
					s += " " + c.args
				}
				lines = append(lines, line{s, c.help(dict.Current())})
			}
			walk(c.sub, prefix+" "+c.name)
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
	cfg, _ := config.Load(buildinfo.Suffix())
	dict.SetLang(cfg.UILanguage)
}

// configErrorText is err for a terminal: a *config.Error gets a heading with
// its count.
func configErrorText(err error) string {
	if ce, ok := errors.AsType[*config.Error](err); ok {
		return dict.Current().ConfigErrHead(len(ce.Problems)) + "\n" + ce.Error()
	}
	return err.Error()
}
