package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
)

func TestSignatureOverlay(t *testing.T) {
	a := newCoreWithText(t, "f(a, b)\n")
	a.CurText().Buf.Cur.Col = 2
	signatureHelp := lspdata.SignatureHelp{Label: "f(a int, b string)", ParamStart: 9, ParamEnd: 17}
	a.HandleEvent(signatureMsg{Asked: a.LspUI.Sig.Ask(a.CurText().Buf, true), Help: &signatureHelp})
	ov := a.LspUI.Sig.Overlay()
	if ov.Kind != popup.OverlaySignature || ov.Pane != a.CurText().Path() || ov.At == nil || *ov.At != (buffer.Pos{Row: 0, Col: 2}) || len(ov.Lines) != 1 {
		t.Fatalf("overlay = %+v", ov)
	}
	sp := ov.Lines[0].Spans
	if len(sp) != 3 || sp[0].Text != "f(a int, " || sp[1].Text != "b string" || sp[1].Style != style.StylePaletteHi || sp[2].Text != ")" {
		t.Fatalf("spans = %+v", sp)
	}
}
