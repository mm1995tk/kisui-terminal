package ask_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

// question is a question whose answers do "<name> yes" and "<name> no".
func question(name string, discards bool) ask.Question[string] {
	return ask.Question[string]{
		Prompt: msg.S(name), Yes: msg.S("Do"), No: msg.S("Keep"),
		OnYes: name + " yes", OnNo: name + " no", Discards: discards,
	}
}

// asked is the prompt of the question to answer now.
func asked(s *ask.State[string]) string {
	if q := s.Current(); q != nil {
		return q.Prompt.String()
	}
	return ""
}

func TestAnswer(t *testing.T) {
	for key, want := range map[string]string{
		"y": "close yes", "Y": "close yes",
		"n": "close no", "N": "close no", "esc": "close no", "ctrl+c": "close no",
		"enter": "", "q": "", "ctrl+q": "",
	} {
		var s ask.State[string]
		s.Open(question("close", false))
		do, ok := s.Answer(key)
		if do != want || ok != (want != "") || s.Asking() == ok {
			t.Errorf("%s: does %q, answered %v, still asked %v", key, do, ok, s.Asking())
		}
	}
	var s ask.State[string]
	if do, ok := s.Answer("y"); ok {
		t.Errorf("nothing is asked, but y does %q", do)
	}
}

// The question before quitting is answered first, and what was asked before it is
// there again.
func TestLeavingIsBeforeTheOthers(t *testing.T) {
	var s ask.State[string]
	s.Open(question("delete", false))
	s.OpenLeaving(question("quit", true))
	if asked(&s) != "quit" || !s.Leaving() || !s.Asking() {
		t.Fatalf("asked %q", asked(&s))
	}
	if do, _ := s.Answer("n"); do != "quit no" || asked(&s) != "delete" || s.Leaving() {
		t.Fatalf("n does %q, then asked %q", do, asked(&s))
	}
	if do, _ := s.Answer("y"); do != "delete yes" || asked(&s) != "" {
		t.Fatalf("y does %q, then asked %q", do, asked(&s))
	}
}

func TestMayDiscard(t *testing.T) {
	refusal := msg.S("2 unsaved, :q! discards")
	for name, c := range map[string]struct {
		do   func(s *ask.State[string])
		want bool
	}{
		"nothing":                       {do: func(*ask.State[string]) {}, want: false},
		"a question that loses changes": {do: func(s *ask.State[string]) { s.Open(question("close", true)) }, want: true},
		"a question about a file":       {do: func(s *ask.State[string]) { s.Open(question("delete", false)) }, want: false},
		"kept":                          {do: func(s *ask.State[string]) { s.Open(question("close", true)); s.Answer("n") }, want: false},
		"quitting":                      {do: func(s *ask.State[string]) { s.OpenLeaving(question("quit", true)) }, want: true},
		"refused":                       {do: func(s *ask.State[string]) { s.Refuse(refusal); s.Settle(refusal, false) }, want: true},
		"its message is gone":           {do: func(s *ask.State[string]) { s.Refuse(refusal); s.Settle(msg.S(""), false) }, want: false},
		"on the way to the keys":        {do: func(s *ask.State[string]) { s.Refuse(refusal); s.Settle(msg.S(""), true) }, want: true},
		"the window asks":               {do: func(s *ask.State[string]) { s.InWindow(true) }, want: true},
		"the window has the answer":     {do: func(s *ask.State[string]) { s.InWindow(true); s.InWindow(false) }, want: false},
		"ending":                        {do: func(s *ask.State[string]) { s.Leave() }, want: true},
	} {
		var s ask.State[string]
		if c.do(&s); s.MayDiscard() != c.want {
			t.Errorf("%s: %v, want %v", name, s.MayDiscard(), c.want)
		}
	}
}

// What an agent made the editor ask is taken back, and what the person was asked
// before is not.
func TestWithdraw(t *testing.T) {
	var s ask.State[string]
	s.Open(question("delete", false))
	b := s.Mark()
	if s.Withdraw(b) || asked(&s) != "delete" {
		t.Fatalf("nothing was asked since, but now asked %q", asked(&s))
	}
	s.OpenLeaving(question("quit", true))
	s.Refuse(msg.S("refused"))
	if !s.Withdraw(b) || asked(&s) != "delete" || s.MayDiscard() {
		t.Errorf("asked %q, may discard %v", asked(&s), s.MayDiscard())
	}
}
