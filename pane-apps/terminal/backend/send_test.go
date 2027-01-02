package backend_test

import (
	"encoding/base64"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/input"
)

// 入力を読まないプログラムで PTY が詰まったら、待ち続けずに理由を付けて断る。GUI の term.input は、その期限で
// 失敗せず、読まれるまで待つ（TestInputOutlivesSendDeadline）。終わったペインには送らない。
func TestSendStuckAndEnded(t *testing.T) {
	h := newHostShortSend(t)
	tm := h.start(t, "t1", "-c", "stty -icanon -echo; echo READY; exec sleep 300")
	waitFor(t, "ready", func() bool { return strings.Contains(h.output("t1"), "READY") })
	big := strings.Repeat("a", input.MaxText)
	var stuck error
	for range 16 {
		if stuck = tm.Input.Text(big); stuck != nil {
			break
		}
	}
	if stuck == nil || !strings.Contains(stuck.Error(), "does not read") {
		t.Fatalf("a stuck pane: %v", stuck)
	}
	tm.End()
	waitFor(t, "exit", func() bool { return h.exited("t1") })
	if err := tm.Input.Keys([]string{"enter"}); err == nil || !strings.Contains(err.Error(), "has ended") {
		t.Fatalf("an ended pane: %v", err)
	}
}

// newHostShortSend は、読まれない PTY に書くのを 0.3 秒であきらめる newHost。
func newHostShortSend(t *testing.T) *host {
	t.Helper()
	return serve(t, slog.New(slog.DiscardHandler), backend.SpecWith(backend.Waits{Ack: 3 * time.Second, SendWrite: 300 * time.Millisecond, ReadScreen: 5 * time.Second}))
}

// kisui pane send が付けた書きの期限に GUI の書き（term.input）が当たっても、失敗せずに読まれるまで待つ。
func TestInputOutlivesSendDeadline(t *testing.T) {
	h := newHostShortSend(t)
	read := filepath.Join(t.TempDir(), "read")
	tm := h.start(t, "t1", "-c", "stty raw -echo; echo READY; while [ ! -e '"+read+"' ]; do sleep 0.05; done; exec cat")
	waitFor(t, "ready", func() bool { return strings.Contains(h.output("t1"), "READY") })
	stuck := func() bool {
		err := tm.Input.Text(strings.Repeat("a", input.MaxText))
		return err != nil && strings.Contains(err.Error(), "does not read")
	}
	waitFor(t, "the PTY to be full", stuck)
	gui := strings.Repeat("g", 64<<10) + "END" // PTY に少し空きがあっても、入りきらない長さ
	done := make(chan error, 1)
	go func() {
		_, err := h.request("term.input", map[string]any{"termId": "t1", "data": base64.StdEncoding.EncodeToString([]byte(gui))})
		done <- err
	}()
	time.Sleep(50 * time.Millisecond) // GUI が書き始める
	if !stuck() {
		t.Fatal("the PTY is not full")
	}
	select {
	case err := <-done:
		t.Fatalf("term.input gave up on the deadline of send: %v", err)
	default:
	}
	if err := os.WriteFile(read, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h.ackUntil(t, "t1", "gEND")
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// 送った文字は Enter まで打たれ、改行（CRLF も）は Enter になる。Ctrl+C で前面のコマンドが止まる。
func TestSendRunsCommands(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1")
	send := func(text string) {
		t.Helper()
		if err := tm.Input.Text(text); err != nil {
			t.Fatal(err)
		}
	}
	send("echo a-$((1+1))\necho b-$((2+2))\r\necho c-$((5+5))")
	waitFor(t, "three lines", func() bool {
		out := h.output("t1")
		return strings.Contains(out, "a-2") && strings.Contains(out, "b-4") && strings.Contains(out, "c-10")
	})
	send("sleep 30; echo not-stopped")
	waitFor(t, "sleep in the foreground", func() bool { return busy(tm) })
	if err := tm.Input.Keys([]string{"ctrl+c"}); err != nil {
		t.Fatal(err)
	}
	send("echo after-$((3+3))")
	waitFor(t, "the shell after ctrl+c", func() bool { return strings.Contains(h.output("t1"), "after-6") })
}

// 打てない文字・知らないキー・多すぎるものは、何も送らずに断る。
func TestSendRefuses(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1")
	for text, want := range map[string]error{
		"a\x1b[201~b":                        input.ErrControl,
		"a\rb":                               input.ErrControl,
		"\xff":                               input.ErrInvalid,
		strings.Repeat("a", input.MaxText+1): input.ErrTooLong,
	} {
		if err := tm.Input.Text(text); !errors.Is(err, want) {
			t.Errorf("SendText(%.20q) = %v, want %v", text, err, want)
		}
	}
	for _, c := range []struct {
		keys []string
		want error
	}{
		{keys: nil, want: input.ErrNoKeys},
		{keys: []string{"esc", "hyper+x"}, want: input.ErrUnknownKey},
		{keys: slices.Repeat([]string{"esc"}, input.MaxKeys+1), want: input.ErrTooManyKeys},
	} {
		if err := tm.Input.Keys(c.keys); !errors.Is(err, c.want) {
			t.Errorf("SendKeys(%.3q) = %v, want %v", c.keys, err, c.want)
		}
	}
}

// bracketed paste を有効にしたプログラムには、文字を貼り付けとして送る。
func TestSendBracketedPaste(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1", "-c", `stty -echo; printf '\033[?2004hREADY\n'; exec od -c`)
	waitFor(t, "ready", func() bool { return strings.Contains(h.output("t1"), "READY") })
	if err := tm.Input.Text("x"); err != nil {
		t.Fatal(err)
	}
	if err := tm.Input.Keys([]string{"ctrl+d"}); err != nil {
		t.Fatal(err)
	}
	// od -c は ESC を 033 と書く。Enter（CR）は端末が改行にする（icrnl）
	waitFor(t, "the paste", func() bool {
		s := strings.Join(strings.Fields(h.output("t1")), " ")
		return strings.Contains(s, "033 [ 2 0 0 ~ x 033 [ 2 0 1 ~ \\n")
	})
}
