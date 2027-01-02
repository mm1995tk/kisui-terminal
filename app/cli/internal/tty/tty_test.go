package tty_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	"github.com/mm1995tk/kisui-terminal/app/cli/internal/tty"
)

// packet is the packet with this body, as the terminal sends it.
func packet(body string) tty.Packet {
	var sc tty.Scanner
	return sc.Feed([]byte("\x1b]5522;" + body + "\x1b\\"))[0]
}

func enc(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestNotification(t *testing.T) {
	got := string(tty.Notification("done; \x1b]x"))
	if want := "\x1b]99;e=1;" + enc("done; \x1b]x") + "\x1b\\"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A write is "write", the data in chunks of base64 that each decode alone,
// and the empty "wdata" that ends it.
func TestClipboardWrite(t *testing.T) {
	data := bytes.Repeat([]byte("あいう"), 2000) // 18000 bytes: 6 chunks
	var sc tty.Scanner
	ps := sc.Feed(tty.ClipboardWrite("kisui-1", data))
	if len(ps) != 8 {
		t.Fatalf("%d packets", len(ps))
	}
	if ps[0].Meta["type"] != "write" || ps[0].Meta["id"] != "kisui-1" {
		t.Errorf("first: %+v", ps[0])
	}
	var got []byte
	for _, p := range ps[1:7] {
		if p.Meta["type"] != "wdata" || p.Meta["mime"] != enc("text/plain") || len(p.Payload) > 4096 {
			t.Errorf("data: %+v", p.Meta)
		}
		b, err := base64.StdEncoding.DecodeString(p.Payload)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, b...)
	}
	if !bytes.Equal(got, data) {
		t.Error("the data differs")
	}
	if last := ps[7]; last.Meta["type"] != "wdata" || last.Meta["mime"] != "" || last.Payload != "" {
		t.Errorf("last: %+v", last)
	}
	// Empty text is one data packet with no payload.
	if ps := sc.Feed(tty.ClipboardWrite("x", nil)); len(ps) != 3 || ps[1].Meta["mime"] != enc("text/plain") || ps[1].Payload != "" {
		t.Errorf("empty: %+v", ps)
	}
}

func TestClipboardRead(t *testing.T) {
	var sc tty.Scanner
	ps := sc.Feed(tty.ClipboardRead("kisui-2"))
	if len(ps) != 1 || ps[0].Meta["type"] != "read" || ps[0].Meta["id"] != "kisui-2" || ps[0].Payload != enc("text/plain") {
		t.Errorf("%+v", ps)
	}
}

// The scanner takes OSC 5522 ended by ST or BEL, in pieces, and drops the
// rest: keys, other OSCs, a broken-off OSC.
func TestScanner(t *testing.T) {
	in := "ab\x1b[A\x1b]99;x\x1b\\\x1b]5522;type=read:status=OK:id=a\x07c\x1b]5522;broken\x1b]5522;type=read:status=DONE:id=a\x1b\\"
	var sc tty.Scanner
	var ps []tty.Packet
	for i := range len(in) {
		ps = append(ps, sc.Feed([]byte{in[i]})...)
	}
	if len(ps) != 2 || ps[0].Meta["status"] != "OK" || ps[1].Meta["status"] != "DONE" {
		t.Errorf("%+v", ps)
	}
}

func TestWriteReply(t *testing.T) {
	h := tty.WriteReply("a")
	if done, _ := h(packet("type=write:status=DONE:id=b")); done {
		t.Error("took the answer to another id")
	}
	if done, err := h(packet("type=write:status=DONE:id=a")); !done || err != nil {
		t.Errorf("DONE: %v %v", done, err)
	}
	var se *tty.StatusError
	if done, err := h(packet("type=write:status=EIO:id=a")); !done || !errors.As(err, &se) || se.Status != "EIO" {
		t.Errorf("EIO: %v %v", done, err)
	}
}

func TestTextReply(t *testing.T) {
	r := &tty.TextReply{ID: "a", Text: nil}
	for _, p := range []string{
		"type=read:status=OK:id=a",
		"type=read:status=DATA:id=b:mime=" + enc("text/plain") + ";" + enc("other"),
		"type=read:status=DATA:id=a:mime=" + enc("image/png") + ";" + enc("png"),
		"type=read:status=DATA:id=a:mime=" + enc("text/plain") + ";" + enc("hel"),
		"type=read:status=DATA:id=a:mime=" + enc("text/plain") + ";" + enc("lo"),
	} {
		if done, err := r.Handle(packet(p)); done || err != nil {
			t.Fatalf("%s: %v %v", p, done, err)
		}
	}
	if done, err := r.Handle(packet("type=read:status=DONE:id=a")); !done || err != nil || string(r.Text) != "hello" {
		t.Errorf("DONE: %v %v %q", done, err, r.Text)
	}
	var se *tty.StatusError
	r = &tty.TextReply{ID: "a", Text: nil}
	if done, err := r.Handle(packet("type=read:status=EPERM:id=a")); !done || !errors.As(err, &se) || se.Status != "EPERM" {
		t.Errorf("EPERM: %v %v", done, err)
	}
}

// program starts this test binary on the terminal slave, as the terminal of its
// own session, to do what TestMain says for args. end gives what it printed when
// it has ended.
func program(t *testing.T, slave *os.File, args ...string) (end func() string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), asProgram+"=1")
	if dir := flag.Lookup("test.gocoverdir"); dir != nil {
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+dir.Value.String()) // where go test -cover collects what ran
	}
	cmd.Stdin = slave
	cmd.SysProcAttr = new(syscall.SysProcAttr)
	cmd.SysProcAttr.Setsid, cmd.SysProcAttr.Setctty = true, true
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return func() string {
		t.Helper()
		defer time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() }).Stop()
		if err := cmd.Wait(); err != nil {
			t.Fatalf("%q: %v %s", args, err, errOut.String())
		}
		return out.String()
	}
}

