package language

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
)

// tabs.go keeps the servers told of the open files.

// clientsFor returns the running clients of the servers t is open on, starting
// them if needed, and what went wrong (lsp.Manager.Clients).
func (s *State) clientsFor(t *desk.Tab) ([]*lsp.Client, []error) {
	if !t.IsText() || t.Lang() == nil || t.Buf.Path == "" {
		return nil, nil
	}
	return s.servers.Clients(t.Root(), t.Servers())
}

// clientWith returns the first client for t that supports capability.
func (s *State) clientWith(t *desk.Tab, capability string) *lsp.Client {
	cs, _ := s.clientsFor(t)
	for _, c := range cs {
		if c.Supports(capability) {
			return c
		}
	}
	return nil
}

// Attach configures the newly opened text tab t for its language and opens it on the
// language servers. The errors are of the servers that did not start.
func (s *State) Attach(t *desk.Tab) []error {
	if !t.IsText() || t.Buf.Path == "" {
		return nil
	}
	t.Speak(s.servers.Cfg.LanguageFor(t.Buf.Path))
	if t.Lang() == nil {
		return nil
	}
	t.Serve(s.servers.RootOf(t.Lang(), t.Buf.Path), s.servers.ServersFor(t.Lang()))
	cs, errs := s.clientsFor(t)
	for _, c := range cs {
		c.DidOpen(t.Buf.Path, t.Lang().ID(), t.Buf.Text(), t.Buf.Version+1)
	}
	t.Sent()
	return errs
}

// Indent sets the indent of t as its language says, without a language server.
func (s *State) Indent(t *desk.Tab) {
	if t.IsText() {
		t.IndentAs(s.servers.Cfg.LanguageFor(t.Buf.Path))
	}
}

// Detach closes t, whose tab was closed, on its servers.
func (s *State) Detach(t *desk.Tab) {
	cs, _ := s.clientsFor(t)
	for _, c := range cs {
		c.DidClose(t.Buf.Path)
	}
}

// Sync sends didChange for the tabs edited since the last time.
func (s *State) Sync(tabs []*desk.Tab) {
	for _, t := range tabs {
		s.sync(t)
	}
}

func (s *State) sync(t *desk.Tab) {
	if !t.IsText() || t.Lang() == nil || t.IsSent() {
		return
	}
	cs, _ := s.clientsFor(t)
	text := t.Buf.Text()
	for _, c := range cs {
		c.DidChange(t.Buf.Path, text, t.Buf.Version+1)
	}
	t.Sent()
}

// Saved tells the servers that t, one of tabs, was written to its file.
func (s *State) Saved(tabs []*desk.Tab, t *desk.Tab) {
	cs, _ := s.clientsFor(t)
	s.Sync(tabs)
	for _, c := range cs {
		c.DidSave(t.Buf.Path)
	}
}

// resolved takes the answer of `tsc --version`: each of tabs with a
// waiting slot gets its server, and is opened on it with its text as it is
// now.
func (s *State) resolved(r lsp.Resolved, tabs []*desk.Tab) []Outcome {
	if !s.servers.Found(r) {
		return nil
	}
	var outs []Outcome
	for _, t := range tabs {
		if !t.IsText() || t.Lang() == nil || !t.AwaitsServer() {
			continue
		}
		// the servers it has are brought up to date first, so that its
		// version is the one sent with didOpen
		s.sync(t)
		for i, slot := range t.Servers() {
			if !slot.Waiting() {
				continue
			}
			filled, c, err := s.servers.Fill(t.Root(), slot)
			t.Filled(i, filled)
			if err != nil {
				outs = append(outs, Failed{Err: err})
			}
			if c != nil {
				c.DidOpen(t.Buf.Path, t.Lang().ID(), t.Buf.Text(), t.Buf.Version+1)
			}
		}
	}
	return outs
}
