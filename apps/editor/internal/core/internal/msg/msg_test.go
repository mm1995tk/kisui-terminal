package msg

import (
	"errors"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func TestZeroAndLiteral(t *testing.T) {
	if !(Msg{parts: nil}).IsZero() || !S("").IsZero() || S("a").IsZero() || T(dict.Dict.Copied).IsZero() {
		t.Error("IsZero")
	}
	if got, want := S("a").Add("b", S("c"), T(dict.Dict.Copied)).String(), "abc"+dict.Current().Copied(); got != want {
		t.Errorf("Add = %q, want %q", got, want)
	}
	// text added to text stays one part, so a streamed reply does not nest
	m := Msg{parts: nil}
	for range 100 {
		m = m.Add("x")
	}
	if len(m.parts) != 1 {
		t.Errorf("parts = %d, want 1", len(m.parts))
	}
}

// The language is the one selected when the message is shown, not when it was made.
func TestTheLanguageIsChosenWhenShown(t *testing.T) {
	m := T1(dict.Dict.EditingYanked, 3).Add(" ", Err(dict.Dict.Copied))
	for _, l := range []dict.Lang{dict.Ja, dict.En} {
		dicttest.Select(t, l)
		if got, want := m.String(), dict.New(l).EditingYanked(3)+" "+dict.New(l).Copied(); got != want {
			t.Errorf("%s: %q, want %q", l, got, want)
		}
	}
}

func TestErrorWrapsItsErrorValues(t *testing.T) {
	base := errors.New("boom")
	err := Err2(dict.Dict.LSPInitFail, "x", base)
	if !errors.Is(err, base) {
		t.Error("errors.Is does not see through the message")
	}
	if got := Of(err); !dicttest.Is(got, dict.Dict.LSPInitFail) {
		t.Errorf("Of = %v", got)
	}
	if got := Of(base); got.String() != "boom" {
		t.Errorf("Of(plain error) = %v", got)
	}
	if !Of(nil).IsZero() {
		t.Error("Of(nil)")
	}
}
