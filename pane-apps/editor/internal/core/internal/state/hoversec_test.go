package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
)

func TestHoverDiagnosticsOnly(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	inside(a).LspUI.Hover().Show("", []lspui.HoverDiag{{
		Severity: 1,
		Message:  "boom",
		Label:    "",
		Href:     "",
	}})
	if !a.Facts().HoverOpen {
		t.Fatal("a hover with only a diagnostic did not open")
	}
	if kinds := lspui.HoverKinds(*lspui.HoverPartsForTest(inside(a).LspUI).Text, inside(a).LspUI.Hover().Diagnostics()); len(kinds) != 1 || kinds[0] != lspui.HoverDiagnostic {
		t.Fatalf("kinds = %v", kinds)
	}
	eff := a.HandleKey(textKey("y"))
	if len(eff) != 1 || inside(a).LspUI.Hover().Copied() != 0 {
		t.Fatalf("copy: %v, copied %d", eff, inside(a).LspUI.Hover().Copied())
	}
	if got := inside(a).EditKeys.Register(); got != "boom" {
		t.Fatalf("clipboard = %q", got)
	}
	timer, ok := eff[0].(event.StartTimer)
	if !ok {
		t.Fatalf("copy: %v", eff)
	}
	fade, ok := timer.Fire.(event.HoverCopiedFade)
	if !ok {
		t.Fatalf("copy timer fires %T", timer.Fire)
	}
	a.HandleEvent(fade)
	if inside(a).LspUI.Hover().Copied() != -1 {
		t.Fatal("copy icon did not go back")
	}
}
