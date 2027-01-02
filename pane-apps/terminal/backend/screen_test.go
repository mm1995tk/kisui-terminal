package backend_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/pty"
)

// serve の中のエミュレーターは、問い合わせに返事を作っても、シェルにも GUI にも送らない。
// PTY への入力にも term.output にもその返事が出ないことを確かめる。
func TestTermScreenRepliesGoNowhere(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	// DA1・DECRQM・kitty のキーボードの問い合わせを出す。返事が PTY に入ると、tty の echo で ^[ になって出力に出る
	h.typeIn(t, "t1", `printf '\033[c\033[?2026$p\033[?u'; sleep 0.3; echo SENTINEL; exit`+"\n")
	waitFor(t, "exit", func() bool { return h.exited("t1") })
	out := h.output("t1")
	if dropped, err := newEmulator(t).Write([]byte(out)); err != nil || dropped == 0 {
		t.Fatalf("the emulator makes no reply to this output, so this does not test the drop: %v", err)
	}
	if !strings.Contains(out, "SENTINEL") {
		t.Fatalf("no sentinel: %q", out)
	}
	if strings.Contains(out, "^[") {
		t.Errorf("a reply reached the shell or the GUI: %q", out)
	}
}

// 画面の状態も、欄の大きさに付いてくる（カーソルは、画面の外へは動かない）。
func TestTermScreenFollowsResize(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1", "-c", `stty -echo; read x; printf '\033[999;999Hz'; sleep 30`)
	if _, err := h.request("term.resize", map[string]any{"termId": "t1", "cols": 100, "rows": 30}); err != nil {
		t.Fatal(err)
	}
	h.typeIn(t, "t1", "\n")
	var screen string
	waitFor(t, "z on the screen", func() bool {
		var err error
		screen, err = tm.Screen.Read(0)
		return err == nil && strings.Contains(screen, "z")
	})
	lines := strings.Split(strings.TrimSuffix(screen, "\n"), "\n")
	if last := lines[len(lines)-1]; len(lines) != 30 || last != strings.Repeat(" ", 99)+"z" {
		t.Errorf("the corner is at row %d, column %d, want 30, 100", len(lines), len(last))
	}
}

// 画面の状態が無くなったターミナルの term.attach は、溜めた出力で代わりにせずに断る。
func TestTermAttachFailsWhenScreenIsClosed(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1").Handover.Release()
	if _, err := h.request("term.attach", map[string]any{"termId": "t1"}); err == nil {
		t.Error("attach succeeded without a screen state; it must not fall back to the raw bytes")
	}
}

// PTY の読み取りが、画面の状態を持つせいで遅くならないことを測る（KISUI_PUMP_BENCH=1 で動く）。
// yes の出力 32 MiB を読み切るまでの時間を、PTY を読むだけのときと比べる。
func TestPumpSpeedWithScreen(t *testing.T) {
	if os.Getenv("KISUI_PUMP_BENCH") == "" {
		t.Skip("set KISUI_PUMP_BENCH=1 to measure")
	}
	const command = "yes | head -c 33554432"
	log := func(what string, d time.Duration) {
		t.Logf("%s: read 32 MiB in %v (%.0f MB/s)", what, d.Round(time.Millisecond), 33.5/d.Seconds())
	}
	for range 2 {
		sess, err := pty.Start(pty.Options{Shell: "/bin/sh", Args: []string{"-c", command}, Dir: "", Env: nil, Cols: 80, Rows: 24})
		if err != nil {
			t.Fatal(err)
		}
		begin := time.Now()
		if err := sess.Pump(func([]byte) {}); err != nil {
			t.Fatal(err)
		}
		log("the PTY alone", time.Since(begin))
		sess.Close()

		h := newHost(t)
		begin = time.Now()
		h.start(t, "t1", "-c", command)
		waitFor(t, "exit", func() bool { return h.exited("t1") })
		log("the terminal", time.Since(begin))
	}
}
