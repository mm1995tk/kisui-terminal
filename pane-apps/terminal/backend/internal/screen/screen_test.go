package screen_test

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/screen"
)

func newFeed(t *testing.T, rows, cols int) *screen.Feed {
	t.Helper()
	f := screen.New(slog.New(slog.DiscardHandler), rows, cols)
	t.Cleanup(f.Close)
	return f
}

// cursor は、f の書き出しを大きい端末に書いたときの、カーソルの位置。
func cursor(t *testing.T, f *screen.Feed) (row, col int) {
	t.Helper()
	r := <-f.Snapshot(0)
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	em, err := emulator.New(100, 300)
	if err != nil {
		t.Fatal(err)
	}
	defer em.Close()
	if _, err := em.Write(r.Data); err != nil {
		t.Fatal(err)
	}
	if row, col, err = em.Cursor(); err != nil {
		t.Fatal(err)
	}
	return row, col
}

// size は、f の大きさ（カーソルは、画面の外へは動かない）。
func size(t *testing.T, f *screen.Feed) (rows, cols int) {
	t.Helper()
	f.Write([]byte("\x1b[999;999H"))
	row, col := cursor(t, f)
	return row + 1, col + 1
}

func TestFeedKeepsStateInOrder(t *testing.T) {
	f := newFeed(t, 24, 80)
	f.Write([]byte("ab\r\ncd"))
	f.Resize(30, 100)
	f.Write([]byte("e"))
	if row, col := cursor(t, f); row != 1 || col != 3 {
		t.Errorf("cursor %d,%d, want 1,3", row, col)
	}
	if rows, cols := size(t, f); rows != 30 || cols != 100 {
		t.Errorf("size %dx%d, want 30x100", rows, cols)
	}
}

// 追いつけないほど速く出力が来ても Write は待たず、溜まった分は捨てて始めの状態に戻る。
func TestFeedOverflowDropsInsteadOfBlocking(t *testing.T) {
	f := newFeed(t, 24, 80)
	chunk := bytes.Repeat([]byte("y\n"), 16<<10)
	dropped := false
	for i := range 4 * (4 << 20) / len(chunk) { // 溜めるのは 4 MiB まで
		if i == 2 {
			f.Resize(30, 100) // 溢れる前に溜まっている大きさの変更が、出力と一緒に捨てられない
		}
		if !f.Write(chunk) {
			dropped = true
		}
	}
	if !dropped {
		t.Skip("the emulator kept up with the writer; nothing was dropped on this machine")
	}
	size(t, f) // 溜まっている分が届くのを待つ。上限まで溜まっていると、次の出力も捨てられる
	if !f.Write([]byte("\x1b[2J\x1b[Hok")) {
		t.Fatal("the output after the overflow was dropped")
	}
	if row, col := cursor(t, f); row != 0 || col != 2 {
		t.Errorf("after overflow the emulator did not recover: cursor %d,%d", row, col)
	}
	if rows, cols := size(t, f); rows != 30 || cols != 100 {
		t.Errorf("size after overflow = %dx%d, want 30x100", rows, cols)
	}
}

// 画面の字は、行末の空白と終わりの空の行を落として、改行で終える。
func TestText(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"\r\n\r\n", ""},
		{"$ ls  \r\nfoo\r\n\r\n\r\n", "$ ls\nfoo\n"},
		{"  a\r\n\r\n  b", "  a\n\n  b\n"},
	} {
		f := newFeed(t, 24, 80)
		f.Write([]byte(c.in))
		if got, err := f.Text(0, 10*time.Second); err != nil || got != c.want {
			t.Errorf("the text of %q = %q, %v, want %q", c.in, got, err, c.want)
		}
	}
}

// 閉じたあとは、待たせずに断る。
func TestClosedFeed(t *testing.T) {
	f := newFeed(t, 24, 80)
	f.Close()
	if r := <-f.Snapshot(0); !errors.Is(r.Err, screen.ErrUnavailable) {
		t.Errorf("snapshot: %v", r.Err)
	}
	if _, err := f.Text(0, 10*time.Second); !errors.Is(err, screen.ErrUnavailable) {
		t.Errorf("text: %v", err)
	}
}
