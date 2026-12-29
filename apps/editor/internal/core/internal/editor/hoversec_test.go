package editor

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
)

func TestHoverDiagnosticsOnly(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.LspUI.Hover.Show("", []lspui.HoverDiag{{
		Severity: 1,
		Message:  "boom",
		Label:    "",
		Href:     "",
	}})
	if a.LspUI.Hover.Text == "" {
		t.Fatal("a hover with only a diagnostic did not open")
	}
	if kinds := lspui.HoverKinds(a.LspUI.Hover.Text, a.LspUI.Hover.Diagnostics()); len(kinds) != 1 || kinds[0] != lspui.HoverDiagnostic {
		t.Fatalf("kinds = %v", kinds)
	}
	eff := a.CopyHover()
	if len(eff) != 1 || a.LspUI.Hover.Copied() != 0 {
		t.Fatalf("copy: %v, copied %d", eff, a.LspUI.Hover.Copied())
	}
	if got := a.EditKeys.Register; got != "boom" {
		t.Fatalf("clipboard = %q", got)
	}
	timer, ok := eff[0].(StartTimer)
	if !ok {
		t.Fatalf("copy: %v", eff)
	}
	fade, ok := timer.Fire.(HoverCopiedFade)
	if !ok {
		t.Fatalf("copy timer fires %T", timer.Fire)
	}
	a.HandleEvent(fade)
	if a.LspUI.Hover.Copied() != -1 {
		t.Fatal("copy icon did not go back")
	}
}
