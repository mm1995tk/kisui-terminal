package backend

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/terminal/core/emulator"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestModeScan(t *testing.T) {
	var s modeScan
	s.feed([]byte("abc\x1b[?2004h\x1b[?1"))
	if !s.bracketedPaste || s.appCursor {
		t.Fatalf("after ?2004h: %+v", s)
	}
	s.feed([]byte(";25h")) // 読みの境目で切れた列
	if !s.appCursor {
		t.Fatalf("after ?1;25h: %+v", s)
	}
	s.feed([]byte("\x1b[>1u\x1b[2004l\x1b[?2004l"))
	if s.bracketedPaste || !s.appCursor {
		t.Fatalf("after ?2004l: %+v", s)
	}
	s.feed([]byte("\x1b[?2004h\x1bc"))
	if s.bracketedPaste || s.appCursor {
		t.Fatalf("after RIS: %+v", s)
	}

	// 引き継ぎで渡す画面の状態の書き出しから、モードが戻る
	e, err := emulator.New(24, 80)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if _, err := e.Write([]byte("hello\x1b[?2004h\x1b[?1h")); err != nil {
		t.Fatal(err)
	}
	snap, err := e.Serialize(100)
	if err != nil {
		t.Fatal(err)
	}
	var s2 modeScan
	s2.feed(snap)
	if !s2.bracketedPaste || !s2.appCursor {
		t.Fatalf("the modes from the screen state %q: %+v", snap, s2)
	}
}

func TestKeyBytes(t *testing.T) {
	for _, c := range []struct {
		name string
		app  bool
		want string
	}{
		{"esc", false, "\x1b"},
		{"Escape", false, "\x1b"},
		{"ctrl+c", false, "\x03"},
		{"CTRL+A", false, "\x01"},
		{"enter", false, "\r"},
		{"up", false, "\x1b[A"},
		{"up", true, "\x1bOA"},
		{"home", true, "\x1bOH"},
		{"shift+tab", false, "\x1b[Z"},
		{"f5", false, "\x1b[15~"},
	} {
		if b, ok := keyBytes(c.name, c.app); !ok || string(b) != c.want {
			t.Errorf("keyBytes(%q, %v) = %q %v, want %q", c.name, c.app, b, ok, c.want)
		}
	}
	for _, bad := range []string{"", "ctrl+", "ctrl+1", "ctrl+ab", "alt+x", "f13"} {
		if _, ok := keyBytes(bad, false); ok {
			t.Errorf("keyBytes(%q) must be unknown", bad)
		}
	}
}

// 押し終えるまでの時間が kisui の待ち時間に収まるよう、キーの数に上限を置く。
func TestMaxKeysFitsTimeout(t *testing.T) {
	if d := time.Duration(maxKeys) * sendGap; d > panecmd.Timeout/2 {
		t.Fatalf("%d keys take %v, too close to the timeout of kisui (%v)", maxKeys, d, panecmd.Timeout)
	}
}

// キーの一覧（knownKeys）は、keyBytes が引けるキーと合っている。kisui pane keys の使い方（en・ja）と SKILL.md にも
// 同じ一覧を書いている。
func TestKnownKeysMatchKeyBytes(t *testing.T) {
	listed := map[string]bool{}
	for k := range strings.SplitSeq(knownKeys, ", ") {
		switch k {
		case "f1-f12":
			for i := 1; i <= 12; i++ {
				listed[fmt.Sprintf("f%d", i)] = true
			}
		case "ctrl+a-ctrl+z":
			for c := 'a'; c <= 'z'; c++ {
				listed["ctrl+"+string(c)] = true
			}
		default:
			listed[k] = true
		}
	}
	for k := range listed {
		if _, ok := keyBytes(k, false); !ok {
			t.Errorf("knownKeys has %q, which keyBytes does not know", k)
		}
	}
	for k := range fixedKeys {
		if !listed[k] {
			t.Errorf("knownKeys lacks %q", k)
		}
	}
	for k := range cursorKeys {
		if !listed[k] {
			t.Errorf("knownKeys lacks %q", k)
		}
	}
	for _, lang := range []dict.Lang{dict.En, dict.Ja} {
		dict.SetLang(lang)
		if u := dict.Current().PaneKeysUsage(); !strings.Contains(u, knownKeys) {
			t.Errorf("the usage (%s) does not list the keys of knownKeys: %s", lang, u)
		}
	}
	dict.SetLang(dict.Default)
}

// 入力を読まないプログラムで PTY が詰まったら、待ち続けずに理由を付けて断る。GUI の term.input は、その期限で
// 失敗せず、読まれるまで待つ（TestWriteInputOutlivesDeadline）。終わったペインには送らない。
func TestSendStuckAndEnded(t *testing.T) {
	old := sendWriteTimeout
	sendWriteTimeout = 300 * time.Millisecond
	t.Cleanup(func() { sendWriteTimeout = old })
	h := newHost(t)
	tm := h.start(t, "t1", "-c", "stty -icanon -echo; echo READY; exec sleep 300")
	waitFor(t, "ready", func() bool { return strings.Contains(h.output("t1"), "READY") })
	big := strings.Repeat("a", maxSendText)
	var stuck error
	for range 16 {
		if stuck = tm.SendText(big); stuck != nil {
			break
		}
	}
	if stuck == nil || !strings.Contains(stuck.Error(), "does not read") {
		t.Fatalf("a stuck pane: %v", stuck)
	}
	tm.End()
	waitFor(t, "exit", func() bool { return h.exited("t1") })
	if err := tm.SendKeys([]string{"enter"}); !errors.Is(err, errPaneEnded) {
		t.Fatalf("an ended pane: %v", err)
	}
}
