package lsp

import (
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Manager starts language servers on demand and keeps their diagnostics.
type Manager struct {
	Cfg     *settings.Config
	root    string
	clients map[string]*Client // key: server name + "\x00" + root
	failed  map[string]bool
	events  chan Event
	Diags   map[string]map[string][]lspdata.Diagnostic // path -> server -> diags

	tsgo tsgoState // the command of tsgo (tsgo.go)
	// Env is how tsgo is looked for, and Launch starts a server; the tests
	// replace them.
	Env    TSGoEnv
	Launch func(s *settings.Server, root string, events chan<- Event) (*Client, error)
}

// NewManager is a manager with no server running, for the files under root.
func NewManager(cfg *settings.Config, root string) *Manager {
	m := Manager{
		Cfg:     cfg,
		root:    root,
		clients: map[string]*Client{},
		failed:  map[string]bool{},
		events:  make(chan Event, 256),
		Diags:   map[string]map[string][]lspdata.Diagnostic{},
		tsgo:    tsgoState{resolved: false, path: "", running: false, cancel: nil, gen: 0},
		Env:     defaultTSGoEnv(),
		Launch:  Start,
	}
	return &m
}

// Events is where the servers send what they have to say.
func (m *Manager) Events() <-chan Event { return m.events }

// RootOf is the folder the servers for the file at path, of language l, start
// in. It can change while the file is open (cargo writes the first Cargo.lock),
// so whoever opens the file asks once and keeps the answer: another root is
// another server, which was not told of the file.
func (m *Manager) RootOf(l *settings.Language, path string) string { return l.FindRoot(path, m.root) }

// Clients returns the running clients of slots in root (RootOf), starting them
// if needed. Errors (e.g. server binary missing) are returned once per server.
// A slot still waiting has no client.
func (m *Manager) Clients(root string, slots []Slot) ([]*Client, []error) {
	var out []*Client
	var errs []error
	for _, s := range slots {
		if s.Waiting() {
			continue
		}
		c, err := m.clientFor(s.Name, root)
		if err != nil {
			errs = append(errs, err)
		}
		if c != nil {
			out = append(out, c)
		}
	}
	return out, errs
}

// clientFor returns the running server name for root, starting it if needed.
// The error is returned only the first time it fails; after that it is nil,
// as is the client.
func (m *Manager) clientFor(name, root string) (*Client, error) {
	key := name + "\x00" + root
	if c, ok := m.clients[key]; ok {
		return c, nil
	}
	if m.failed[key] {
		return nil, nil
	}
	s := m.Cfg.Servers[name]
	if s == nil {
		m.failed[key] = true
		return nil, msg.Err1(dict.Dict.LSPNoConfig, name)
	}
	if name == tsgoServer && !s.CommandChosen && m.tsgo.path != "" {
		found := *s
		found.Command = m.tsgo.path
		s = &found
	}
	c, err := m.Launch(s, root, m.events)
	if err != nil {
		m.failed[key] = true
		return nil, err
	}
	m.clients[key] = c
	return c, nil
}

// Running is the names of the servers of slots that run in root (RootOf),
// joined with commas; "…" follows one that is not ready yet. It starts none.
func (m *Manager) Running(root string, slots []Slot) string {
	var names []string
	for _, s := range slots {
		if s.Waiting() {
			continue // not shown until it is chosen
		}
		if c, ok := m.clients[s.Name+"\x00"+root]; ok {
			select {
			case <-c.Ready():
				names = append(names, s.Name)
			default:
				names = append(names, s.Name+"…")
			}
		}
	}
	return strings.Join(names, ",")
}

// Diagnosed keeps the diagnostics that e, an Event with a URI, brings.
func (m *Manager) Diagnosed(e Event) {
	p := lspdata.Path(e.URI)
	if m.Diags[p] == nil {
		m.Diags[p] = map[string][]lspdata.Diagnostic{}
	}
	m.Diags[p][e.Server] = e.Diagnostics
}

// Diagnostics is the diagnostics of the file at path from all servers, from top
// to bottom.
func (m *Manager) Diagnostics(path string) []lspdata.Diagnostic {
	var out []lspdata.Diagnostic
	for _, ds := range m.Diags[path] {
		out = append(out, ds...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Range.Start, out[j].Range.Start
		return a.Line < b.Line || (a.Line == b.Line && a.Character < b.Character)
	})
	return out
}

// StopAll stops the servers.
func (m *Manager) StopAll() {
	for _, c := range m.clients {
		c.Stop()
	}
}

// Restart stops the servers and forgets what was known of them, their
// diagnostics and the command of tsgo included. They start again on demand.
func (m *Manager) Restart() {
	m.StopAll()
	m.clients = map[string]*Client{}
	m.failed = map[string]bool{}
	m.Diags = map[string]map[string][]lspdata.Diagnostic{}
	m.forgetTSGo()
}
