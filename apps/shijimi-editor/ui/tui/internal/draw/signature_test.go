package draw

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

func TestSignatureRender(t *testing.T) {
	signatureHelp := core.SignatureHelp{Label: "f(a int, b string)", ParamStart: 9, ParamEnd: 17}
	signaturePopup := core.SignaturePopup{Help: &signatureHelp}
	s := &signaturePopup
	got := Signature(s.Overlay(), 80)
	if len(got) != 1 || ansi.Strip(got[0]) != " f(a int, b string) " {
		t.Errorf("render = %q", got)
	}
	if w := ansi.StringWidth(Signature(s.Overlay(), 10)[0]); w != 10 {
		t.Errorf("narrow width = %d, want 10", w)
	}
	s.Help.ParamStart, s.Help.ParamEnd = -1, -1
	if !strings.Contains(ansi.Strip(Signature(s.Overlay(), 80)[0]), "f(a int") {
		t.Errorf("no active parameter should still render")
	}
}

func TestSignaturePos(t *testing.T) {
	a := Area{X: 10, Y: 2, W: 0, H: 20}
	box := []string{"abc"}
	if x, y := SignaturePos(a, 80, 30, 8, box); x != 30 || y != 7 {
		t.Errorf("above cursor: %d,%d", x, y)
	}
	if _, y := SignaturePos(a, 80, 30, 2, box); y != 3 {
		t.Errorf("top row should go below: y=%d", y)
	}
}
