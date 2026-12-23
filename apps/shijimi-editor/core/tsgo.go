package core

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// TypeScript and JavaScript use TypeScript 7 (the Go port, tsgo) when it is
// installed and nothing chose otherwise (issue #746).
//
// The built-in server tsgo has no fixed command: unless the user's own
// directory set its command, it is the first of
//
//  1. tsgo on PATH (only the Go port uses that name), and
//  2. tsc on PATH whose `tsc --version` says version 7 or later (TypeScript 7
//     is installed as tsc by some, Nix for one; older tsc has no --lsp).
//
// Looking for it is "resolving" tsgo. Running `tsc --version` is done off the
// main loop; until its answer comes (an lsp.Event with Resolved), a tab that
// needs it holds a waiting slot in its list of servers.
//
// A language whose servers are the built-in ["typescript-language-server"]
// uses tsgo in its place when tsgo resolves, unless a languages.toml other
// than the built-in one has the table [language-server.typescript-language-server]
// (its config would not reach tsgo).

const (
	tsServer   = "typescript-language-server"
	tsgoServer = "tsgo"
	// tscVersionTimeout bounds `tsc --version`; no answer by then is not the Go port.
	tscVersionTimeout = 2 * time.Second
)

// slotWait says what a tab's server slot waits for.
type slotWait int

const (
	slotReady    slotWait = iota // the slot has its server's name
	slotAutoTSGo                 // tsgo or typescript-language-server, by the resolution
	slotTSGo                     // tsgo, which the settings named
)

// serverSlot is one of the servers a tab uses: a name, or a slot waiting for
// tsgo to resolve.
type serverSlot struct {
	name string
	wait slotWait
}

// tsgoState is what the manager knows of tsgo's command.
type tsgoState struct {
	resolved bool
	path     string // "" when resolved and not found
	running  bool   // `tsc --version` is running
	cancel   context.CancelFunc
	gen      int // goes up at :lsp-restart; older answers are dropped
}

// tsgoEnv is how tsgo is looked for; the tests replace it.
type tsgoEnv struct {
	lookPath func(name string) (string, error)
	// version runs `path --version` and returns what it printed.
	version func(ctx context.Context, path string) (string, error)
	timeout time.Duration
}

func defaultTSGoEnv() tsgoEnv {
	return tsgoEnv{lookPath: exec.LookPath, version: runVersion, timeout: tscVersionTimeout}
}

// runVersion runs `path --version`. WaitDelay makes it return when ctx ends
// even if a child of a wrapper script keeps the output open.
func runVersion(ctx context.Context, path string) (string, error) {
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.WaitDelay = 200 * time.Millisecond
	out, err := cmd.Output()
	return string(out), err
}

var tscVersion = regexp.MustCompile(`Version (\d+)\.`)

// isGoTSC reports whether the output of `tsc --version` is of TypeScript 7 or
// later, the Go port.
func isGoTSC(out string) bool {
	m := tscVersion.FindStringSubmatch(out)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	return err == nil && n >= 7
}

// autoTSGo reports whether l's typescript-language-server is replaced by tsgo
// when tsgo resolves.
func autoTSGo(cfg *config.Config, l *config.Language) bool {
	if l.ServersChosen {
		return false
	}
	s := cfg.Servers[tsServer]
	return s != nil && !s.Customized
}

// tsgoChosen reports whether the user's own directory set tsgo's command,
// which is then used as it is.
func tsgoChosen(cfg *config.Config) bool {
	s := cfg.Servers[tsgoServer]
	return s != nil && s.CommandChosen
}

