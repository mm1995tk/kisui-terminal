// Package clitest types commands of kisui in the tests of cli and of the
// commands of the Apps (pane-apps/<name>/cli). A test looks at what comes out, the exit
// code, and what reaches the "kisui serve" of the pane, whose place this package
// takes. The command runs as a process of its own, made from the binary of the
// test (Main). Only tests import this package.
package clitest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

// asKisui in the environment makes the binary of the test the kisui command.
const asKisui = "KISUI_TEST_AS_KISUI"

// Main is the TestMain of a package that uses a Shell: kisui does what the
// command in os.Args says, and ends with its exit code.
func Main(m *testing.M, kisui func()) {
	if os.Getenv(asKisui) == "" {
		os.Exit(m.Run())
	}
	kisui()
	os.Exit(0) // kisui returned
}

// Shell is a shell to type kisui commands in, with folders of its own.
type Shell struct {
	t *testing.T
	// Home is the home folder and Cwd the current one. Neither path has a link.
	Home, Cwd string
	// Env is the environment.
	Env []string

	mu    sync.Mutex
	asked []string
}

// Outside is a shell that is not in a pane of kisui-terminal. Its PATH has one
// program, htop.
func Outside(t *testing.T) *Shell {
	t.Helper()
	// The path of a Unix socket has to be short, and macOS has a link in it.
	dir, err := os.MkdirTemp("", "kisui")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		t.Fatal(err)
	}
	sh := &Shell{t: t, Home: filepath.Join(dir, "home"), Cwd: filepath.Join(dir, "cwd"), Env: nil, mu: sync.Mutex{}, asked: nil}
	bin := filepath.Join(dir, "bin")
	for _, d := range []string{sh.Home, sh.Cwd, bin} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "htop"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	sh.Env = []string{asKisui + "=1", "HOME=" + sh.Home, "PWD=" + sh.Cwd, "PATH=" + bin, "TZ=UTC"}
	sh.Env = append(sh.Env, "GORACE=atexit_sleep_ms=0") // under go test -race, a program waits a second before it ends
	if dir := flag.Lookup("test.gocoverdir"); dir != nil {
		sh.Env = append(sh.Env, "GOCOVERDIR="+dir.Value.String()) // where go test -cover collects what ran
	}
	return sh
}

// InPane is a shell in a pane of a "kisui serve" that gives answer (the JSON of a
// panecmd.Reply) to every request. What follows a newline in it is the sound for
// "mic", which goes on until the command is gone.
func InPane(t *testing.T, answer string) *Shell {
	t.Helper()
	sh := Outside(t)
	sock := filepath.Join(filepath.Dir(sh.Home), "serve.rpc")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	sh.Env = append(sh.Env, panecmd.EnvSocket+"="+sock, panecmd.EnvPane+"=t1", panecmd.EnvToken+"=secret")
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go sh.serve(c, answer)
		}
	}()
	return sh
}

// Window is a shell in a pane whose window answers result to every command.
func Window(t *testing.T, result string) *Shell {
	t.Helper()
	return InPane(t, `{"ok":true,"result":`+result+`}`)
}

func (sh *Shell) serve(c net.Conn, answer string) {
	defer c.Close()
	line, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		return
	}
	var rq map[string]any
	if err := json.Unmarshal(line, &rq); err != nil || rq["pane"] != "t1" || rq["token"] != "secret" {
		sh.t.Errorf("a request without the pane and its secret: %s %v", line, err)
	}
	delete(rq, "pane")
	delete(rq, "token")
	sh.mu.Lock()
	sh.asked = append(sh.asked, sh.named(canonical(sh.t, rq)))
	sh.mu.Unlock()
	_, _ = io.WriteString(c, answer)
	if rq["cmd"] == "mic" {
		_, _ = c.Read(make([]byte, 1))
	}
}

