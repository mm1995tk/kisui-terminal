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
	"github.com/mm1995tk/kisui-terminal/core/i18n"
)

// command is a subcommand of kisui. A command has run, or sub: the commands
// under it ("kisui <group> <command>", such as "kisui pane split"), or both
// (run takes the arguments that do not start with the name of one of sub, as
// "kisui proxy" does). To add one, add it to commands (or to the sub of its
// group) and its line of the help to core/i18n.
type command struct {
	name string
	args string        // the arguments in the help, such as "<file|url>"
	help i18n.Sentence // its line in the help
	run  func(args []string) int
	sub  []command
}

var commands = []command{
	{
		name: "serve",
		help: i18n.Dictionary.HelpServe,
		run:  runServe,
		args: "",
		sub:  nil,
	},
	{
		name: "attach",
		help: i18n.Dictionary.HelpAttach,
		run:  runAttach,
		args: "",
		sub:  nil,
	},
	{
		name: "relay",
		help: i18n.Dictionary.HelpRelay,
		run:  runRelay,
		args: "",
		sub:  nil,
	},
	{name: "proxy", args: "[--listen <addr>] [-v]", help: i18n.Dictionary.HelpProxy, run: runProxy, sub: []command{
		{
			name: "panel",
			args: "<tab>",
			help: i18n.Dictionary.HelpProxyPanel,
			run:  runProxyPanel,
			sub:  nil,
		},
		{
			name: "close",
			args: "<tab>",
			help: i18n.Dictionary.HelpProxyClose,
			run:  runProxyClose,
			sub:  nil,
		},
		{
			name: "stop",
			args: "<tab>",
			help: i18n.Dictionary.HelpProxyStop,
			run:  runProxyStop,
			sub:  nil,
		},
		{
			name: "hold",
			args: "[--off] <tab>",
			help: i18n.Dictionary.HelpProxyHold,
			run:  runProxyHold,
			sub:  nil,
		},
	}},
	{
		name: "open",
		args: "<file|url>",
		help: i18n.Dictionary.HelpOpen,
		run:  runOpen,
		sub:  nil,
	},
	{
		name: "update",
		help: i18n.Dictionary.HelpUpdate,
		run:  runUpdate,
		args: "",
		sub:  nil,
	},
	{
		name: "notify",
		args: "<text>",
		help: i18n.Dictionary.HelpNotify,
		run:  runNotify,
		sub:  nil,
	},
	{
		name: "arecord",
		args: "[-f S16_LE -r 16000 -c 1 -t raw] [-|<file>]",
		help: i18n.Dictionary.HelpArecord,
		run:  runArecord,
		sub:  nil,
	},
	{
		name: "clipboard",
		sub: []command{
			{
				name: "copy",
				help: i18n.Dictionary.HelpClipboardCopy,
				run:  runClipboardCopy,
				args: "",
				sub:  nil,
			},
			{
				name: "paste",
				help: i18n.Dictionary.HelpClipboardPaste,
				run:  runClipboardPaste,
				args: "",
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json]",
				help: i18n.Dictionary.HelpClipboardHistory,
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
				help: i18n.Dictionary.HelpPaneSplit,
				run:  runPaneSplit,
				sub:  nil,
			},
			{
				name: "title",
				args: "<name>",
				help: i18n.Dictionary.HelpPaneTitle,
				run:  runPaneTitle,
				sub:  nil,
			},
			{
				name: "read",
				args: "[--machine <machine>] <name|id> [--lines <n>]",
				help: i18n.Dictionary.HelpPaneRead,
				run:  runPaneRead,
				sub:  nil,
			},
			{
				name: "list",
				args: "[--json] [--machine <machine>]",
				help: i18n.Dictionary.HelpPaneList,
				run:  runPaneList,
				sub:  nil,
			},
			{
				name: "open",
				args: "--workspace <name> [--new] --name <name> [--cwd <folder>] [--machine <machine>] [-- command ...]",
				help: i18n.Dictionary.HelpPaneOpen,
				run:  runPaneOpen,
				sub:  nil,
			},
			{
				name: "send",
				args: "[--machine <machine>] <name|id> <text>",
				help: i18n.Dictionary.HelpPaneSend,
				run:  runPaneSend,
				sub:  nil,
			},
			{
				name: "keys",
				args: "[--machine <machine>] <name|id> <key>...",
				help: i18n.Dictionary.HelpPaneKeys,
				run:  runPaneKeys,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--machine <machine>] <name|id>",
				help: i18n.Dictionary.HelpPaneClose,
				run:  runPaneClose,
				sub:  nil,
			},
			{
				name: "focus",
				args: "[--machine <machine>] <name|id>",
				help: i18n.Dictionary.HelpPaneFocus,
				run:  runPaneFocus,
				sub:  nil,
			},
			{
				name: "swap",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up",
				help: i18n.Dictionary.HelpPaneSwap,
				run:  runPaneSwap,
				sub:  nil,
			},
			{
				name: "zoom",
				args: "[--machine <machine>] <name|id>",
				help: i18n.Dictionary.HelpPaneZoom,
				run:  runPaneZoom,
				sub:  nil,
			},
			{
				name: "resize",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up <n>",
				help: i18n.Dictionary.HelpPaneResize,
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
				help: i18n.Dictionary.HelpTabList,
				run:  runTabList,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: i18n.Dictionary.HelpTabRename,
				run:  runTabRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <tab>",
				help: i18n.Dictionary.HelpTabClose,
				run:  runTabClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<tab> --up|--down|--workspace <name|id>",
				help: i18n.Dictionary.HelpTabMove,
				run:  runTabMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<tab>",
				help: i18n.Dictionary.HelpTabShow,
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
				help: i18n.Dictionary.HelpWorkspaceList,
				run:  runWorkspaceList,
				sub:  nil,
			},
			{
				name: "new",
				args: "<name>",
				help: i18n.Dictionary.HelpWorkspaceNew,
				run:  runWorkspaceNew,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<workspace> <name>",
				help: i18n.Dictionary.HelpWorkspaceRename,
				run:  runWorkspaceRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <workspace>",
				help: i18n.Dictionary.HelpWorkspaceClose,
				run:  runWorkspaceClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<workspace> --up|--down",
				help: i18n.Dictionary.HelpWorkspaceMove,
				run:  runWorkspaceMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<workspace>",
				help: i18n.Dictionary.HelpWorkspaceShow,
				run:  runWorkspaceShow,
				sub:  nil,
			},
			{name: "context", args: "[--json]", help: i18n.Dictionary.HelpWorkspaceContext, run: runWorkspaceContext, sub: []command{
				{
					name: "add",
					args: "[--title <title>] <url|path>",
					help: i18n.Dictionary.HelpWorkspaceContextAdd,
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
		name: "browser",
		sub: []command{
			{
				name: "new",
				args: "[--private] [<url>]",
				help: i18n.Dictionary.HelpBrowserNew,
				run:  runBrowserNew,
				sub:  nil,
			},
			{
				name: "url",
				args: "<tab> <url>",
				help: i18n.Dictionary.HelpBrowserURL,
				run:  runBrowserURL,
				sub:  nil,
			},
			{
				name: "back",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserBack,
				run:  runBrowserSimple(i18n.Dictionary.BrowserBackUsage, "back"),
				sub:  nil,
			},
			{
				name: "forward",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserForward,
				run:  runBrowserSimple(i18n.Dictionary.BrowserForwardUsage, "forward"),
				sub:  nil,
			},
			{
				name: "reload",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserReload,
				run:  runBrowserSimple(i18n.Dictionary.BrowserReloadUsage, "reload"),
				sub:  nil,
			},
			{
				name: "stop",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserStop,
				run:  runBrowserSimple(i18n.Dictionary.BrowserStopUsage, "stop"),
				sub:  nil,
			},
			{
				name: "close",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserClose,
				run:  runBrowserSimple(i18n.Dictionary.BrowserCloseUsage, "close"),
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: i18n.Dictionary.HelpBrowserRename,
				run:  runBrowserRename,
				sub:  nil,
			},
			{
				name: "external",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserExternal,
				run:  runBrowserSimple(i18n.Dictionary.BrowserExternalUsage, "external"),
				sub:  nil,
			},
			{
				name: "copy-url",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserCopyURL,
				run:  runBrowserCopyURL,
				sub:  nil,
			},
			{
				name: "bookmark",
				sub: []command{
					{
						name: "add",
						args: "<tab>",
						help: i18n.Dictionary.HelpBrowserBookmarkAdd,
						run:  runBrowserBookmarkAdd,
						sub:  nil,
					},
					{
						name: "list",
						args: "[--json]",
						help: i18n.Dictionary.HelpBrowserBookmarkList,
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
				help: i18n.Dictionary.HelpBrowserFind,
				run:  runBrowserFind,
				sub:  nil,
			},
			{
				name: "devtools",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserDevtools,
				run:  runBrowserSimple(i18n.Dictionary.BrowserDevtoolsUsage, "devtools"),
				sub:  nil,
			},
			{
				name: "login",
				args: "<tab>",
				help: i18n.Dictionary.HelpBrowserLogin,
				run:  runBrowserSimple(i18n.Dictionary.BrowserLoginUsage, "login"),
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
				help: i18n.Dictionary.HelpMachineList,
				run:  runMachineList,
				sub:  nil,
			},
			{
				name: "add",
				args: "[--name <name>] <ssh>",
				help: i18n.Dictionary.HelpMachineAdd,
				run:  runMachineAdd,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<machine> <name>",
				help: i18n.Dictionary.HelpMachineRename,
				run:  runMachineRename,
				sub:  nil,
			},
			{
				name: "remove",
				args: "<machine>",
				help: i18n.Dictionary.HelpMachineRemove,
				run:  runMachineRemove,
				sub:  nil,
			},
			{
				name: "disconnect",
				args: "<machine>",
				help: i18n.Dictionary.HelpMachineDisconnect,
				run:  runMachineDisconnect,
				sub:  nil,
			},
			{
				name: "reconnect",
				args: "<machine>",
				help: i18n.Dictionary.HelpMachineReconnect,
				run:  runMachineReconnect,
				sub:  nil,
			},
			{
				name: "terminal",
				args: "<machine> [--start-dir <path>] [--shell <path>] [--unset-start-dir] [--unset-shell]",
				help: i18n.Dictionary.HelpMachineTerminal,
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
				help: i18n.Dictionary.HelpDBConnections,
				run:  runDBConnections,
				sub:  nil,
			},
			{
				name: "schema",
				args: "[--variant <variant>] [--json] <connection> [<table>]",
				help: i18n.Dictionary.HelpDBSchema,
				run:  runDBSchema,
				sub:  nil,
			},
			{
				name: "query",
				args: "[--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->",
				help: i18n.Dictionary.HelpDBQuery,
				run:  runDBQuery,
				sub:  nil,
			},
			{
				name: "propose",
				args: "[--variant <variant>] <connection> <sql|->",
				help: i18n.Dictionary.HelpDBPropose,
				run:  runDBPropose,
				sub:  nil,
			},
			{
				name: "open",
				args: "[--variant <variant>] [--workspace <name|id>] <connection>",
				help: i18n.Dictionary.HelpDBOpen,
				run:  runDBOpen,
				sub:  nil,
			},
			{
				name: "refresh",
				args: "<tab>",
				help: i18n.Dictionary.HelpDBRefresh,
				run:  runDBRefresh,
				sub:  nil,
			},
			{
				name: "export",
				args: "<tab> --format csv|tsv|json [--out <file>]",
				help: i18n.Dictionary.HelpDBExport,
				run:  runDBExport,
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json] <tab>",
				help: i18n.Dictionary.HelpDBHistory,
				run:  runDBHistory,
				sub:  nil,
			},
			{
				name: "page",
				args: "<tab> --next|--prev",
				help: i18n.Dictionary.HelpDBPage,
				run:  runDBPage,
				sub:  nil,
			},
			{
				name: "view",
				args: "<tab> data|structure",
				help: i18n.Dictionary.HelpDBView,
				run:  runDBView,
				sub:  nil,
			},
			{
				name: "result",
				args: "<tab> --next|--prev|--close",
				help: i18n.Dictionary.HelpDBResult,
				run:  runDBResult,
				sub:  nil,
			},
			{
				name: "elevate-end",
				args: "<tab>",
				help: i18n.Dictionary.HelpDBElevateEnd,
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
				help: i18n.Dictionary.HelpSidebarToggle,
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
		help: i18n.Dictionary.HelpScale,
		run:  runScale,
		sub:  nil,
	},
	{
		name: "notice",
		sub: []command{
			{
				name: "update",
				help: i18n.Dictionary.HelpNoticeUpdate,
				run:  runNoticeUpdate,
				args: "",
				sub:  nil,
			},
			{
				name: "dismiss",
				help: i18n.Dictionary.HelpNoticeDismiss,
				run:  runNoticeDismiss,
				args: "",
				sub:  nil,
			},
			{
				name: "focus-notified",
				help: i18n.Dictionary.HelpNoticeFocusNotified,
				run:  runNoticeFocusNotified,
				args: "",
				sub:  nil,
			},
			{
				name: "open-download",
				args: "<name>",
				help: i18n.Dictionary.HelpNoticeOpenDownload,
				run:  runNoticeOpenDownload,
				sub:  nil,
			},
			{
				name: "reveal-download",
				help: i18n.Dictionary.HelpNoticeRevealDownload,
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
				help: i18n.Dictionary.HelpMascotList,
				run:  runMascotList,
				sub:  nil,
			},
			{
				name: "select",
				args: "<name>",
				help: i18n.Dictionary.HelpMascotSelect,
				run:  runMascotSelect,
				sub:  nil,
			},
			{
				name: "reload",
				help: i18n.Dictionary.HelpMascotReload,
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
				help: i18n.Dictionary.HelpSkillInstall,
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
// "-v" and "--version" print the version and return.
func Main() {
	if len(os.Args) >= 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("kisui " + buildinfo.Label())
		return
	}
	setLang()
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
				lines = append(lines, line{s, c.help(i18n.Current())})
			}
			walk(c.sub, prefix+" "+c.name)
		}
	}
	walk(cmds, prefix)
	if prefix == "kisui" {
		lines = append(lines, line{"kisui --version", i18n.Current().HelpVersion()}, line{"kisui --help", i18n.Current().HelpHelp()})
	}
	width := 0
	for _, l := range lines {
		width = max(width, len(l.synopsis))
	}
	var b strings.Builder
	b.WriteString(i18n.Current().KisuiUsage(prefix))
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
	i18n.SetLang(cfg.UILanguage)
}

// configErrorText is err for a terminal: a *config.Error gets a heading with
// its count.
func configErrorText(err error) string {
	if ce, ok := errors.AsType[*config.Error](err); ok {
		return i18n.Current().ConfigErrHead(len(ce.Problems)) + "\n" + ce.Error()
	}
	return err.Error()
}
