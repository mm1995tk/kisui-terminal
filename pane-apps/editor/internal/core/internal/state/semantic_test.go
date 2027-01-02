package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
)

// A server's answer draws its colors over chroma's (the arrival of the reply
// is the only thing core does here; the colors are syntax's).
func TestSemanticReply(t *testing.T) {
	tb := paneTab("var x int")
	tb.SaveAs("a.go")
	a := newCoreWithText(t, "x\n")
	inside(a).Desk.Add(tb)
	lexed(a)
	lines := tb.Syntax().SemanticAsked(tb.Buf)
	if tb.Syntax().SemanticBehind(tb.Buf) {
		t.Error("asked again while a request is under way")
	}
	a.HandleEvent(event.LSPReply{Reply: language.Semantic{H: tb.Syntax(), Lines: lines, Ok: true, Roles: lspui.SemanticRoles(lines, []lspdata.SemanticToken{{
		Line:      0,
		StartChar: 4,
		Length:    1,
		Type:      "function",
		Modifiers: nil,
	}})}})
	if c := tb.Syntax().Colors(tb.Buf); c[0][4] != theme.Current().Syntax.Function || c[0][0] == "" {
		t.Errorf("colors = %q", c)
	}
}

// An image tab has no highlighter; asking for semantic tokens must skip it.
func TestSemanticTabsSkipsImageTab(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	inside(a).Desk.Add(desk.NewImageTab(picture.Load("x.png")))
	if got := onlyOf[event.RunLSP](a.Apply(func() []event.Effect { return nil })); got != nil {
		t.Errorf("a server is asked: %v", got)
	}
}