// named is s with the names of the folders in place of their paths.
func (sh *Shell) named(s string) string {
	return strings.NewReplacer(sh.Home, "$HOME", sh.Cwd, "$PWD", filepath.Dir(sh.Home), "$DIR").Replace(s)
}

func canonical(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Error(err)
	}
	return string(b)
}

// Requests are the requests that reached kisui serve since the last call, as
// JSON without the pane and its secret, and with the names of named.
func (sh *Shell) Requests() []string {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	got := sh.asked
	sh.asked = nil
	return got
}

// Result is how a command ended.
type Result struct {
	Code     int
	Out, Err string
}

// Command is "kisui <args>", not started.
func (sh *Shell) Command(args ...string) *exec.Cmd {
	sh.t.Helper()
	exe, err := os.Executable()
	if err != nil {
		sh.t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir, cmd.Env = sh.Cwd, slices.Clone(sh.Env)
	return cmd
}

// Kisui runs "kisui <args>" to its end.
func (sh *Shell) Kisui(args ...string) Result {
	sh.t.Helper()
	return sh.Run(sh.Command(args...))
}

// Run runs cmd, made by Command, to its end. Out is empty when cmd has another
// place for it.
func (sh *Shell) Run(cmd *exec.Cmd) Result {
	sh.t.Helper()
	var out, errOut bytes.Buffer
	if cmd.Stdout == nil {
		cmd.Stdout = &out
	}
	cmd.Stderr = &errOut
	if err := cmd.Start(); err != nil {
		sh.t.Fatal(err)
	}
	defer time.AfterFunc(time.Minute, func() { _ = cmd.Process.Kill() }).Stop()
	_ = cmd.Wait() // the exit code says it
	return Result{Code: cmd.ProcessState.ExitCode(), Out: out.String(), Err: errOut.String()}
}

// CheckAsks runs "kisui <args>", and checks that it makes the one request (JSON, as
// Requests gives it) and prints nothing.
func (sh *Shell) CheckAsks(request string, args ...string) {
	sh.t.Helper()
	if r := sh.Kisui(args...); r != (Result{Code: 0, Out: "", Err: ""}) {
		sh.t.Errorf("kisui %q: %+v", args, r)
	}
	sh.CheckAsked(args, request)
}

// CheckAsked checks that the command args made the one request.
func (sh *Shell) CheckAsked(args []string, request string) {
	sh.t.Helper()
	var want any
	if err := json.Unmarshal([]byte(request), &want); err != nil {
		sh.t.Fatalf("%s: %v", request, err)
	}
	if got := sh.Requests(); len(got) != 1 || got[0] != canonical(sh.t, want) {
		sh.t.Errorf("kisui %q asked for %q, want %s", args, got, canonical(sh.t, want))
	}
}

// CheckUsage checks that command prints usage for --help, and for wrong
// arguments (exit code 2) without asking anything.
func CheckUsage(t *testing.T, command, usage string, wrong ...[]string) {
	t.Helper()
	sh := Window(t, `{}`)
	if r := sh.Kisui(append(strings.Fields(command), "--help")...); r != (Result{Code: 0, Out: usage + "\n", Err: ""}) {
		t.Errorf("kisui %s --help: %+v", command, r)
	}
	for _, args := range wrong {
		args = append(strings.Fields(command), args...)
		if r := sh.Kisui(args...); r != (Result{Code: 2, Out: "", Err: usage + "\n"}) {
			t.Errorf("kisui %q: %+v, want the usage", args, r)
		}
	}
	if got := sh.Requests(); len(got) != 0 {
		t.Errorf("kisui %s with wrong arguments asked for %q", command, got)
	}
}

// Lines are the lines of a table, each without the spaces that align the columns.
func Lines(table string) []string {
	out := strings.Split(strings.TrimSuffix(table, "\n"), "\n")
	for i, l := range out {
		out[i] = strings.Join(strings.Fields(l), " ")
	}
	return out
}
