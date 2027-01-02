package outscan_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/outscan"
)

const (
	maxKept  = 2 << 20 // 途中のシーケンスとして覚えておく長さ。超えたら、残りを読み捨てさせる列（SOS・何もしない OSC）に替わる
	maxPlain = 4 << 10 // 画像の塊の間に、これより多くの字が来たら、画像は終わり
)

// 途中のシーケンスの覚え方は、どこで区切って渡しても同じ。
func TestPartial(t *testing.T) {
	long := strings.Repeat("a", maxKept)
	for _, c := range []struct{ in, want string }{
		{"text", ""},
		{"a\x1b", "\x1b"},
		{"\x1b[1;3", "\x1b[1;3"},
		{"\x1b[1\n;3", "\x1b[1;3"}, // 途中の改行は実行済み
		{"\x1b[1;31m", ""},
		{"\x1b[1あ", ""},
		{"\x1b(", "\x1b("},
		{"\x1b(B", ""},
		{"\x1b7", ""},
		{"\x1b_Gm=1;AAAA", "\x1b_Gm=1;AAAA"},
		{"\x1b_Gm=1;AA\x07", "\x1b_Gm=1;AA\x07"}, // BEL で終わるのは OSC だけ
		{"\x1b_Gm=1;AAAA\x1b", "\x1b"},           // 画像の命令は ESC で実行済み
		{"\x1b_Gm=1;AAAA\x1b\\", ""},
		{"\x1b_Gm=1;AAAA\x1b[3", "\x1b[3"}, // ESC で終わって、次のシーケンス
		{"\x1b_Gm=1;AAAA\x18", ""},
		{"\x1b]0;題名", "\x1b]0;題名"},
		{"\x1b]0;t\x07", ""},
		{"\x1bP+q", "\x1bP+q"},
		{"\x1b_" + long, "\x1bX"},
		{"\x1b]52;c;" + long, "\x1b]x"},
		{"\x1b_" + long + "\x1b", "\x1b"},
		{"\x1b_" + long + "\x1b\\", ""},
	} {
		for _, step := range []int{1, 3, len(c.in)} {
			s := outscan.Partial{}
			for b := []byte(c.in); len(b) > 0; {
				n := min(step, len(b))
				s.Feed(b[:n])
				b = b[n:]
			}
			if got := string(s.Bytes()); got != c.want {
				t.Errorf("%.40q in steps of %d: %.40q, want %.40q", c.in, step, got, c.want)
			}
		}
	}
}

// 途中のシーケンスを足した書き出しから続けても、続けて書いたのと同じ画面になる（終わった命令を 2 度実行しない・読み捨てすぎない）。
func TestPartialContinuesLikeUninterrupted(t *testing.T) {
	long := strings.Repeat("a", maxKept)
	for _, c := range []struct{ head, tail string }{
		{"\x1b_Ga=T,f=24,s=1,v=1,i=5,c=1,r=2;AAAA\x1b", "\\DONE"},
		{"\x1b_Ga=T,f=24,s=1,v=1,i=5,c=1,r=2;AA", "AA\x1b\\DONE"},
		{"\x1b]52;c;" + long, "8;;a\x07DONE"},
		{"\x1b]52;c;" + long, "a\x1b\\DONE"},
		{"\x1bP+q" + long, "a\x1b\\DONE"},
	} {
		whole, restored := newEmulator(t), newEmulator(t)
		_, _ = whole.Write([]byte(c.head))
		s := outscan.Partial{}
		s.Feed([]byte(c.head))
		screen, err := whole.Serialize(0)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = restored.Write(append(screen, s.Bytes()...))
		_, _ = whole.Write([]byte(c.tail))
		_, _ = restored.Write([]byte(c.tail))
		want, _ := whole.Serialize(0)
		got, _ := restored.Serialize(0)
		if !bytes.Contains(want, []byte("DONE")) || !bytes.Equal(got, want) {
			t.Errorf("%.40q + %q: screen = %q, want %q", c.head, c.tail, got, want)
		}
	}
}

func newEmulator(t *testing.T) *emulator.Emulator {
	t.Helper()
	em, err := emulator.New(24, 80)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(em.Close)
	return em
}

// 画像の途中（読むのを待ってよい所）の見分け。
func TestPartialImage(t *testing.T) {
	for _, c := range []struct {
		in   string
		want bool
	}{
		{"text", false},
		{"\x1b_Ga=T,f=100,m=1;AA", true},
		{"\x1b_Ga=T,f=100,m=1;AA\x1b\\", true}, // 次の塊を待っている
		{"\x1b_Gm=1;AA\x1b\\\x1b[3", true},
		{"\x1b_Gm=1;AA\x1b\\\x1b_Gm=0;AA", true},
		{"\x1b_Gm=1;AA\x1b\\\x1b_Gm=0;AA\x1b\\", false},
		{"\x1b_Ga=T,f=100;AA\x1b\\", false}, // 1 つで送り終わった
		{"\x1b_Ga=T;m=1\x1b\\", false},      // データの中の m=1
		{"\x1b_Xm=1;AA\x1b\\", false},       // 画像でない APC
		{"\x1b]52;c;AA", false},
		{"\x1b_Gm=1;AA\x1b\\" + strings.Repeat("a", maxPlain+1), false}, // 続きを送らずにやめた
	} {
		for _, step := range []int{1, len(c.in)} {
			s := outscan.Partial{}
			for b := []byte(c.in); len(b) > 0; {
				n := min(step, len(b))
				s.Feed(b[:n])
				b = b[n:]
			}
			if got := s.Image(); got != c.want {
				t.Errorf("%.60q in steps of %d: image = %v, want %v", c.in, step, got, c.want)
			}
		}
	}
}
