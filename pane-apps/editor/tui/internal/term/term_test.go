package term_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/term"
)

func TestSessionRunsShellAndReportsExit(t *testing.T) {
	s, err := term.Start(term.Options{
		Shell: "/bin/sh",
		Args:  []string{"-c", "echo $FOO-$TERM; exit 3"},
		Env:   []string{"FOO=bar"},
		Cols:  80,
		Rows:  24,
		Dir:   "",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var mu sync.Mutex
	var out strings.Builder
	err = s.Pump(func(b []byte) { mu.Lock(); out.Write(b); mu.Unlock() })
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Errorf("Pump err = %v, want exit status 3", err)
	}
	if got := out.String(); !strings.Contains(got, "bar-xterm-256color") {
		t.Errorf("output = %q", got)
	}
}

func TestSessionWriteAndResize(t *testing.T) {
	s, err := term.Start(term.Options{
		Shell: "/bin/sh",
		Args:  []string{"-c", "read x; stty size; echo got-$x"},
		Cols:  100,
		Rows:  30,
		Dir:   "",
		Env:   nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Resize(70, 20); err != nil {
		t.Fatal(err)
	}
	s.Write([]byte("hi\n"))
	var out strings.Builder
	s.Pump(func(b []byte) { out.Write(b) })
	if got := out.String(); !strings.Contains(got, "20 70") || !strings.Contains(got, "got-hi") {
		t.Errorf("output = %q", got)
	}
}

func TestStartFailsForMissingShell(t *testing.T) {
	if _, err := term.Start(term.Options{
		Shell: "/no/such/shell",
		Args:  nil,
		Dir:   "",
		Env:   nil,
		Cols:  0,
		Rows:  0,
	}); err == nil {
		t.Error("want an error")
	}
}