// serversFor returns the servers a tab of language l uses, in the order of
// l.Servers. It starts resolving tsgo when a slot needs it.
func (m *lspManager) serversFor(l *config.Language) []serverSlot {
	out := make([]serverSlot, 0, len(l.Servers))
	for _, name := range l.Servers {
		var wait slotWait
		switch {
		case name == tsServer && autoTSGo(m.cfg, l):
			wait = slotAutoTSGo
		case name == tsgoServer:
			wait = slotTSGo
		default:
			out = append(out, serverSlot{name: name, wait: 0})
			continue
		}
		if tsgoChosen(m.cfg) {
			out = append(out, serverSlot{name: tsgoServer, wait: 0})
			continue
		}
		if !m.resolveTSGo() {
			out = append(out, serverSlot{wait: wait, name: ""})
			continue
		}
		out = append(out, serverSlot{name: m.fill(wait), wait: 0})
	}
	return out
}

// fill is the name a waiting slot takes once tsgo has resolved.
func (m *lspManager) fill(w slotWait) string {
	if w == slotAutoTSGo && m.tsgo.path == "" {
		return tsServer
	}
	return tsgoServer
}

// resolveTSGo reports whether tsgo has resolved, starting `tsc --version`
// off the main loop when it has to be run. Looking on PATH is done here, as
// lsp.Start does.
func (m *lspManager) resolveTSGo() bool {
	st := &m.tsgo
	if st.resolved {
		return true
	}
	if st.running {
		return false
	}
	if p, err := m.env.lookPath("tsgo"); err == nil {
		st.resolved, st.path = true, p
		return true
	}
	tsc, err := m.env.lookPath("tsc")
	if err != nil {
		st.resolved, st.path = true, ""
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), m.env.timeout)
	st.running, st.cancel = true, cancel
	gen, version, events := st.gen, m.env.version, m.events
	go func() {
		defer cancel()
		out, err := version(ctx, tsc)
		path := ""
		if err == nil && ctx.Err() == nil && isGoTSC(out) {
			path = tsc
		}
		resolved := lsp.Resolved{Server: tsgoServer, Gen: gen, Path: path}
		events <- lsp.Event{
			Resolved:    &resolved,
			Server:      "",
			URI:         "",
			Diagnostics: nil,
			Message:     "",
			Err:         nil,
			Edit:        nil,
			Document:    "",
		}
	}()
	return false
}

// forgetTSGo forgets tsgo's command and drops the answer of a search still
// running (:lsp-restart).
func (m *lspManager) forgetTSGo() {
	if m.tsgo.cancel != nil {
		m.tsgo.cancel()
	}
	m.tsgo = tsgoState{
		gen:      m.tsgo.gen + 1,
		resolved: false,
		path:     "",
		running:  false,
		cancel:   nil,
	}
}

// tsgoResolved takes the answer of `tsc --version`: each open tab with a
// waiting slot gets its server, and is opened on it with its text as it is
// now.
func (a *Core) tsgoResolved(r lsp.Resolved) {
	st := &a.Lsp.tsgo
	if r.Gen != st.gen || !st.running {
		return
	}
	st.running, st.cancel = false, nil
	st.resolved, st.path = true, r.Path
	for _, t := range a.Tabs {
		if t.Kind() != TabText || t.Lang == nil || !t.waitsForServer() {
			continue
		}
		// the servers it has are brought up to date first, so that its
		// version is the one sent with didOpen
		a.syncTab(t)
		root := t.Lang.FindRoot(t.Buf.Path, a.Lsp.root)
		for i, s := range t.lspOn.servers {
			if s.wait == slotReady {
				continue
			}
			name := a.Lsp.fill(s.wait)
			t.lspOn.servers[i] = serverSlot{name: name, wait: 0}
			c, err := a.Lsp.clientFor(name, root)
			if err != nil {
				a.Status.Fail(err)
			}
			if c != nil {
				c.DidOpen(t.Buf.Path, t.Lang.ID(), t.Buf.Text(), t.Buf.Version+1)
			}
		}
	}
}

// waitsForServer reports whether one of t's server slots is still waiting.
func (t *Tab) waitsForServer() bool {
	for _, s := range t.lspOn.servers {
		if s.wait != slotReady {
			return true
		}
	}
	return false
}
