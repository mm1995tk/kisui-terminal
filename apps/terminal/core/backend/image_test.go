package backend

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/terminal/core/emulator"
)

// 大きい画像（kitty graphics）を速く送っても、画像が欠けず、データが画面に字で出ないことを確かめる。

// window は、GUI の役（apps/terminal/ui/frontend/features/link.ts）。term.output を順に画面へ書いて ack し、seq が飛んだら
// term.attach で取り直す。1 通を書くのに delay かかる。
type window struct {
	h     *host
	id    string
	em    *emulator.Emulator
	delay time.Duration
	out   chan outputMsg

	mu       sync.Mutex
	received int64
	gaps     int // seq が飛んで取り直した回数
}

type outputMsg struct {
	seq  int64
	data []byte
}

func openWindow(t *testing.T, h *host, id string, delay time.Duration) *window {
	t.Helper()
	w := &window{h: h, id: id, em: newEmulator(t), delay: delay, out: make(chan outputMsg, 1024), mu: sync.Mutex{}, received: 0, gaps: 0}
	h.mu.Lock()
	h.onOutput = func(seq int64, data []byte) { w.out <- outputMsg{seq: seq, data: data} }
	h.mu.Unlock()
	w.attach(t)
	go func() {
		for m := range w.out {
			w.receive(t, m)
		}
	}()
	return w
}

func (w *window) attach(t *testing.T) {
	a := w.h.attach(t, w.id)
	_ = w.em.Reset()
	_, _ = w.em.Write(a.screen)
	w.received = a.seq
}

func (w *window) receive(t *testing.T, m outputMsg) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if m.seq <= w.received {
		return
	}
	start := m.seq - int64(len(m.data))
	if start > w.received {
		w.gaps++
		w.attach(t)
		return
	}
	time.Sleep(w.delay)
	_, _ = w.em.Write(m.data[w.received-start:])
	w.received = m.seq
	w.h.ack(w.id, m.seq)
}

