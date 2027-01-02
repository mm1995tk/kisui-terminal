package cli

// "kisui arecord" stands in for arecord (alsa-utils) in a pane of a machine
// that has no microphone: it records from the microphone of the computer the
// window runs on, through the "kisui serve" of the pane (app/core/server/internal/commands/mic.go,
// #717). The arecord that kisui-terminal puts on the PATH of its terminals
// (pane-apps/terminal/backend/shellinit/init/bin/arecord) runs it, so that Claude Code's /voice
// works in a terminal of a machine over ssh.
//
// It does only what Claude Code asks of arecord:
//
//   - "arecord --version": a version line, exit 0.
//   - "arecord -f S16_LE -r 16000 -c 1 -t raw /dev/null": the check when
//     /voice is turned on. Exits 0 when a window is connected (nothing is
//     recorded), 1 with the reason otherwise.
//   - "arecord -f S16_LE -r 16000 -c 1 -t raw -q -": 16 kHz, 16-bit, mono raw
//     sound on stdout, as it is recorded, until it is stopped (SIGTERM) or -d
//     seconds pass.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// arecordVersion is what "--version" prints. Claude Code only needs a line
// like the one of alsa-utils and exit 0.
const arecordVersion = "arecord: version 1.2.16 (kisui-terminal)"

// arecordAnswerWait is how long "kisui arecord" waits for the window to start
// recording: the person may be asked first.
const arecordAnswerWait = 3 * time.Minute

// arecordArgs is what "kisui arecord" was asked for.
type arecordArgs struct {
	version  bool
	format   string
	rate     int
	channels int
	fileType string
	duration int    // seconds; 0 = until stopped
	target   string // "" or "-" = stdout
}

func parseArecordArgs(args []string) (arecordArgs, error) {
	a := arecordArgs{
		format:   "U8",
		rate:     8000,
		channels: 1,
		fileType: "raw",
		version:  false,
		duration: 0,
		target:   "",
	}
	var err error
	value := func(i *int, name string) (string, error) {
		arg := args[*i]
		if v, ok := strings.CutPrefix(arg, name+"="); ok && strings.HasPrefix(name, "--") {
			return v, nil
		}
		if len(arg) > 2 && !strings.HasPrefix(arg, "--") {
			return arg[2:], nil // -fS16_LE
		}
		if *i+1 >= len(args) {
			return "", fmt.Errorf("%s needs a value", name)
		}
		*i++
		return args[*i], nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var v string
		switch {
		case arg == "--version":
			a.version = true
		case arg == "-q" || arg == "--quiet":
		case arg == "-":
			a.target = "-"
		case strings.HasPrefix(arg, "--format") || strings.HasPrefix(arg, "-f"):
			v, err = value(&i, argName(arg, "-f", "--format"))
			a.format = v
		case strings.HasPrefix(arg, "--rate") || strings.HasPrefix(arg, "-r"):
			if v, err = value(&i, argName(arg, "-r", "--rate")); err == nil {
				a.rate, err = strconv.Atoi(v)
			}
		case strings.HasPrefix(arg, "--channels") || strings.HasPrefix(arg, "-c"):
			if v, err = value(&i, argName(arg, "-c", "--channels")); err == nil {
				a.channels, err = strconv.Atoi(v)
			}
		case strings.HasPrefix(arg, "--file-type") || strings.HasPrefix(arg, "-t"):
			v, err = value(&i, argName(arg, "-t", "--file-type"))
			a.fileType = v
		case strings.HasPrefix(arg, "--duration") || strings.HasPrefix(arg, "-d"):
			if v, err = value(&i, argName(arg, "-d", "--duration")); err == nil {
				a.duration, err = strconv.Atoi(v)
			}
		case strings.HasPrefix(arg, "--device") || strings.HasPrefix(arg, "-D"):
			_, err = value(&i, argName(arg, "-D", "--device")) // the device of the window is the one it records from
		case strings.HasPrefix(arg, "-"):
			err = fmt.Errorf("unsupported option %s", arg)
		default:
			a.target = arg
		}
		if err != nil {
			return a, err
		}
	}
	return a, nil
}

// argName is the long name when arg is a long option, the short one otherwise.
func argName(arg, short, long string) string {
	if strings.HasPrefix(arg, "--") {
		return long
	}
	return short
}

func runArecord(args []string) int {
	a, err := parseArecordArgs(args)
	if err == nil && !a.version && (a.format != "S16_LE" || a.rate != 16000 || a.channels != 1 || a.fileType != "raw") {
		err = errors.New(dict.Current().ArecordFormat())
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "arecord: %v\n", err)
		return 1
	}
	if a.version {
		fmt.Println(arecordVersion)
		return 0
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "arecord: "+paneError(err, dict.Dict.ArecordFailed))
		return 1
	}
	if a.target == "/dev/null" { // the check of Claude Code's /voice: is a window there?
		if _, err := pane.Do(panecmd.Request{
			Cmd:        "mic",
			Probe:      true,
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
			Command:    "",
			Args:       nil,
			Long:       false,
			Program:    "",
		}); err != nil {
			fmt.Fprintln(os.Stderr, "arecord: "+paneError(err, dict.Dict.ArecordFailed))
			return 1
		}
		return 0
	}
	out := io.Writer(os.Stdout)
	if a.target != "" && a.target != "-" {
		f, err := os.Create(a.target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "arecord: %v\n", err)
			return 1
		}
		defer f.Close()
		out = f
	}
	// Stop on SIGTERM and SIGINT (how Claude Code stops a recording) by
	// closing the connection: "kisui serve" then tells the window to close the microphone.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	// While the window asks the person, a signal still stops this command: returning
	// exits the process, which closes the connection, and "kisui serve" then takes the question back.
	type streamed struct {
		rc  io.ReadCloser
		err error
	}
	opened := make(chan streamed, 1)
	go func() {
		rc, _, err := pane.Stream(panecmd.Request{
			Cmd:        "mic",
			Program:    parentProgram(),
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
			Command:    "",
			Args:       nil,
			Long:       false,
			Probe:      false,
		}, arecordAnswerWait)
		opened <- streamed{rc, err}
	}()
	var rc io.ReadCloser
	select {
	case <-sig:
		return 1
	case s := <-opened:
		if s.err != nil {
			fmt.Fprintln(os.Stderr, "arecord: "+paneError(s.err, dict.Dict.ArecordFailed))
			return 1
		}
		rc = s.rc
	}
	defer rc.Close()
	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(out, rc)
		done <- err
	}()
	var limit <-chan time.Time
	if a.duration > 0 {
		limit = time.After(time.Duration(a.duration) * time.Second)
	}
	select {
	case <-sig:
	case <-limit:
	case <-done:
	}
	return 0
}

// parentProgram is the name of the program that ran this command (on Linux),
// shown to the person when the window asks whether to allow the microphone.
func parentProgram() string {
	b, err := regular.ReadFile("/proc/" + strconv.Itoa(os.Getppid()) + "/comm")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
