package backend

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestOSCScan(t *testing.T) {
	var o oscScan
	for _, c := range []struct{ in, want string }{
		{"abc\x1b]0;one\x07", "one"},
		{"\x1b]2;tw", ""}, // 途中
		{"o\x1b\\", "two"},
		{"\x1b]133;D;0\x07", ""},
		{"\x1b[31m\x1b]0;a\x01b\x07", "ab"},
	} {
		got, ok := o.feed([]byte(c.in))
		if got != c.want || ok != (c.want != "") {
			t.Errorf("feed(%q) = %q, %v; want %q", c.in, got, ok, c.want)
		}
	}
}

func TestCdInput(t *testing.T) {
	for path, want := range map[string]string{
		"/a b/it's": `'/a b/it'"'"'s'`,
		`/a\`:       `'/a'"\\"''`,
		`/a\'b`:     `'/a'"\\"''"'"'b'`,
	} {
		if got := string(cdInput(path)); got != "\x05\x15cd -- "+want+"\r" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

// 引用した語は、どのシェルでも元の文字に戻る。
func TestQuoteWord(t *testing.T) {
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		for _, s := range []string{"it's a", `a\`, `a\\b`, `a\'; echo b; '`, `'\''`, "$HOME `id` \"x\" !! *", "日本語"} {
			out, err := exec.CommandContext(t.Context(), shell, "-c", "printf %s "+quoteWord(s)).Output()
			if err != nil || string(out) != s {
				t.Errorf("%s: %q became %q (%v)", shell, s, out, err)
			}
		}
	}
}

// kisui pane send が付けた書きの期限に GUI の書き（term.input）が当たっても、失敗せずに読まれるまで待つ。
func TestWriteInputOutlivesDeadline(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	// パイプを詰まらせる
	_ = w.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
	filled := 0
	for {
		n, err := w.Write(make([]byte, 4096))
		filled += n
		if err != nil {
			break
		}
	}
	// 期限が切れたまま（send が書き終える前）に GUI が書く
	done := make(chan error, 1)
	go func() { done <- writeInput(w, []byte("gui")) }()
	time.Sleep(50 * time.Millisecond)
	select {
	case err := <-done:
		t.Fatalf("writeInput gave up on the deadline: %v", err)
	default:
	}
	_ = w.SetWriteDeadline(time.Time{}) // send が書き終えた
	got, err := io.ReadAll(io.LimitReader(r, int64(filled+3)))
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(got, []byte("gui")) {
		t.Fatalf("the input of the GUI did not arrive: ...%q", got[max(0, len(got)-8):])
	}
}

func TestHasControlChar(t *testing.T) {
	for _, bad := range []string{"a\x15touch ~/pwned\r", "a\x03", "a\x1b[A", "a\x7f", "a\u0085b"} {
		if !hasControlChar(bad) {
			t.Errorf("%q must be refused", bad)
		}
	}
	for _, ok := range []string{"/a b/it's", "/日本語/フォルダ"} {
		if hasControlChar(ok) {
			t.Errorf("%q must be allowed", ok)
		}
	}
}