func (w *window) text(t *testing.T) string {
	t.Helper()
	s, err := w.em.Text(snapshotScrollback)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const imageSide = 768

// imageFile は、imageSide 四方の画像（base64 で約 2.4 MB。リングに収まらない）を 4096 字ずつに分けて送って置くバイト列のファイルを作る。
func imageFile(t *testing.T) string {
	t.Helper()
	data := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("img"), imageSide*imageSide))
	var b bytes.Buffer
	head := fmt.Sprintf("a=T,f=24,s=%d,v=%d,i=5,c=4,r=2,", imageSide, imageSide)
	for len(data) > 0 {
		n, more := min(4096, len(data)), 1
		if n == len(data) {
			more = 0
		}
		fmt.Fprintf(&b, "\x1b_G%sm=%d;%s\x1b\\", head, more, data[:n])
		data, head = data[n:], ""
	}
	p := filepath.Join(t.TempDir(), "image")
	if err := os.WriteFile(p, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// imageText は、画像のデータ（"img" の base64）が画面に字で出たもの。
const imageText = "aW1naW1n"

// 受け取り続けている Window が PTY より遅くても、出力は欠けず、画像が届く。
func TestBigImageReachesSlowWindow(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	w := openWindow(t, h, "t1", 5*time.Millisecond)
	h.typeIn(t, "t1", "cat '"+imageFile(t)+"'; printf 'DO%s' NE\n")
	waitFor(t, "DONE", func() bool { return strings.Contains(w.text(t), "DONE") })
	w.mu.Lock()
	gaps := w.gaps
	w.mu.Unlock()
	if gaps > 0 {
		t.Errorf("the output had %d gaps", gaps)
	}
	if s := w.text(t); strings.Contains(s, imageText) {
		t.Errorf("image data is shown as text (%d characters on the screen)", len(s))
	}
	screen, err := w.em.Serialize(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(screen) < imageSide*imageSide*4 {
		t.Errorf("the screen has no image (%d bytes)", len(screen))
	}
}

// ack を返さなくなった Window（見えていないペイン・止まった画面）は、ackWait だけ待って、シェルを止めない。
func TestSilentWindowDoesNotStopShell(t *testing.T) {
	h := newHost(t)
	h.mgr.ackWait = 50 * time.Millisecond
	h.start(t, "t1")
	h.attach(t, "t1")
	done := filepath.Join(t.TempDir(), "done")
	h.typeIn(t, "t1", "cat '"+imageFile(t)+"'; : > '"+done+"'\n")
	waitFor(t, "the program to end without acks", func() bool { _, err := os.Stat(done); return err == nil })
}

// 字の出力は、Window が遅くても待たない（Window の速さに合わせると、大量に出すプログラムが何倍も遅くなる）。
func TestTextDoesNotWaitForWindow(t *testing.T) {
	h := newHost(t)
	h.mgr.ackWait = time.Hour
	h.start(t, "t1")
	h.attach(t, "t1")
	done := filepath.Join(t.TempDir(), "done")
	h.typeIn(t, "t1", "head -c 4194304 /dev/zero; : > '"+done+"'\n")
	waitFor(t, "the program to end without acks", func() bool { _, err := os.Stat(done); return err == nil })
}

// GUI を待っている間でも、引き継ぎのために読みを止められ、ペインも閉じられる。
func TestFreezeWhileWaitingForWindow(t *testing.T) {
	h := newHost(t)
	h.mgr.ackWait = time.Hour
	tm := h.start(t, "t1")
	h.attach(t, "t1")
	h.typeIn(t, "t1", "cat '"+imageFile(t)+"'\n")
	waitFor(t, "the pump to wait", func() bool {
		tm.mu.Lock()
		defer tm.mu.Unlock()
		return tm.total-tm.sent >= maxUnsent
	})
	release := func() {}
	if err := tm.Freeze(func(f func()) { release = f }); err != nil {
		t.Error(err)
	}
	release()
}

// 画像を送っている途中の、どこで取り直しても、続きのデータは字にならない。
func TestAttachInTheMiddleOfSequence(t *testing.T) {
	data := strings.Repeat(imageText, 100)
	for name, head := range map[string]string{
		"APC":       `\033_Ga=t,f=24,s=10,v=60,i=5;` + data,
		"APC ESC":   `\033_Ga=t,f=24,s=10,v=60,i=5;` + data + `\033`,
		"OSC":       `\033]2;` + data,
		"CSI":       `\033[3`,
		"CSI colon": `\033[38:2::1`,
	} {
		t.Run(name, func(t *testing.T) {
			tail := map[string]string{"APC": data + `\033\\`, "APC ESC": `\\`, "OSC": data + `\007`, "CSI": `1m`, "CSI colon": `:2:3m`}[name]
			h := newHost(t)
			h.start(t, "t1", "-c", `stty -echo; printf '`+head+`'; read x; printf '`+tail+`DONE'; sleep 5`)
			time.Sleep(200 * time.Millisecond)
			w := openWindow(t, h, "t1", 0)
			h.typeIn(t, "t1", "\n")
			waitFor(t, "DONE", func() bool { return strings.Contains(w.text(t), "DONE") })
			if s := strings.TrimSpace(w.text(t)); s != "DONE" {
				t.Errorf("screen = %q", s)
			}
		})
	}
}

// 途中のシーケンスの覚え方は、どこで区切って渡しても同じ。
func TestPartialSeq(t *testing.T) {
	long := strings.Repeat("a", maxPartial)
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
		{"\x1b_" + long, skipRest},
		{"\x1b]52;c;" + long, skipRestOSC},
		{"\x1b_" + long + "\x1b", "\x1b"},
		{"\x1b_" + long + "\x1b\\", ""},
	} {
		for _, step := range []int{1, 3, len(c.in)} {
			s := partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil}
			for b := []byte(c.in); len(b) > 0; {
				n := min(step, len(b))
				s.feed(b[:n])
				b = b[n:]
			}
			if got := string(s.bytes()); got != c.want {
				t.Errorf("%.40q in steps of %d: %.40q, want %.40q", c.in, step, got, c.want)
			}
		}
	}
}

// 途中のシーケンスを足した書き出しから続けても、続けて書いたのと同じ画面になる（終わった命令を 2 度実行しない・読み捨てすぎない）。
func TestPartialSeqContinuesLikeUninterrupted(t *testing.T) {
	long := strings.Repeat("a", maxPartial)
	for _, c := range []struct{ head, tail string }{
		{"\x1b_Ga=T,f=24,s=1,v=1,i=5,c=1,r=2;AAAA\x1b", "\\DONE"},
		{"\x1b_Ga=T,f=24,s=1,v=1,i=5,c=1,r=2;AA", "AA\x1b\\DONE"},
		{"\x1b]52;c;" + long, "8;;a\x07DONE"},
		{"\x1b]52;c;" + long, "a\x1b\\DONE"},
		{"\x1bP+q" + long, "a\x1b\\DONE"},
	} {
		whole, restored := newEmulator(t), newEmulator(t)
		_, _ = whole.Write([]byte(c.head))
		s := partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil}
		s.feed([]byte(c.head))
		screen, err := whole.Serialize(0)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = restored.Write(append(screen, s.bytes()...))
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
func TestPartialSeqImage(t *testing.T) {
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
			s := partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil}
			for b := []byte(c.in); len(b) > 0; {
				n := min(step, len(b))
				s.feed(b[:n])
				b = b[n:]
			}
			if got := s.image(); got != c.want {
				t.Errorf("%.60q in steps of %d: image = %v, want %v", c.in, step, got, c.want)
			}
		}
	}
}
