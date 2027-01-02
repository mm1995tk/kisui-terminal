package lspui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
)

const secHover = "```go\nfunc F(a int) error\n```\n\n---\n\nF does [things](https://example.com/f) see https://example.com/x.\n"

func TestHoverSectionsSplitDiagSignatureDoc(t *testing.T) {
	diags := []lspui.HoverDiag{{Severity: 1, Message: "first\nsecond", Label: "compiler(UnusedVar)", Href: "https://example.com/u"}}
	kinds := lspui.HoverKinds(secHover, diags)
	if len(kinds) != 3 || kinds[0] != lspui.HoverDiagnostic || kinds[1] != lspui.HoverSignature || kinds[2] != lspui.HoverDoc {
		t.Fatalf("kinds = %v", kinds)
	}
	if got := lspui.HoverSectionText(secHover, diags, 0); got != "first\nsecond" {
		t.Fatalf("diag copy = %q", got)
	}
	if got := lspui.HoverSectionText(secHover, diags, 1); got != "func F(a int) error" {
		t.Fatalf("signature copy = %q", got)
	}
	if got := lspui.HoverSectionText(secHover, diags, 2); !strings.HasPrefix(got, "F does things see https://example.com/x.") {
		t.Fatalf("doc copy = %q", got)
	}
}

func TestHoverDocLinks(t *testing.T) {
	var links []string
	for _, l := range laidOut("see https://example.com/x. and [doc](https://example.com/d)", 80) {
		for _, s := range l.Spans {
			if s.Link != "" {
				links = append(links, s.Text+" "+s.Link)
			}
		}
	}
	if want := []string{"https://example.com/x https://example.com/x", "doc https://example.com/d"}; !slices.Equal(links, want) {
		t.Fatalf("links = %q, want %q", links, want)
	}
}

func TestHoverRemembersSectionKind(t *testing.T) {
	hp := closed().Hover()
	hp.Show(secHover, nil)
	if hp.Focus() != 0 {
		t.Fatalf("starts on %d", hp.Focus())
	}
	hp.NextSection()
	if hp.Focus() != 1 {
		t.Fatalf("tab -> %d", hp.Focus())
	}
	// The next popup has a diagnostic first; it still starts on the doc.
	hp.Show(secHover, []lspui.HoverDiag{{
		Severity: 2,
		Message:  "w",
		Label:    "",
		Href:     "",
	}})
	if hp.Focus() != 2 {
		t.Fatalf("new popup starts on %d, want the doc (2)", hp.Focus())
	}
	// A popup without a doc starts on its first section.
	hp.Show("```go\nfunc G()\n```", nil)
	if hp.Focus() != 0 {
		t.Fatalf("no doc: starts on %d", hp.Focus())
	}
}
