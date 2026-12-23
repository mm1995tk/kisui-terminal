package lspui

import (
	"strings"
	"testing"
)

const secHover = "```go\nfunc F(a int) error\n```\n\n---\n\nF does [things](https://example.com/f) see https://example.com/x.\n"

func TestHoverSectionsSplitDiagSignatureDoc(t *testing.T) {
	diags := []HoverDiag{{Severity: 1, Message: "first\nsecond", Label: "compiler(UnusedVar)", Href: "https://example.com/u"}}
	kinds := HoverKinds(secHover, diags)
	if len(kinds) != 3 || kinds[0] != HoverDiagnostic || kinds[1] != HoverSignature || kinds[2] != HoverDoc {
		t.Fatalf("kinds = %v", kinds)
	}
	if got := HoverSectionText(secHover, diags, 0); got != "first\nsecond" {
		t.Fatalf("diag copy = %q", got)
	}
	if got := HoverSectionText(secHover, diags, 1); got != "func F(a int) error" {
		t.Fatalf("signature copy = %q", got)
	}
	if got := HoverSectionText(secHover, diags, 2); !strings.HasPrefix(got, "F does things see https://example.com/x.") {
		t.Fatalf("doc copy = %q", got)
	}
}

func TestHoverDocLinks(t *testing.T) {
	ls := parseHover("see https://example.com/x. and [doc](https://example.com/d)", false)
	var links []string
	last := ""
	for _, c := range ls[0].cells {
		if c.Link != "" && c.Link != last {
			links = append(links, c.Link)
		}
		last = c.Link
	}
	if strings.Join(links, " ") != "https://example.com/x https://example.com/d" {
		t.Fatalf("links = %v", links)
	}
}

func TestHoverRemembersSectionKind(t *testing.T) {
	hp := newHoverPopup()
	hp.Show(secHover, nil)
	if hp.Focus() != 0 {
		t.Fatalf("starts on %d", hp.Focus())
	}
	hp.NextSection()
	if hp.Focus() != 1 {
		t.Fatalf("tab -> %d", hp.Focus())
	}
	// The next popup has a diagnostic first; it still starts on the doc.
	hp.Show(secHover, []HoverDiag{{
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
