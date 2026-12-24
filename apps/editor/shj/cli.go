// Package shj is the shj command: its arguments, and which UI they start. The
// entries, cmd/shj and cmd/shijimi of the repository, only call Main.
package shj

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/textview"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/caret"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/kitty"
)

// Main runs shijimi with the command-line arguments in os.Args.
func Main() {
	dir, file := ".", ""
	single, preview := false, false
	if len(os.Args) > 1 {
		arg := os.Args[1]
		if arg == "-v" || arg == "--version" {
			cli.Version()
			return
		}
		if arg == "-h" || arg == "--help" {
			setLangFromConfig(dir)
			cli.Help()
			return
		}
		if arg == textViewArg {
			os.Exit(runTextView(os.Args[2:]))
		}
		if ctlclient.IsSubcommand(arg) {
			setLangFromConfig(dir)
			os.Exit(ctlclient.Run(os.Args[1:],
				func(s string) { fmt.Println(s) },
				func(s string) { fmt.Fprintln(os.Stderr, s) }))
		}
		sa, err := parseStartArgs(os.Args[1:])
		if err != nil {
			setLangFromConfig(dir)
			fmt.Fprintln(os.Stderr, cli.ErrText(err))
			os.Exit(2)
		}
		dir, file, single, preview = sa.dir, sa.file, sa.single, sa.preview
	}
	var app *tui.App
	if single {
		var err error
		if app, err = tui.NewSingle(file, coreBuild()); err != nil {
			failConfig(err)
		}
		if preview {
			app.ShowPreview()
		}
	} else {
		var err error
		if app, err = tui.New(dir, file, coreBuild()); err != nil {
			failConfig(err)
		}
	}
	closeSock := func() {}
	// The terminal cursor follows the typing position so that an IME shows
	// the text being composed there, but stays hidden while shijimi runs.
	caretOut := caret.NewWriter(os.Stdout)
	app.SetCaret(caretOut)
	app.SetCellSize(func() (int, int) { return kitty.CellSize(os.Stdout) })
	p := tea.NewProgram(app, tea.WithOutput(caretOut))
	// The IDE integration is best-effort too: Claude Code started in the terminal
	// panel finds this server through the environment and the lock file.
	closeIDE := func() {}
	// The folder this shj opened, told to kisui-terminal so that its file tree
	// shows this folder and not the shell's working directory ("shj coneko-term").
	root, _ := filepath.Abs(dir)
	// Single-file mode starts neither the IDE integration nor the control socket.
	if root != "" && !single {
		if srv, err := core.StartIDE(root, core.IDEHandler(func(m any) { p.Send(m) })); err == nil {
			closeIDE = srv.Close
			app.SetIDE(srv)
			core.SetIDEEnv(srv.Port())
		}
	}
	// The socket is best-effort: the editor still works without it. A socket
	// directory that is not used (it is not this user's own private directory)
	// is told on the status line, so the user knows why shj commands cannot
	// find this editor.
	path, sockErr := core.SocketPath(cli.Suffix())
	if me, ok := errors.AsType[*core.MsgError](sockErr); ok && !single && strings.HasPrefix(me.Msg.Key, "socketdir.") {
		app.Fail(sockErr)
	}
	if sockErr == nil && !single {
		if srv, err := core.ListenCtl(path, tui.ControlHandler(p), cli.Text); err == nil {
			closeSock = srv.Close
			os.Setenv(core.EnvSocket, path)
			// The terminals this shj starts belong to this shj, not to the GUI workspace it may run in.
			os.Unsetenv(core.EnvGUIWorkspace)
			// In the primary terminal of a GUI workspace, kisui serve is told.
			// The GUI shows the file tree then, so this shj leaves its own out.
			endPrimary, primary, reportFile, pane, perr := ctlclient.AnnouncePrimary(cli.Suffix(), path, root)
			app.SetTreeHidden(primary)
			// A shj that kisui-terminal refuses for its version works like one in a pane that is not the primary.
			if ve, ok := errors.AsType[*ctlclient.VersionError](perr); ok {
				app.Info("gui.protocol", core.PrimaryProtocol, ve.Min, ve.Max)
			}
			// The GUI tree lights the row of the file this shj shows, and lists its changes.
			if primary {
				app.SetFileReporter(reportFile)
				app.SetGUIPane(pane.Do)
				app.SetGUIExplorer(pane.FocusExplorer)
				app.SetGUIChanges(pane.FocusChanges)
				// A kisui that says so shows the CHANGES of the diff mode in its sidebar.
				app.SetChangesInGUI(pane.Changes)
				app.SetChangesPRInGUI(pane.Changes && pane.ChangesPR)
			}
			prev := closeSock
			closeSock = func() { endPrimary(); prev() }
		}
	}
	// Whatever happened above, nothing started from here is a primary.
	os.Unsetenv(core.EnvGUIPrimary)
	cleanup := sync.OnceFunc(func() {
		_ = caretOut.ShowCursor()
		app.Close()
		closeSock()
		closeIDE()
	})
	quitOnHangup(p, cleanup, 3*time.Second)
	_, err := p.Run()
	cleanup()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// textViewArg starts the UI without a screen (ui/textview). It is not in the
// help: kisui-terminal runs it for its prototype of the editor's screen.
const textViewArg = "--text-view"

// runTextView shows the one file of args on stdin and stdout, and returns the
// exit code.
func runTextView(args []string) int {
	if len(args) != 1 {
		return 2
	}
	// The language and the theme are the user's, as in the editor. A mistake in
	// the settings does not stop a file from being shown.
	cfg, _ := core.LoadConfig(filepath.Dir(args[0]), configOptions())
	cli.SetLangFrom(cfg)
	guides := true
	if cfg != nil {
		core.UseTheme(cfg.Editor.Theme)
		guides = cfg.Editor.IndentGuides
	}
	if err := textview.Serve(args[0], guides, os.Stdin, os.Stdout, cli.ErrText); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// quitOnHangup quits p when the process gets SIGHUP (a closed terminal or pane).
// bubbletea quits on SIGINT and SIGTERM by itself, but not on SIGHUP, and Go
// ends a process that gets it without running the clean-up: the lock file of
// the IDE integration would stay. Quitting lets the clean-up after p.Run run.
// If p.Run does not return within grace, p is killed (which restores the
// terminal and stops its event loop), and cleanup runs and the process ends
// with 0, as it does when p.Run returns in time.
func quitOnHangup(p *tea.Program, cleanup func(), grace time.Duration) {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		<-hup
		// Send blocks while the event loop is stuck, so it must not hold up the timeout.
		go p.Quit()
		time.Sleep(grace)
		p.Kill()
		cleanup()
		os.Exit(0)
	}()
}

// setLangFromConfig sets the UI language from dir's settings, for the commands
// that need nothing else from them. A mistake in the files is not reported
// here: the commands that run the editor report it, and the others work
// without settings.
func setLangFromConfig(dir string) {
	cfg, _ := core.LoadConfig(dir, configOptions())
	cli.SetLangFrom(cfg)
}

// failConfig reports why the editor could not start and exits. A mistake in a
// configuration file is listed with every file, line and reason.
func failConfig(err error) {
	fmt.Fprintln(os.Stderr, configErrorText(err))
	os.Exit(1)
}

// configErrorText is err for a terminal: a *core.ConfigError gets a heading with
// its count.
func configErrorText(err error) string {
	if ce, ok := errors.AsType[*core.ConfigError](err); ok {
		return fmt.Sprintf(cli.T("config.err.head"), len(ce.Problems)) + "\n" + cli.ErrText(ce)
	}
	return cli.ErrText(err)
}