// asProgram in the environment makes the test binary what program starts.
const asProgram = "KISUI_TEST_TTY_PROGRAM"

func TestMain(m *testing.M) {
	if os.Getenv(asProgram) == "" {
		os.Exit(m.Run())
	}
	tt, err := tty.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer tt.Close()
	switch os.Args[1] {
	case "reads-keys":
		fmt.Print(tt.ReadsKeys())
	case "read": // the clipboard: read <id> <timeout>
		r := &tty.TextReply{ID: os.Args[2], Text: nil}
		wait, _ := time.ParseDuration(os.Args[3])
		err := tt.Ask(tty.ClipboardRead(r.ID), wait, r.Handle)
		fmt.Printf("%s %v %v", r.Text, err, errors.Is(err, tty.ErrTimeout))
	case "write": // the clipboard: write <id> <text>
		fmt.Print(tt.AskUnlessKeys(tty.ClipboardWrite(os.Args[2], []byte(os.Args[3])), time.Hour, tty.WriteReply(os.Args[2])))
	}
}

func openPTY(t *testing.T) (ptmx, slave *os.File) {
	t.Helper()
	ptmx, slave, err := pty.Open()
	if err != nil {
		t.Skip("no pty:", err)
	}
	t.Cleanup(func() { ptmx.Close(); slave.Close() })
	return ptmx, slave
}

// modes asks the master side: macOS takes the other one away when the session of
// the program ends.
func modes(t *testing.T, ptmx *os.File) unix.Termios {
	t.Helper()
	m, err := unix.IoctlGetTermios(int(ptmx.Fd()), getTermios)
	if err != nil {
		t.Fatal(err)
	}
	return *m
}

