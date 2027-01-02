package agentlink

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// context.go tells an agent the place in a file that the person is at.

// Diagnoses is what the language servers found in the files.
type Diagnoses interface {
	// Diagnosed is the files that have diagnostics.
	Diagnosed() []string
	// Diagnostics is those of the file at path.
	Diagnostics(path string) []lspdata.Diagnostic
}

// SendContext tells a connected Claude Code about the current selection; when there is
// none, it opens the preview of the context to paste.
func (s *State) SendContext(d *desk.State, found Diagnoses) []Outcome {
	if s.single {
		return nil
	}
	if s.connected() {
		if sel, ok := ide.SelectionOf(shownBuf(d)); ok {
			return []Outcome{s.mention(sel)}
		}
	}
	b := shownBuf(d)
	if b == nil || b.Path == "" {
		return []Outcome{failed(msg.T(dict.Dict.AgentContextSaveFirst))}
	}
	s.agent.OfferContext(agent.PlaceIn(b, s.rel(b.Path), found.Diagnostics(b.Path)).Text())
	return nil
}

// ContextKey is a key pressed while the preview is open: Enter pastes, Esc cancels.
func (s *State) ContextKey(k keys.Key) []Outcome { return s.did(s.agent.ContextKey(k)) }

// ContextRows is how many rows of text the preview shows on a screen of h rows: its box
// takes at most the height of the screen less 4 rows (at least 4), of which a title row, a
// position row and a border are not text.
func ContextRows(h int) int { return max(1, max(4, h-4)-3) }

// mention tells the connected Claude Code about sel (or the cursor's line), so that it can
// refer to it.
func (s *State) mention(sel ide.Selection) Outcome {
	start, end := sel.MentionRange()
	s.server.Notify("at_mentioned", map[string]any{
		"filePath":  sel.FilePath,
		"lineStart": start,
		"lineEnd":   end,
	})
	return said(msg.T1(dict.Dict.IDESent, s.rel(sel.FilePath)))
}
