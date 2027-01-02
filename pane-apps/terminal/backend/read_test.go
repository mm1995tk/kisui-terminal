package backend_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend"
)

// 画面の状態が届いた出力に追いつかないまま待つ時間が過ぎたら、断る。
func TestReadScreenTimeout(t *testing.T) {
	h := serve(t, slog.New(slog.DiscardHandler), backend.SpecWith(backend.Waits{Ack: time.Second, SendWrite: time.Second, ReadScreen: time.Nanosecond}))
	if _, err := h.start(t, "t1").Screen.Read(0); err == nil || !strings.Contains(err.Error(), "t1 is not ready") {
		t.Fatalf("read = %v, want the error of not ready", err)
	}
}

// 画面を字で返す。色と行末の空白は入らず、lines で scrollback を遡る。
func TestReadScreen(t *testing.T) {
	h := newHost(t)
	// 24 行のペインに 40 行と、色の付いた行（行末に空白）を出す
	tm := h.start(t, "t1", "-c", `i=1; while [ $i -le 40 ]; do echo line$i; i=$((i+1)); done; printf '\033[31mred\033[0m   \n'; sleep 30`)
	read := func(lines int) string {
		t.Helper()
		s, err := tm.Screen.Read(lines)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	var screen string
	waitFor(t, "the output on the screen", func() bool { screen = read(0); return strings.Contains(screen, "red") })
	if !strings.HasSuffix(screen, "line40\nred\n") || strings.Contains(screen, "\x1b") {
		t.Errorf("the screen: %q", screen)
	}
	if strings.Contains(screen, "line1\n") {
		t.Errorf("the screen without lines has the scrollback: %q", screen)
	}
	if all := read(100); !strings.HasPrefix(all, "line1\nline2\n") || !strings.HasSuffix(all, "line40\nred\n") {
		t.Errorf("100 more lines: %q", all)
	}
	if n := strings.Count(read(2), "\n") - strings.Count(screen, "\n"); n != 2 {
		t.Errorf("2 more lines gave %d", n)
	}
	if _, err := tm.Screen.Read(-1); err == nil || !strings.Contains(err.Error(), "negative") {
		t.Errorf("negative lines: %v", err)
	}
}
