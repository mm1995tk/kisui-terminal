package previewing

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
)

// Media is the images and the diagrams of what is on the screen: it has them loaded and drawn,
// and keeps them for the previews.
type Media struct {
	kept    *markdown.State // what the previews share: the images and the diagrams
	command string          // the command that draws the diagrams, "" for none
	desk    *desk.State
	pulls   *pullreq.State  // the texts of the review have diagrams too
	closed  func(id uint32) // tells the UI of an image that is in no text any more
}

// NewMedia is the images and the diagrams of the current file of desk and of the review of pulls.
func NewMedia(
	kept *markdown.State, command string, desk *desk.State, pulls *pullreq.State, closed func(id uint32),
) Media {
	return Media{kept: kept, command: command, desk: desk, pulls: pulls, closed: closed}
}

// did does what the outcomes of the Markdown preview ask of the editor.
func (m Media) did(outcomes []markdown.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case markdown.Wait:
			effs = append(effs, event.StartTimer{After: o.After, Fire: event.MermaidStartMsg(o.Diagram)})
		case markdown.Draw:
			effs = append(effs, event.Async(func() event.Event { return event.MermaidDoneMsg(o.Run()) })...)
		case markdown.Load:
			effs = append(effs, event.Async(func() event.Event { return event.MdImageDoneMsg(o.Run()) })...)
		case markdown.Closed:
			m.closed(o.ID)
		}
	}
	return effs
}

// Sync starts loading the images of the visible preview and drawing the
// mermaid blocks on screen. The lists are cached per buffer version, so each
// call only does a few map lookups and a stat of each image.
func (m Media) Sync() []event.Effect {
	var images []event.Effect
	if t := m.desk.CurText(); t != nil && t.Preview().Mode() != markdown.PreviewOff {
		images = m.did(m.kept.SyncImages(t.Buf.Path, t.Preview().Images(t.Buf)))
	}
	diagrams := m.did(m.kept.SyncDiagrams(m.command, m.diagrams()))
	return event.Batch(images, diagrams)
}

// diagrams returns the mermaid blocks on screen: in the current tab's
// preview, and in an open review comment or comment editor.
func (m Media) diagrams() []string {
	var out []string
	if t := m.desk.CurText(); t != nil && t.Preview().Mode() != markdown.PreviewOff {
		out = t.Preview().Diagrams(t.Buf)
	}
	return append(append([]string(nil), out...), m.pulls.Diagrams()...)
}

// StartDiagram has a diagram drawn, unless it left the file meanwhile.
func (m Media) StartDiagram(ev event.MermaidStartMsg) []event.Effect {
	return m.did(m.kept.Due(markdown.Diagram(ev), m.command, m.diagrams()))
}

// DiagramDone keeps a drawn diagram for the preview.
func (m Media) DiagramDone(ev event.MermaidDoneMsg) { m.kept.Drawn(markdown.DiagramDone(ev)) }

// ImageDone keeps a loaded image for the preview, unless the file
// changed meanwhile.
func (m Media) ImageDone(ev event.MdImageDoneMsg) []event.Effect {
	return m.did(m.kept.Loaded(markdown.ImageDone(ev)))
}
