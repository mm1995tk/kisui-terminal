package outscan_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/outscan"
)

func TestModes(t *testing.T) {
	var s outscan.Modes
	s.Feed([]byte("abc\x1b[?2004h\x1b[?1"))
	if !s.BracketedPaste() || s.AppCursor() {
		t.Fatalf("after ?2004h: %+v", s)
	}
	s.Feed([]byte(";25h")) // 読みの境目で切れた列
	if !s.AppCursor() {
		t.Fatalf("after ?1;25h: %+v", s)
	}
	s.Feed([]byte("\x1b[>1u\x1b[2004l\x1b[?2004l"))
	if s.BracketedPaste() || !s.AppCursor() {
		t.Fatalf("after ?2004l: %+v", s)
	}
	s.Feed([]byte("\x1b[?2004h\x1bc"))
	if s.BracketedPaste() || s.AppCursor() {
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
	var s2 outscan.Modes
	s2.Feed(snap)
	if !s2.BracketedPaste() || !s2.AppCursor() {
		t.Fatalf("the modes from the screen state %q: %+v", snap, s2)
	}
}
