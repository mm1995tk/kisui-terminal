package language

import (
	"maps"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// State is the language servers and what is shown of them.
type State struct {
	servers *lsp.Manager
	root    string
	popups  lspui.State // the hover, the completion list, the signature help and the project's symbols
	symbols *lsp.Client // the server that the list of the project's symbols asks
}

// New is the language servers for the files under root, none of them running yet.
func New(cfg *settings.Config, root string) State {
	return State{servers: lsp.NewManager(cfg, root), root: root, popups: lspui.NewState(), symbols: nil}
}

// Popups is what is shown of the language servers.
func (s *State) Popups() *lspui.State { return &s.popups }

// Events is where the servers send what they have to say (TakeEvent).
func (s *State) Events() <-chan lsp.Event { return s.servers.Events() }

// Diagnostics is the diagnostics of the file at path, from top to bottom.
func (s *State) Diagnostics(path string) []lspdata.Diagnostic { return s.servers.Diagnostics(path) }

// Diagnosed is the files that servers have sent diagnostics of, sorted.
func (s *State) Diagnosed() []string { return slices.Sorted(maps.Keys(s.servers.Diags)) }

// Running is the running servers of t as the status line shows them.
func (s *State) Running(t *desk.Tab) string {
	if !t.IsText() || t.Lang() == nil {
		return ""
	}
	return s.servers.Running(t.Root(), t.Servers())
}

// Configure makes cfg the settings that a file opened from now on gets its servers from.
func (s *State) Configure(cfg *settings.Config) { s.servers.Cfg = cfg }

// Restart stops the servers and forgets what they said. The open files have to be
// attached again.
func (s *State) Restart() { s.servers.Restart() }

// Stop stops the servers for good.
func (s *State) Stop() { s.servers.StopAll() }

// ---- what shows of an answer in the file that is shown ----

// text is the text of t, or nil when it holds none.
func text(t *desk.Tab) *buffer.Buffer {
	if !t.IsText() {
		return nil
	}
	return t.Buf
}

// Completing reports whether the completion list is open and can be used on the file
// that d shows.
func (s *State) Completing(d *desk.State) bool { return s.popups.Completing(text(d.CurText())) }

// CompletionKey hands key to the completion list over the file that d shows. handled is
// false when the key is not for it.
func (s *State) CompletionKey(d *desk.State, key string) (outs []lspui.Outcome, handled bool) {
	return s.popups.CompletionKey(key, text(d.CurText()))
}

// PickCompletion accepts the candidate at row of the completion list over the file that d
// shows.
func (s *State) PickCompletion(d *desk.State, row int) (in lspui.Insert, ok bool) {
	return s.popups.PickCompletion(row, text(d.CurText()))
}

// SignatureShown reports whether the signature help is open and still belongs to the row
// of the cursor.
func (s *State) SignatureShown(d *desk.State) bool {
	t := d.CurText()
	return t != nil && !d.FullPreview(t) && s.popups.Sig().On(t.Buf)
}

// HoverShown reports whether the hover popup is on the screen. The completion list takes
// its place.
func (s *State) HoverShown(d *desk.State) bool {
	t := d.CurText()
	return s.popups.Hover().Open() && t != nil && !d.FullPreview(t) && !s.Completing(d)
}

// PlaceLeft closes what hangs from the cursor, which goes to another place, and drops
// what was asked for there.
func (s *State) PlaceLeft() {
	s.popups.CloseCompletion()
	s.popups.Hover().Close()
	s.popups.Hover().StaleMouse() // a hover the pointer asked for and not answered yet is for there too
	s.popups.Sig().Close()
}
