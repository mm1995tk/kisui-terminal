package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
)

// A server's answer draws its colors over chroma's (the arrival of the reply
// is the only thing core does here; the colors are syntax's).
func TestSemanticReply(t *testing.T) {
	tb := paneTab("var x int")
	tb.Hl = syntax.NewHighlighter("a.go")
	a := newCoreWithText(t, "x\n")
	a.tabs.Add(tb)
	lexed(a)
	lines := tb.Hl.SemanticAsked(tb.Buf)
	if tb.Hl.SemanticBehind(tb.Buf) {
		t.Error("asked again while a request is under way")
	}
	a.HandleEvent(SemanticMsg{H: tb.Hl, Lines: lines, Ok: true, Roles: lspui.SemanticRoles(lines, []lspdata.SemanticToken{{
		Line:      0,
		StartChar: 4,
		Length:    1,
		Type:      "function",
		Modifiers: nil,
	}})})
	if c := tb.Hl.Colors(tb.Buf); c[0][4] != theme.Current().Syntax.Function || c[0][0] == "" {
		t.Errorf("colors = %q", c)
	}
}

// An image tab has no highlighter; asking for semantic tokens must skip it.
func TestSemanticTabsSkipsImageTab(t *testing.T) {
	a := newCoreAt(t.TempDir(), "")
	a.addTab(NewImageTab(picture.Load("x.png")))
	if got := a.SemanticTabs(); got != nil {
		t.Errorf("SemanticTabs() = %v, want nil", got)
	}
}
