package state_test

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// paneTab is a tab with the text src.
func paneTab(src string) *desk.Tab {
	b := buffer.New()
	b.Lines = nil
	for l := range strings.SplitSeq(src, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return desk.NewTab(b)
}

// diffPanes is the panes of the diff dv of t that g lays out, as they are in view.
func diffPanes(a *editor, t *desk.Tab, dv *desk.DiffView, g frame.DiffGeom) []shape.Pane {
	d := a.Panes().Diff(t, dv)
	return d.Panes(g, d.InView(g))
}

// textPane is the pane of the text of t, w columns wide and h rows high.
func textPane(a *editor, t *desk.Tab, w, h int) shape.Pane {
	s := a.Panes().Text(t)
	return s.Pane(w, h, s.InView(h))
}
