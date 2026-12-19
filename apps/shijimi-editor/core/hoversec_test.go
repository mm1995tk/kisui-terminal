package core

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
	ls := parseHover("see https://example.com/x. and [doc](https://example.com/d)")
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
	a := newCoreWithText(t, "x\n")
	a.Hover.show(secHover, nil)
	if a.Hover.Focus() != 0 {
		t.Fatalf("starts on %d", a.Hover.Focus())
	}
	a.Hover.NextSection()
	if a.Hover.Focus() != 1 {
		t.Fatalf("tab -> %d", a.Hover.Focus())
	}
	// The next popup has a diagnostic first; it still starts on the doc.
	a.Hover.show(secHover, []HoverDiag{{
		Severity: 2,
		Message:  "w",
		Label:    "",
		Href:     "",
	}})
	if a.Hover.Focus() != 2 {
		t.Fatalf("new popup starts on %d, want the doc (2)", a.Hover.Focus())
	}
	// A popup without a doc starts on its first section.
	a.Hover.show("```go\nfunc G()\n```", nil)
	if a.Hover.Focus() != 0 {
		t.Fatalf("no doc: starts on %d", a.Hover.Focus())
	}
}

func TestHoverDiagnosticsOnly(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Hover.show("", []HoverDiag{{
		Severity: 1,
		Message:  "boom",
		Label:    "",
		Href:     "",
	}})
	if a.Hover.Text == "" {
		t.Fatal("a hover with only a diagnostic did not open")
	}
	if kinds := HoverKinds(a.Hover.Text, a.Hover.Diagnostics()); len(kinds) != 1 || kinds[0] != HoverDiagnostic {
		t.Fatalf("kinds = %v", kinds)
	}
	if eff := a.CopyHover(); len(eff) != 1 || a.Hover.Copied() != 0 {
		t.Fatalf("copy: %v, copied %d", eff, a.Hover.Copied())
	}
	if got := a.Clipboard; got != "boom" {
		t.Fatalf("clipboard = %q", got)
	}
	a.Hover.copiedFaded(HoverCopiedFade{seq: a.Hover.sec.copiedSeq})
	if a.Hover.Copied() != -1 {
		t.Fatal("copy icon did not go back")
	}
}
