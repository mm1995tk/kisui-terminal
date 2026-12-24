package shj

import (
	"os"
	"testing"
)

func TestOwnsPane(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want bool
	}{
		{env: map[string]string{"TERM": "xterm-256color"}, want: true},
		{env: map[string]string{"TMUX": "/tmp/tmux-1000/default,1,0"}, want: false},
		{env: map[string]string{"STY": "1.pts-0.host"}, want: false},
		{env: map[string]string{"ZELLIJ": "0"}, want: false},
		{env: map[string]string{"HERDR_ENV": "1"}, want: false},
	} {
		if got := ownsPane(func(k string) string { return tc.env[k] }); got != tc.want {
			t.Errorf("%v: %v", tc.env, got)
		}
	}
}

// A pipe or a file is not a terminal the editor can be shown in place of.
func TestForegroundNeedsTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if foreground(r) {
		t.Error("a pipe")
	}
}
