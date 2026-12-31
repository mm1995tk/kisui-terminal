package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/buildinfo"
	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/core/settings"
	"github.com/mm1995tk/kisui-terminal/dict"
	build "github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// exitConfig is the exit code of "kisui serve" when its settings have a mistake,
// and of a "kisui attach" whose serve ended with it. Trying again gives the same,
// so the window stops and shows the reason at once (EXIT_CONFIG in
// ui/gui/src/features/sessions/shell.ts has the same value).
const exitConfig = 78

// runServe is "kisui serve": the headless server that GUI clients talk to over
// a Unix socket. It returns the process exit code.
//
// "kisui serve --handover" is not for people: a running serve starts it to hand
// its terminals over (server.handover), with fd 3 connected to itself.
func runServe(args []string) int {
	var handover *os.File
	switch {
	case len(args) == 1 && args[0] == "--handover":
		handover = os.NewFile(3, "handover")
	case len(args) != 0:
		fmt.Fprintln(os.Stderr, dict.Current().ServeUsage())
		return 2
	}
	// refuse tells the old serve why this one cannot take over; it keeps serving.
	refuse := func(err error) {
		if handover != nil {
			server.RefuseHandover(handover, err)
		}
	}
	sock, err := ctl.ServeSocketPath(build.Suffix())
	if err != nil {
		refuse(err)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// The log goes to a file because the server runs detached from a terminal.
	var logw io.Writer = io.Discard
	if path, err := server.LogPath(); err == nil {
		f, err := server.OpenLog(path, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		} else {
			defer f.Close()
			logw = f
		}
	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	ver, commit := buildinfo.Resolve()
	chName := channelName()
	logger := slog.New(slog.NewTextHandler(logw, nil))
	cfg, err := settings.Load(build.Suffix())
	// The language is the process's, set from the settings. It is set before
	// the mistakes are reported so that they are in the user's language.
	dict.SetLang(cfg.UILanguage)
	if err != nil {
		// serve does not start with its settings written wrongly. attach
		// passes this on to the GUI. The keys of shj are not checked here:
		// shj checks them itself when it starts in a pane.
		logger.Error("config", "err", err)
		refuse(fmt.Errorf("%s", configErrorText(err)))
		fmt.Fprintln(os.Stderr, configErrorText(err))
		return exitConfig
	}
	idle := func(c *settings.Settings) time.Duration { return time.Duration(c.IdleStopDays) * 24 * time.Hour }
	statePath, err := server.StatePath()
	if err != nil {
		logger.Warn("workspaces file", "err", err) // 一覧を保存も復元もしない
	}
	proxyDir, err := server.ProxyCADir()
	if err != nil {
		logger.Warn("proxy", "err", err) // プロキシ（proxy.*）を動かせない
	}
	opts := server.Options{
		StatePath:  statePath,
		ProxyCADir: proxyDir,
		SocketPath: sock,
		Shj:        server.Shj{Version: ver, Commit: commit, Channel: chName},
		Logger:     logger,
		IdleStop:   idle(cfg),
		// [server] idle_stop_days も、使うたびに読み直す
		ReadIdleStop: func() (time.Duration, bool) {
			c, err := settings.Load(build.Suffix())
			return idle(c), err == nil
		},
		StartDir: cfg.StartDir,
		Shell:    cfg.Shell,
		// [server] の start_dir と shell は、使うたびに読み直す（設定を変えた次のターミナルから、serve を止めずに効く）。
		// 間違いのある間は、最後に読めた値のまま
		ReadDefaults: func() (string, string, bool) {
			c, err := settings.Load(build.Suffix())
			return c.StartDir, c.Shell, err == nil
		},
		Apps:     installed.programs(),
		Terminal: installed.terminal(),
		Backends: installed.backends(),
		// [server] pane_reach も、使うたびに読み直す。読めない・間違いがある間は、狭いほう（自分が作ったペインだけ）
		PaneReachAll: func() bool {
			c, err := settings.Load(build.Suffix())
			return err == nil && c.PaneReach == settings.PaneReachAll
		},
		IdleCheck:    0,
		CwdInterval:  0,
		Now:          nil,
		ProxyRootCAs: nil,
	}
	var srv *server.Server
	if handover != nil {
		srv, err = server.Adopt(opts, handover)
	} else {
		srv, err = server.Listen(opts)
	}
	if err != nil {
		logger.Error("start", "err", err)
		if errors.Is(err, server.ErrRunning) {
			fmt.Fprintln(os.Stderr, dict.Current().ServeRunning(sock))
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := srv.Serve(ctx); err != nil {
		logger.Error("serve", "err", err)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