// readKeys makes the terminal as a full-screen program has it: keys one by one,
// and a read waits for one byte.
func readKeys(t *testing.T, ptmx *os.File) unix.Termios {
	t.Helper()
	m := modes(t, ptmx)
	m.Lflag &^= unix.ICANON | unix.ECHO
	m.Cc[unix.VMIN] = 1
	m.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(int(ptmx.Fd()), setTermios, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// terminal answers what comes on ptmx: answer gets each packet, and what it
// returns is sent back.
func terminal(ptmx *os.File, answer func(tty.Packet) string) {
	go func() {
		var sc tty.Scanner
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			if err != nil {
				return
			}
			for _, p := range sc.Feed(buf[:n]) {
				_, _ = ptmx.WriteString(answer(p))
			}
		}
	}()
}

// Ask writes the request to the terminal, reads the answer in between other
// bytes, and puts the terminal back (echo and lines) when it returns.
func TestAsk(t *testing.T) {
	ptmx, slave := openPTY(t)
	was := modes(t, ptmx)
	id := tty.NewID()
	terminal(ptmx, func(p tty.Packet) string {
		if p.Meta["type"] != "read" || p.Meta["id"] != id || p.Payload != enc("text/plain") {
			t.Errorf("request %+v", p)
		}
		return "typed\x1b]5522;type=read:status=OK:id=" + id + "\x1b\\" +
			"\x1b]5522;type=read:status=DATA:id=" + id + ":mime=" + enc("text/plain") + ";" + enc("hello") + "\x1b\\" +
			"\x1b]5522;type=read:status=DONE:id=" + id + "\x1b\\"
	})
	if got := program(t, slave, "read", id, "20s")(); got != "hello <nil> false" {
		t.Errorf("the program got %q", got)
	}
	if now := modes(t, ptmx); now != was {
		t.Errorf("the terminal was not put back: %+v, was %+v", now, was)
	}
}

// A terminal that does not answer is given up at the time out.
func TestAskTimeout(t *testing.T) {
	ptmx, slave := openPTY(t)
	asked := make(chan string, 1)
	terminal(ptmx, func(p tty.Packet) string { asked <- p.Meta["id"]; return "" })
	if got := program(t, slave, "read", "x", "300ms")(); got != " "+tty.ErrTimeout.Error()+" true" {
		t.Errorf("the program got %q", got)
	}
	select {
	case id := <-asked:
		if id != "x" {
			t.Errorf("request %q", id)
		}
	case <-time.After(2 * time.Second):
		t.Error("the request was not written")
	}
}

// ReadsKeys is false while the terminal waits for lines (a shell runs the
// command) and true while a full-screen program reads the keys one by one.
func TestReadsKeys(t *testing.T) {
	ptmx, slave := openPTY(t)
	if got := program(t, slave, "reads-keys")(); got != "false <nil>" {
		t.Errorf("lines: %s", got)
	}
	ptmx, slave = openPTY(t)
	readKeys(t, ptmx)
	if got := program(t, slave, "reads-keys")(); got != "true <nil>" {
		t.Errorf("keys: %s", got)
	}
}

// While the terminal waits for lines, AskUnlessKeys waits for the answer.
func TestAskUnlessKeysAsks(t *testing.T) {
	ptmx, slave := openPTY(t)
	terminal(ptmx, func(p tty.Packet) string {
		if p.Meta["type"] != "wdata" || p.Meta["mime"] != "" {
			return "" // the last packet of a write has no data
		}
		return "\x1b]5522;type=write:status=EPERM:id=a\x1b\\"
	})
	if got, want := program(t, slave, "write", "a", "hello")(), (&tty.StatusError{Status: "EPERM"}).Error(); got != want {
		t.Errorf("the program got %q, want %q", got, want)
	}
}

// While a full-screen program reads the keys one by one, AskUnlessKeys writes
// the request and returns at once: it leaves the terminal as it was and the
// keys waiting for the program.
func TestAskUnlessKeysWhileKeysAreRead(t *testing.T) {
	ptmx, slave := openPTY(t)
	was := readKeys(t, ptmx)
	if _, err := ptmx.Write([]byte("k")); err != nil {
		t.Fatal(err)
	}
	if got := program(t, slave, "write", "a", "hello")(); got != "<nil>" {
		t.Errorf("the program got %q", got)
	}
	if now := modes(t, ptmx); now != was {
		t.Errorf("the terminal was changed: %+v, was %+v", now, was)
	}
	key := make([]byte, 1)
	if n, err := slave.Read(key); err != nil || n != 1 || key[0] != 'k' {
		t.Errorf("the key for the program: %q %v", key[:n], err)
	}
	req := tty.ClipboardWrite("a", []byte("hello"))
	got := make([]byte, 0, len(req))
	buf := make([]byte, 4096)
	for len(got) < len(req) {
		_ = ptmx.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := ptmx.Read(buf)
		if err != nil {
			t.Fatalf("the request: %q %v", got, err)
		}
		got = append(got, buf[:n]...)
	}
	if !bytes.Equal(got, req) {
		t.Errorf("request %q, want %q", got, req)
	}
}

// An image is one packet that opens with the keys, then packets of 4096 bytes
// of base64 that join into the PNG, and the last has m=0.
func TestImage(t *testing.T) {
	png := bytes.Repeat([]byte{1, 2, 3}, 5000) // 20000 base64 bytes: 5 packets
	got := string(tty.Image(png, 40))
	packets := strings.Split(strings.TrimSuffix(got, "\x1b\\"), "\x1b\\")
	if len(packets) != 5 {
		t.Fatalf("%d packets", len(packets))
	}
	var joined strings.Builder
	for i, p := range packets {
		keys, data, _ := strings.Cut(strings.TrimPrefix(p, "\x1b_G"), ";")
		if len(data) > 4096 {
			t.Errorf("packet %d is %d bytes", i, len(data))
		}
		wantM := "m=1"
		if i == len(packets)-1 {
			wantM = "m=0"
		}
		if !strings.Contains(keys, wantM) || strings.Contains(keys, "a=T") != (i == 0) {
			t.Errorf("packet %d keys: %q", i, keys)
		}
		joined.WriteString(data)
	}
	if want := "a=T,f=100,q=2,m=1,c=40"; !strings.HasPrefix(got, "\x1b_G"+want+";") {
		t.Errorf("got %q", got[:40])
	}
	if b, err := base64.StdEncoding.DecodeString(joined.String()); err != nil || !bytes.Equal(b, png) {
		t.Errorf("the data does not come back: %v", err)
	}
	if got := string(tty.Image([]byte("x"), 0)); got != "\x1b_Ga=T,f=100,q=2,m=0;eA==\x1b\\" {
		t.Errorf("small: %q", got)
	}
}
