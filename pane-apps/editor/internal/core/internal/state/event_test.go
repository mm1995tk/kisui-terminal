package state_test

import (
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
)

// The core answers an Event with Effects and never touches bubbletea.
func TestWatchTickEffects(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	effs := a.HandleEvent(event.WatchTick{})
	var timer *event.StartTimer
	for _, e := range effs {
		if st, ok := e.(event.StartTimer); ok {
			timer = &st
		}
	}
	if timer == nil || timer.After != time.Second {
		t.Fatalf("WatchTick must schedule the next one: %#v", effs)
	}
	if _, ok := timer.Fire.(event.WatchTick); !ok {
		t.Fatalf("timer fires %T", timer.Fire)
	}
}

// onlyOf is the effects of effs that are a T.
func onlyOf[T event.Effect](effs []event.Effect) []T {
	var out []T
	for _, e := range effs {
		if e, ok := e.(T); ok {
			out = append(out, e)
		}
	}
	return out
}

func TestStaleHoldScrollTickIsDropped(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	if effs := a.HandleEvent(event.HoldScrollTick{Seq: inside(a).EditKeys.ScrollSeq() + 1}); len(effs) != 0 {
		t.Fatalf("stale tick produced %#v", effs)
	}
}

// A server's own event is handled and the next one is asked for in the same
// answer, so none is missed while the core works.
func TestLSPServerEventAsksForTheNext(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	effs := a.HandleEvent(event.LspEventMsg(lsp.Event{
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
	first := onlyOf[event.WaitLSP](a.Begin())
	for _, e := range effs {
		if w, ok := e.(event.WaitLSP); ok && len(first) == 1 && w.From == first[0].From {
			waits++
		}
	}
	if waits != 1 {
		t.Fatalf("want one WaitLSP, got %#v", effs)
	}
}
