package core

import (
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// The core answers an Event with Effects and never touches bubbletea.
func TestWatchTickEffects(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	effs := a.HandleEvent(WatchTick{})
	var timer *StartTimer
	for _, e := range effs {
		if st, ok := e.(StartTimer); ok {
			timer = &st
		}
	}
	if timer == nil || timer.After != watchInterval {
		t.Fatalf("WatchTick must schedule the next one: %#v", effs)
	}
	if _, ok := timer.Fire.(WatchTick); !ok {
		t.Fatalf("timer fires %T", timer.Fire)
	}
}

func TestStaleHoldScrollTickIsDropped(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	if effs := a.HandleEvent(HoldScrollTick{Seq: a.HoldSeq + 1}); len(effs) != 0 {
		t.Fatalf("stale tick produced %#v", effs)
	}
}

// A server's own event is handled and the next one is asked for in the same
// answer, so none is missed while the core works.
func TestLSPServerEventAsksForTheNext(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	effs := a.HandleEvent(LspEventMsg(lsp.Event{
		Server:      "gopls",
		Message:     "ready",
		URI:         "",
		Diagnostics: nil,
		Err:         nil,
		Edit:        nil,
		Document:    "",
		Resolved:    nil,
	}))
	var waits int
	for _, e := range effs {
		if w, ok := e.(WaitLSP); ok && w.From == a.Lsp.events {
			waits++
		}
	}
	if waits != 1 {
		t.Fatalf("want one WaitLSP, got %#v", effs)
	}
}

// A signature reply that is not for the latest request is dropped.
func TestStaleSignatureReplyIsDropped(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	a.Sig.seq = 5
	signatureHelp := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	a.HandleEvent(signatureMsg{
		tab:    a.CurText(),
		seq:    4,
		manual: true,
		help:   &signatureHelp,
		pos:    buffer.Pos{Row: 0, Col: 0},
	})
	if a.Sig.popup != nil {
		t.Fatal("stale reply opened the popup")
	}
	signatureHelp2 := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	a.HandleEvent(signatureMsg{
		tab:    a.CurText(),
		seq:    5,
		manual: true,
		help:   &signatureHelp2,
		pos:    buffer.Pos{Row: 0, Col: 0},
	})
	if a.Sig.popup == nil {
		t.Fatal("current reply was dropped")
	}
}
