package ctlclient

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// AppPane is an App that kisui-terminal shows in place of the terminal this
// process runs in (core.AppRequest).
type AppPane struct {
	c net.Conn
	r *bufio.Reader
}

// App is an App to show in place of the terminal with the id Terminal, which this
// process is a program of. It starts with Args and the environment Env ("NAME=value").
type App struct {
	Terminal, Name string
	Args, Env      []string
}

// OpenApp asks "kisui serve" to show a in the working directory of this process. ok is
// false when kisui-terminal does not do it: the program then goes on in the terminal.
func OpenApp(suffix string, a App) (p *AppPane, ok bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, false
	}
	path, err := core.ServePrimarySocketPath(suffix)
	if err != nil {
		return nil, false
	}
	return openApp(path, core.AppRequest{
		Op: core.OpApp, TermID: a.Terminal, App: a.Name, Args: a.Args, Cwd: cwd, Env: a.Env,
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
