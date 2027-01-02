package statusline_test

import (
	"errors"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

func TestTheMessageAndItsKindChangeTogether(t *testing.T) {
	var s statusline.State
	for _, c := range []struct {
		name string
		do   func()
		text string
		bad  bool
	}{
		{name: "an error", do: func() { s.Fail(errors.New("no")) }, text: "no", bad: true},
		{name: "a message after it", do: func() { s.Info(msg.S("saved")) }, text: "saved", bad: false},
		{name: "nothing to warn of", do: func() { s.WarnConfig([]settings.Problem{}) }, text: "saved", bad: false},
		{name: "an error said", do: func() { s.Say(msg.S("refused"), true) }, text: "refused", bad: true},
		{name: "nothing", do: s.Clear, text: "", bad: false},
	} {
		if c.do(); s.Msg().String() != c.text || s.Bad() != c.bad {
			t.Errorf("%s: %q, error %v", c.name, s.Msg(), s.Bad())
		}
	}
}

// A message about a text goes with it; any other stays, also one that takes its place.
func TestAMessageAboutATextGoesWithIt(t *testing.T) {
	a, b := buffer.New().Doc, buffer.New().Doc
	var s statusline.State
	s.About(a, msg.S("1 / 2"))
	if s.Settle(a); s.Msg().String() != "1 / 2" {
		t.Errorf("in the text it is about: %q", s.Msg())
	}
	if s.Settle(b); !s.Msg().IsZero() {
		t.Errorf("in another text: %q", s.Msg())
	}
	s.About(a, msg.S("1 / 2"))
	if s.Settle(nil); !s.Msg().IsZero() {
		t.Errorf("in no text: %q", s.Msg())
	}
	s.About(a, msg.S("1 / 2"))
	s.Info(msg.S("saved"))
	if s.Settle(b); s.Msg().String() != "saved" {
		t.Errorf("a message about no text: %q", s.Msg())
	}
}
