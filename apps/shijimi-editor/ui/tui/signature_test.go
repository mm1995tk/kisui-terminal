package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

func TestSignatureRender(t *testing.T) {
	signatureHelp := core.SignatureHelp{Label: "f(a int, b string)", ParamStart: 9, ParamEnd: 17}
	signaturePopup := core.SignaturePopup{Help: &signatureHelp}
	s := &signaturePopup
	got := draw.Signature(s.Overlay(), 80)
	if len(got) != 1 || ansi.Strip(got[0]) != " f(a int, b string) " {
		t.Errorf("render = %q", got)
	}
	if w := ansi.StringWidth(draw.Signature(s.Overlay(), 10)[0]); w != 10 {
		t.Errorf("narrow width = %d, want 10", w)
	}
	s.Help.ParamStart, s.Help.ParamEnd = -1, -1
	if !strings.Contains(ansi.Strip(draw.Signature(s.Overlay(), 80)[0]), "f(a int") {
		t.Errorf("no active parameter should still render")
	}
}

func TestSignaturePos(t *testing.T) {
	l := layout{
		rightX:  10,
		editY:   2,
		editH:   20,
		top:     0,
		bodyH:   0,
		sideW:   0,
		rightW:  0,
		fullX:   0,
		fullW:   0,
		split:   false,
		otherX:  0,
		otherW:  0,
		panelY:  0,
		panelH:  0,
		statusY: 0,
	}
	box := []string{"abc"}
	if x, y := signaturePos(l, 80, 30, 8, box); x != 30 || y != 7 {
		t.Errorf("above cursor: %d,%d", x, y)
	}
	if _, y := signaturePos(l, 80, 30, 2, box); y != 3 {
		t.Errorf("top row should go below: y=%d", y)
	}
}
