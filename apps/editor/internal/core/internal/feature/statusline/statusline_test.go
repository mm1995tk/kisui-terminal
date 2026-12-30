package statusline

import (
	"errors"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
)

func TestTheMessageAndItsKindChangeTogether(t *testing.T) {
	var s State
	for _, c := range []struct {
		name string
		do   func()
		text string
		bad  bool
	}{
		{name: "an error", do: func() { s.Fail(errors.New("no")) }, text: "no", bad: true},
		{name: "a message after it", do: func() { s.Info(msg.S("saved")) }, text: "saved", bad: false},
		{name: "nothing to warn of", do: func() { s.WarnConfig([]config.Problem{}) }, text: "saved", bad: false},
		{name: "an error said", do: func() { s.Say(msg.S("refused"), true) }, text: "refused", bad: true},
		{name: "nothing", do: s.Clear, text: "", bad: false},
	} {
		if c.do(); s.Msg().String() != c.text || s.Bad() != c.bad {
			t.Errorf("%s: %q, error %v", c.name, s.Msg(), s.Bad())
		}
	}
}
