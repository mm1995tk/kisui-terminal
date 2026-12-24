package ctlclient

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
)

// AppPane is an App that kisui-terminal shows in place of the terminal this
// process runs in (core.AppRequest).
type AppPane struct {
	c net.Conn
	r *bufio.Reader
}

// OpenApp asks "kisui serve" to show its App named app in place of the terminal
// this process runs in, started with args, in the working directory and with the
// environment of this process. ok is false when there is no such terminal
// (core.EnvGUIPrimary is not set) or kisui-terminal does not do it: the program
// then goes on in the terminal.
func OpenApp(suffix, app string, args []string) (p *AppPane, ok bool) {
	termID := os.Getenv(core.EnvGUIPrimary)
	cwd, err := os.Getwd()
	if termID == "" || err != nil {
		return nil, false
	}
	path, err := core.ServePrimarySocketPath(suffix)
	if err != nil {
		return nil, false
	}
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, core.EnvGUIPrimary+"=") {
			env = append(env, kv)
		}
	}
	return openApp(path, core.AppRequest{
		Op: core.OpApp, TermID: termID, PID: os.Getpid(), App: app, Args: args, Cwd: cwd, Env: env,
	})
}

func openApp(path string, rq core.AppRequest) (*AppPane, bool) {
	// JSON would change what is not UTF-8 (the name of a file on Linux) into another text.
	notUTF8 := func(s string) bool { return !utf8.ValidString(s) }
	if notUTF8(rq.Cwd) || slices.ContainsFunc(rq.Args, notUTF8) || slices.ContainsFunc(rq.Env, notUTF8) {
		return nil, false
	}
	c, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return nil, false
	}
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	line, _ := json.Marshal(rq)
	r := bufio.NewReader(c)
	var reply core.AppReply
	if _, err := c.Write(append(line, '\n')); err != nil || readLine(r, &reply) != nil || !reply.OK {
		c.Close()
		return nil, false
	}
	_ = c.SetDeadline(time.Time{})
	pane := AppPane{c: c, r: r}
	return &pane, true
}

// Wait waits until the App is gone from the pane and returns how it ended. ok is
// false when "kisui serve" went away without saying so.
func (p *AppPane) Wait() (end core.AppResult, ok bool) {
	defer p.c.Close()
	err := readLine(p.r, &end)
	return end, err == nil
}

func readLine(r *bufio.Reader, v any) error {
	b, err := r.ReadBytes('\n')
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
