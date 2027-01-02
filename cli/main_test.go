package cli_test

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

	"github.com/mm1995tk/kisui-terminal/cli"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// The tests of this package type kisui commands: they look at what comes out,
// the exit code, and what reaches the "kisui serve" of the pane, whose place the
// test takes.

// asKisui in the environment makes the test binary the kisui command. The values
// that a build sets with ldflags are in the other two.
const (
	asKisui       = "KISUI_TEST_AS_KISUI"
	kisuiVersion  = "KISUI_TEST_VERSION"
	kisuiRevision = "KISUI_TEST_REVISION" // <commit> <channel>
)

func TestMain(m *testing.M) {
	if os.Getenv(asKisui) == "" {
		os.Exit(m.Run())
	}
	cli.Version = os.Getenv(kisuiVersion)
	buildinfo.Commit, buildinfo.Channel, _ = strings.Cut(os.Getenv(kisuiRevision), " ")
	cli.Main(apps)
}

// shell is a shell to type kisui commands in, with folders of its own.
type shell struct {
	t *testing.T
	// home is the home folder and cwd the current one. Neither path has a link.
	home, cwd string
	env       []string

	mu    sync.Mutex
	asked []string
}

// outside is a shell that is not in a pane of kisui-terminal. Its PATH has one
// program, htop.
func outside(t *testing.T) *shell {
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
	sh := &shell{t: t, home: filepath.Join(dir, "home"), cwd: filepath.Join(dir, "cwd"), env: nil, mu: sync.Mutex{}, asked: nil}
	bin := filepath.Join(dir, "bin")
	for _, d := range []string{sh.home, sh.cwd, bin} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "htop"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	sh.env = []string{asKisui + "=1", "HOME=" + sh.home, "PWD=" + sh.cwd, "PATH=" + bin, "TZ=UTC"}
	sh.env = append(sh.env, "GORACE=atexit_sleep_ms=0") // under go test -race, a program waits a second before it ends
	if dir := flag.Lookup("test.gocoverdir"); dir != nil {
		sh.env = append(sh.env, "GOCOVERDIR="+dir.Value.String()) // where go test -cover collects what ran
	}
	return sh
}

// inPane is a shell in a pane of a "kisui serve" that gives answer (the JSON of a
// panecmd.Reply) to every request. What follows a newline in it is the sound for
// "mic", which goes on until the command is gone.
func inPane(t *testing.T, answer string) *shell {
	t.Helper()
	sh := outside(t)
	sock := filepath.Join(filepath.Dir(sh.home), "serve.rpc")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	sh.env = append(sh.env, panecmd.EnvSocket+"="+sock, panecmd.EnvPane+"=t1", panecmd.EnvToken+"=secret")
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

// window is a shell in a pane whose window answers result to every command.
func window(t *testing.T, result string) *shell {
	t.Helper()
	return inPane(t, `{"ok":true,"result":`+result+`}`)
}

func (sh *shell) serve(c net.Conn, answer string) {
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
func (sh *shell) named(s string) string {
	return strings.NewReplacer(sh.home, "$HOME", sh.cwd, "$PWD", filepath.Dir(sh.home), "$DIR").Replace(s)
}

func canonical(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Error(err)
	}
	return string(b)
}

// requests are the requests that reached kisui serve since the last call, as
// JSON without the pane and its secret, and with the names of named.
func (sh *shell) requests() []string {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	got := sh.asked
	sh.asked = nil
	return got
}

// result is how a command ended.
type result struct {
	code     int
	out, err string
}

// command is "kisui <args>", not started.
func (sh *shell) command(args ...string) *exec.Cmd {
	sh.t.Helper()
	exe, err := os.Executable()
	if err != nil {
		sh.t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir, cmd.Env = sh.cwd, slices.Clone(sh.env)
	return cmd
}

// kisui runs "kisui <args>" to its end.
func (sh *shell) kisui(args ...string) result {
	sh.t.Helper()
	return sh.run(sh.command(args...))
}

func (sh *shell) run(cmd *exec.Cmd) result {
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
	return result{code: cmd.ProcessState.ExitCode(), out: out.String(), err: errOut.String()}
}

// asks is a command and the one request it makes, as JSON.
type asks struct {
	args    []string
	request string
}

// checkAsks runs the commands, which begin with command, and checks what reaches
// kisui serve. They print nothing.
func (sh *shell) checkAsks(command string, all ...asks) {
	sh.t.Helper()
	for _, c := range all {
		args := append(strings.Fields(command), c.args...)
		r := sh.kisui(args...)
		if r != (result{code: 0, out: "", err: ""}) {
			sh.t.Errorf("kisui %q: %+v", args, r)
		}
		sh.checkAsked(args, c.request)
	}
}

func (sh *shell) checkAsked(args []string, request string) {
	sh.t.Helper()
	var want any
	if err := json.Unmarshal([]byte(request), &want); err != nil {
		sh.t.Fatalf("%s: %v", request, err)
	}
	if got := sh.requests(); len(got) != 1 || got[0] != canonical(sh.t, want) {
		sh.t.Errorf("kisui %q asked for %q, want %s", args, got, canonical(sh.t, want))
	}
}

// checkUsage checks that command prints usage for --help, and for wrong
// arguments (exit code 2) without asking anything.
func checkUsage(t *testing.T, command, usage string, wrong ...[]string) {
	t.Helper()
	sh := window(t, `{}`)
	if r := sh.kisui(append(strings.Fields(command), "--help")...); r != (result{code: 0, out: usage + "\n", err: ""}) {
		t.Errorf("kisui %s --help: %+v", command, r)
	}
	for _, args := range wrong {
		args = append(strings.Fields(command), args...)
		if r := sh.kisui(args...); r != (result{code: 2, out: "", err: usage + "\n"}) {
			t.Errorf("kisui %q: %+v, want the usage", args, r)
		}
	}
	if got := sh.requests(); len(got) != 0 {
		t.Errorf("kisui %s with wrong arguments asked for %q", command, got)
	}
}

// lines are the lines of a table, each without the spaces that align the columns.
func lines(table string) []string {
	out := strings.Split(strings.TrimSuffix(table, "\n"), "\n")
	for i, l := range out {
		out[i] = strings.Join(strings.Fields(l), " ")
	}
	return out
}
