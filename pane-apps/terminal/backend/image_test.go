package backend_test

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

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
)

// 大きい画像（kitty graphics）を速く送っても、画像が欠けず、データが画面に字で出ないことを確かめる。

// window は、GUI の役（pane-apps/terminal/ui/features/link.ts）。term.output を順に画面へ書いて ack し、seq が飛んだら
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
	s, err := w.em.Text(5000)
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

// ack を返さなくなった Window（見えていないペイン・止まった画面）は、少し（Waits.Ack）だけ待って、シェルを止めない。
func TestSilentWindowDoesNotStopShell(t *testing.T) {
	h := newHostAck(t, 50*time.Millisecond)
	h.start(t, "t1")
	h.attach(t, "t1")
	done := filepath.Join(t.TempDir(), "done")
	h.typeIn(t, "t1", "cat '"+imageFile(t)+"'; : > '"+done+"'\n")
	waitFor(t, "the program to end without acks", func() bool { _, err := os.Stat(done); return err == nil })
}

// 字の出力は、Window が遅くても待たない（Window の速さに合わせると、大量に出すプログラムが何倍も遅くなる）。
func TestTextDoesNotWaitForWindow(t *testing.T) {
	h := newHostAck(t, time.Hour)
	h.start(t, "t1")
	h.attach(t, "t1")
	done := filepath.Join(t.TempDir(), "done")
	h.typeIn(t, "t1", "head -c 4194304 /dev/zero; : > '"+done+"'\n")
	waitFor(t, "the program to end without acks", func() bool { _, err := os.Stat(done); return err == nil })
}

// GUI を待っている間でも、引き継ぎのために読みを止められ、ペインも閉じられる。
func TestFreezeWhileWaitingForWindow(t *testing.T) {
	h := newHostAck(t, time.Hour)
	tm := h.start(t, "t1")
	h.attach(t, "t1")
	h.typeIn(t, "t1", "cat '"+imageFile(t)+"'\n")
	// 送り残しが 128 KiB を超えると、読むのをやめて GUI を待つ
	waitFor(t, "unsent output", func() bool {
		st := tm.Handover.Collect()
		return st.RingStart+int64(len(st.Ring))-st.Sent >= 128<<10
	})
	release := func() {}
	if err := tm.Handover.Freeze(func(f func()) { release = f }); err != nil {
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

func newEmulator(t *testing.T) *emulator.Emulator {
	t.Helper()
	em, err := emulator.New(24, 80)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(em.Close)
	return em
}
