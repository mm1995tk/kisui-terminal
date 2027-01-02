package msg_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

func TestZeroAndLiteral(t *testing.T) {
	if !(msg.Msg{}).IsZero() || !msg.S("").IsZero() || msg.S("a").IsZero() || msg.T(dict.Dict.Copied).IsZero() {
		t.Error("IsZero")
	}
	if got, want := msg.S("a").Add("b", msg.S("c"), msg.T(dict.Dict.Copied)).String(), "abc"+dict.Current().Copied(); got != want {
		t.Errorf("Add = %q, want %q", got, want)
	}
	// text added to text stays one part, so a streamed reply does not nest
	var m msg.Msg
	for range 100 {
		m = m.Add("x")
	}
	if want := msg.S(strings.Repeat("x", 100)); !reflect.DeepEqual(m, want) {
		t.Errorf("grown a chunk at a time = %#v, want %#v", m, want)
	}
}

// The language is the one selected when the message is shown, not when it was made.
func TestTheLanguageIsChosenWhenShown(t *testing.T) {
	m := msg.T1(dict.Dict.EditingYanked, 3).Add(" ", msg.Err(dict.Dict.Copied))
	for _, l := range []dict.Lang{dict.Ja, dict.En} {
		dicttest.Select(t, l)
		if got, want := m.String(), dict.New(l).EditingYanked(3)+" "+dict.New(l).Copied(); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
	}
}

func TestErrorWrapsItsErrorValues(t *testing.T) {
	base := errors.New("boom")
	err := msg.Err2(dict.Dict.LSPInitFail, "x", base)
	if !errors.Is(err, base) {
		t.Error("errors.Is does not see through the message")
	}
	if got := msg.Of(err); !dicttest.Is(got, dict.Dict.LSPInitFail) {
		t.Errorf("Of = %v", got)
	}
	if got := msg.Of(base); got.String() != "boom" {
		t.Errorf("Of(plain error) = %v", got)
	}
	if !msg.Of(nil).IsZero() {
		t.Error("Of(nil)")
	}
}
