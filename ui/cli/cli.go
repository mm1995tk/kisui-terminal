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
	args string // the arguments in the help, such as "<file|url>"
	help string // the i18n key of its line in the help
	run  func(args []string) int
	sub  []command
}

var commands = []command{
	{
		name: "serve",
		help: "help.serve",
		run:  runServe,
		args: "",
		sub:  nil,
	},
	{
		name: "attach",
		help: "help.attach",
		run:  runAttach,
		args: "",
		sub:  nil,
	},
	{
		name: "relay",
		help: "help.relay",
		run:  runRelay,
		args: "",
		sub:  nil,
	},
	{name: "proxy", args: "[--listen <addr>] [-v]", help: "help.proxy", run: runProxy, sub: []command{
		{
			name: "panel",
			args: "<tab>",
			help: "help.proxy.panel",
			run:  runProxyPanel,
			sub:  nil,
		},
		{
			name: "close",
			args: "<tab>",
			help: "help.proxy.close",
			run:  runProxyClose,
			sub:  nil,
		},
		{
			name: "stop",
			args: "<tab>",
			help: "help.proxy.stop",
			run:  runProxyStop,
			sub:  nil,
		},
		{
			name: "hold",
			args: "[--off] <tab>",
			help: "help.proxy.hold",
			run:  runProxyHold,
			sub:  nil,
		},
	}},
	{
		name: "open",
		args: "<file|url>",
		help: "help.open",
		run:  runOpen,
		sub:  nil,
	},
	{
		name: "update",
		help: "help.update",
		run:  runUpdate,
		args: "",
		sub:  nil,
	},
	{
		name: "notify",
		args: "<text>",
		help: "help.notify",
		run:  runNotify,
		sub:  nil,
	},
	{
		name: "arecord",
		args: "[-f S16_LE -r 16000 -c 1 -t raw] [-|<file>]",
		help: "help.arecord",
		run:  runArecord,
		sub:  nil,
	},
	{
		name: "clipboard",
		sub: []command{
			{
				name: "copy",
				help: "help.clipboard.copy",
				run:  runClipboardCopy,
				args: "",
				sub:  nil,
			},
			{
				name: "paste",
				help: "help.clipboard.paste",
				run:  runClipboardPaste,
				args: "",
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json]",
				help: "help.clipboard.history",
				run:  runClipboardHistory,
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "pane",
		sub: []command{
			{
				name: "split",
				args: "--right|--down|--left|--up [--name <name>] [command ...]",
				help: "help.pane.split",
				run:  runPaneSplit,
				sub:  nil,
			},
			{
				name: "title",
				args: "<name>",
				help: "help.pane.title",
				run:  runPaneTitle,
				sub:  nil,
			},
			{
				name: "read",
				args: "[--machine <machine>] <name|id> [--lines <n>]",
				help: "help.pane.read",
				run:  runPaneRead,
				sub:  nil,
			},
			{
				name: "list",
				args: "[--json] [--machine <machine>]",
				help: "help.pane.list",
				run:  runPaneList,
				sub:  nil,
			},
			{
				name: "open",
				args: "--workspace <name> [--new] --name <name> [--cwd <folder>] [--machine <machine>] [-- command ...]",
				help: "help.pane.open",
				run:  runPaneOpen,
				sub:  nil,
			},
			{
				name: "send",
				args: "[--machine <machine>] <name|id> <text>",
				help: "help.pane.send",
				run:  runPaneSend,
				sub:  nil,
			},
			{
				name: "keys",
				args: "[--machine <machine>] <name|id> <key>...",
				help: "help.pane.keys",
				run:  runPaneKeys,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--machine <machine>] <name|id>",
				help: "help.pane.close",
				run:  runPaneClose,
				sub:  nil,
			},
			{
				name: "focus",
				args: "[--machine <machine>] <name|id>",
				help: "help.pane.focus",
				run:  runPaneFocus,
				sub:  nil,
			},
			{
				name: "swap",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up",
				help: "help.pane.swap",
				run:  runPaneSwap,
				sub:  nil,
			},
			{
				name: "zoom",
				args: "[--machine <machine>] <name|id>",
				help: "help.pane.zoom",
				run:  runPaneZoom,
				sub:  nil,
			},
			{
				name: "resize",
				args: "[--machine <machine>] <name|id> --right|--down|--left|--up <n>",
				help: "help.pane.resize",
				run:  runPaneResize,
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "tab",
		sub: []command{
			{
				name: "list",
				args: "[--json] [--workspace <name|id>]",
				help: "help.tab.list",
				run:  runTabList,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: "help.tab.rename",
				run:  runTabRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <tab>",
				help: "help.tab.close",
				run:  runTabClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<tab> --up|--down|--workspace <name|id>",
				help: "help.tab.move",
				run:  runTabMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<tab>",
				help: "help.tab.show",
				run:  runTabShow,
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "workspace",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: "help.workspace.list",
				run:  runWorkspaceList,
				sub:  nil,
			},
			{
				name: "new",
				args: "<name>",
				help: "help.workspace.new",
				run:  runWorkspaceNew,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<workspace> <name>",
				help: "help.workspace.rename",
				run:  runWorkspaceRename,
				sub:  nil,
			},
			{
				name: "close",
				args: "[--force] <workspace>",
				help: "help.workspace.close",
				run:  runWorkspaceClose,
				sub:  nil,
			},
			{
				name: "move",
				args: "<workspace> --up|--down",
				help: "help.workspace.move",
				run:  runWorkspaceMove,
				sub:  nil,
			},
			{
				name: "show",
				args: "<workspace>",
				help: "help.workspace.show",
				run:  runWorkspaceShow,
				sub:  nil,
			},
			{name: "context", args: "[--json]", help: "help.workspace.context", run: runWorkspaceContext, sub: []command{
				{
					name: "add",
					args: "[--title <title>] <url|path>",
					help: "help.workspace.context.add",
					run:  runWorkspaceContextAdd,
					sub:  nil,
				},
			}},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "browser",
		sub: []command{
			{
				name: "new",
				args: "[--private] [<url>]",
				help: "help.browser.new",
				run:  runBrowserNew,
				sub:  nil,
			},
			{
				name: "url",
				args: "<tab> <url>",
				help: "help.browser.url",
				run:  runBrowserURL,
				sub:  nil,
			},
			{
				name: "back",
				args: "<tab>",
				help: "help.browser.back",
				run:  runBrowserSimple("back"),
				sub:  nil,
			},
			{
				name: "forward",
				args: "<tab>",
				help: "help.browser.forward",
				run:  runBrowserSimple("forward"),
				sub:  nil,
			},
			{
				name: "reload",
				args: "<tab>",
				help: "help.browser.reload",
				run:  runBrowserSimple("reload"),
				sub:  nil,
			},
			{
				name: "stop",
				args: "<tab>",
				help: "help.browser.stop",
				run:  runBrowserSimple("stop"),
				sub:  nil,
			},
			{
				name: "close",
				args: "<tab>",
				help: "help.browser.close",
				run:  runBrowserSimple("close"),
				sub:  nil,
			},
			{
				name: "rename",
				args: "<tab> <name>",
				help: "help.browser.rename",
				run:  runBrowserRename,
				sub:  nil,
			},
			{
				name: "external",
				args: "<tab>",
				help: "help.browser.external",
				run:  runBrowserSimple("external"),
				sub:  nil,
			},
			{
				name: "copy-url",
				args: "<tab>",
				help: "help.browser.copy-url",
				run:  runBrowserCopyURL,
				sub:  nil,
			},
			{
				name: "bookmark",
				sub: []command{
					{
						name: "add",
						args: "<tab>",
						help: "help.browser.bookmark-add",
						run:  runBrowserBookmarkAdd,
						sub:  nil,
					},
					{
						name: "list",
						args: "[--json]",
						help: "help.browser.bookmark-list",
						run:  runBrowserBookmarkList,
						sub:  nil,
					},
				},
				args: "",
				help: "",
				run:  nil,
			},
			{
				name: "find",
				args: "<tab> <text>",
				help: "help.browser.find",
				run:  runBrowserFind,
				sub:  nil,
			},
			{
				name: "devtools",
				args: "<tab>",
				help: "help.browser.devtools",
				run:  runBrowserSimple("devtools"),
				sub:  nil,
			},
			{
				name: "login",
				args: "<tab>",
				help: "help.browser.login",
				run:  runBrowserSimple("login"),
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "machine",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: "help.machine.list",
				run:  runMachineList,
				sub:  nil,
			},
			{
				name: "add",
				args: "[--name <name>] <ssh>",
				help: "help.machine.add",
				run:  runMachineAdd,
				sub:  nil,
			},
			{
				name: "rename",
				args: "<machine> <name>",
				help: "help.machine.rename",
				run:  runMachineRename,
				sub:  nil,
			},
			{
				name: "remove",
				args: "<machine>",
				help: "help.machine.remove",
				run:  runMachineRemove,
				sub:  nil,
			},
			{
				name: "disconnect",
				args: "<machine>",
				help: "help.machine.disconnect",
				run:  runMachineDisconnect,
				sub:  nil,
			},
			{
				name: "reconnect",
				args: "<machine>",
				help: "help.machine.reconnect",
				run:  runMachineReconnect,
				sub:  nil,
			},
			{
				name: "terminal",
				args: "<machine> [--start-dir <path>] [--shell <path>] [--unset-start-dir] [--unset-shell]",
				help: "help.machine.terminal",
				run:  runMachineTerminal,
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "db",
		sub: []command{
			{
				name: "connections",
				args: "[--json]",
				help: "help.db.connections",
				run:  runDBConnections,
				sub:  nil,
			},
			{
				name: "schema",
				args: "[--variant <variant>] [--json] <connection> [<table>]",
				help: "help.db.schema",
				run:  runDBSchema,
				sub:  nil,
			},
			{
				name: "query",
				args: "[--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->",
				help: "help.db.query",
				run:  runDBQuery,
				sub:  nil,
			},
			{
				name: "propose",
				args: "[--variant <variant>] <connection> <sql|->",
				help: "help.db.propose",
				run:  runDBPropose,
				sub:  nil,
			},
			{
				name: "open",
				args: "[--variant <variant>] [--workspace <name|id>] <connection>",
				help: "help.db.open",
				run:  runDBOpen,
				sub:  nil,
			},
			{
				name: "refresh",
				args: "<tab>",
				help: "help.db.refresh",
				run:  runDBRefresh,
				sub:  nil,
			},
			{
				name: "export",
				args: "<tab> --format csv|tsv|json [--out <file>]",
				help: "help.db.export",
				run:  runDBExport,
				sub:  nil,
			},
			{
				name: "history",
				args: "[--json] <tab>",
				help: "help.db.history",
				run:  runDBHistory,
				sub:  nil,
			},
			{
				name: "page",
				args: "<tab> --next|--prev",
				help: "help.db.page",
				run:  runDBPage,
				sub:  nil,
			},
			{
				name: "view",
				args: "<tab> data|structure",
				help: "help.db.view",
				run:  runDBView,
				sub:  nil,
			},
			{
				name: "result",
				args: "<tab> --next|--prev|--close",
				help: "help.db.result",
				run:  runDBResult,
				sub:  nil,
			},
			{
				name: "elevate-end",
				args: "<tab>",
				help: "help.db.elevateEnd",
				run:  runDBElevateEnd,
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "sidebar",
		sub: []command{
			{
				name: "toggle",
				help: "help.sidebar.toggle",
				run:  runSidebarToggle,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "scale",
		args: "in|out|reset",
		help: "help.scale",
		run:  runScale,
		sub:  nil,
	},
	{
		name: "notice",
		sub: []command{
			{
				name: "update",
				help: "help.notice.update",
				run:  runNoticeUpdate,
				args: "",
				sub:  nil,
			},
			{
				name: "dismiss",
				help: "help.notice.dismiss",
				run:  runNoticeDismiss,
				args: "",
				sub:  nil,
			},
			{
				name: "focus-notified",
				help: "help.notice.focusNotified",
				run:  runNoticeFocusNotified,
				args: "",
				sub:  nil,
			},
			{
				name: "open-download",
				args: "<name>",
				help: "help.notice.openDownload",
				run:  runNoticeOpenDownload,
				sub:  nil,
			},
			{
				name: "reveal-download",
				help: "help.notice.revealDownload",
				run:  runNoticeRevealDownload,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "mascot",
		sub: []command{
			{
				name: "list",
				args: "[--json]",
				help: "help.mascot.list",
				run:  runMascotList,
				sub:  nil,
			},
			{
				name: "select",
				args: "<name>",
				help: "help.mascot.select",
				run:  runMascotSelect,
				sub:  nil,
			},
			{
				name: "reload",
				help: "help.mascot.reload",
				run:  runMascotReload,
				args: "",
				sub:  nil,
			},
		},
		args: "",
		help: "",
		run:  nil,
	},
	{
		name: "skill",
		sub: []command{
			{
				name: "install",
				args: "[dir]",
				help: "help.skill.install",
				run:  runSkillInstall,
				sub:  nil,
			},
		},
		args: "",
		help: "",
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
				lines = append(lines, line{s, i18n.T(c.help)})
			}
			walk(c.sub, prefix+" "+c.name)
		}
	}
	walk(cmds, prefix)
	if prefix == "kisui" {
		lines = append(lines, line{"kisui --version", i18n.T("help.version")}, line{"kisui --help", i18n.T("help.help")})
	}
	width := 0
	for _, l := range lines {
		width = max(width, len(l.synopsis))
	}
	var b strings.Builder
	fmt.Fprintf(&b, i18n.T("kisui.usage")+"\n\n", prefix)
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
		return fmt.Sprintf(i18n.T("config.err.head"), len(ce.Problems)) + "\n" + ce.Error()
	}
	return err.Error()
}
