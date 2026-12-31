package lsp

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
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

// Slot is one of the servers a tab uses: a name, or a slot waiting for tsgo to
// resolve.
type Slot struct {
	Name string
	wait slotWait
}

// Waiting reports whether the slot has no server yet: Manager.Fill gives it one
// when tsgo resolves.
func (s Slot) Waiting() bool { return s.wait != slotReady }

// tsgoState is what the manager knows of tsgo's command.
type tsgoState struct {
	resolved bool
	path     string // "" when resolved and not found
	running  bool   // `tsc --version` is running
	cancel   context.CancelFunc
	gen      int // goes up at :lsp-restart; older answers are dropped
}

// TSGoEnv is how tsgo is looked for; the tests replace it.
type TSGoEnv struct {
	LookPath func(name string) (string, error)
	// Version runs `path --version` and returns what it printed. Timeout bounds
	// it.
	Version func(ctx context.Context, path string) (string, error)
	Timeout time.Duration
}

func defaultTSGoEnv() TSGoEnv {
	return TSGoEnv{LookPath: exec.LookPath, Version: runVersion, Timeout: tscVersionTimeout}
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
func autoTSGo(cfg *settings.Config, l *settings.Language) bool {
	if l.ServersChosen {
		return false
	}
	s := cfg.Servers[tsServer]
	return s != nil && !s.Customized
}

// tsgoChosen reports whether the user's own directory set tsgo's command,
// which is then used as it is.
func tsgoChosen(cfg *settings.Config) bool {
	s := cfg.Servers[tsgoServer]
	return s != nil && s.CommandChosen
}

// ServersFor returns the servers a tab of language l uses, in the order of
// l.Servers. It starts resolving tsgo when a slot needs it.
func (m *Manager) ServersFor(l *settings.Language) []Slot {
	out := make([]Slot, 0, len(l.Servers))
	for _, name := range l.Servers {
		var wait slotWait
		switch {
		case name == tsServer && autoTSGo(m.Cfg, l):
			wait = slotAutoTSGo
		case name == tsgoServer:
			wait = slotTSGo
		default:
			out = append(out, Slot{Name: name, wait: slotReady})
			continue
		}
		if tsgoChosen(m.Cfg) {
			out = append(out, Slot{Name: tsgoServer, wait: slotReady})
			continue
		}
		if !m.resolveTSGo() {
			out = append(out, Slot{Name: "", wait: wait})
			continue
		}
		out = append(out, Slot{Name: m.nameFor(wait), wait: slotReady})
	}
	return out
}

// nameFor is the name a waiting slot takes once tsgo has resolved.
func (m *Manager) nameFor(w slotWait) string {
	if w == slotAutoTSGo && m.tsgo.path == "" {
		return tsServer
	}
	return tsgoServer
}

// resolveTSGo reports whether tsgo has resolved, starting `tsc --version`
// off the main loop when it has to be run. Looking on PATH is done here, as
// Start does.
func (m *Manager) resolveTSGo() bool {
	st := &m.tsgo
	if st.resolved {
		return true
	}
	if st.running {
		return false
	}
	if p, err := m.Env.LookPath("tsgo"); err == nil {
		st.resolved, st.path = true, p
		return true
	}
	tsc, err := m.Env.LookPath("tsc")
	if err != nil {
		st.resolved, st.path = true, ""
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), m.Env.Timeout)
	st.running, st.cancel = true, cancel
	gen, version, events := st.gen, m.Env.Version, m.events
	go func() {
		defer cancel()
		out, err := version(ctx, tsc)
		path := ""
		if err == nil && ctx.Err() == nil && isGoTSC(out) {
			path = tsc
		}
		resolved := Resolved{Server: tsgoServer, Gen: gen, Path: path}
		events <- Event{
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
func (m *Manager) forgetTSGo() {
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

// Found takes the answer of `tsc --version`, which came as the Event with
// Resolved, and reports whether it is of the search under way: each waiting
// slot is then to be filled (Fill).
func (m *Manager) Found(r Resolved) bool {
	st := &m.tsgo
	if r.Gen != st.gen || !st.running {
		return false
	}
	st.running, st.cancel = false, nil
	st.resolved, st.path = true, r.Path
	return true
}

// Fill gives the waiting slot s its server, once tsgo has resolved, and starts
// it for the file at path, of language l, if needed (nil when it does not
// start).
func (m *Manager) Fill(l *settings.Language, path string, s Slot) (Slot, *Client, error) {
	name := m.nameFor(s.wait)
	c, err := m.clientFor(name, l.FindRoot(path, m.root))
	return Slot{Name: name, wait: slotReady}, c, err
}
