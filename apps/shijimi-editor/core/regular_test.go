package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/regular"
)

// An image whose header claims more pixels than the limit is not decoded.
func TestDecodeImageChecksTheSize(t *testing.T) {
	pngOf := func(w, h uint32) []byte {
		var b bytes.Buffer
		b.Write([]byte("\x89PNG\r\n\x1a\n"))
		ihdr := make([]byte, 13)
		binary.BigEndian.PutUint32(ihdr[0:], w)
		binary.BigEndian.PutUint32(ihdr[4:], h)
		ihdr[8], ihdr[9] = 8, 6 // 8 bits, RGBA
		binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
		chunk := append([]byte("IHDR"), ihdr...)
		b.Write(chunk)
		binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
		return b.Bytes()
	}
	v := NewImageViewFromData("big.png", pngOf(100000, 100000))
	if v.Img != nil || v.Err == nil {
		t.Fatalf("a huge image was decoded: %v", v.Err)
	}
}

// The other readers of files refuse a device or a FIFO too, and the diff of an
// untracked symlink is the path it points to, not what is there.
func TestOtherReadersReadOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if _, err := regular.ReadFile(zero); err == nil {
		t.Error("regular.ReadFile read /dev/zero")
	}
	if got := lineAt(&Core{}, zero, 0); got != "" {
		t.Errorf("lineAt read /dev/zero: %q", got)
	}
	f := untrackedFile(zero, "zero")
	if f == nil || f.Status != "added" || len(f.Hunks) != 1 || len(f.Hunks[0].Lines) != 1 || f.Hunks[0].Lines[0].Text != "/dev/zero" {
		t.Errorf("untracked symlink: %+v", f)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		if f := untrackedFile(fifo, "fifo"); f != nil {
			t.Errorf("untracked FIFO: %+v", f)
		}
		done := make(chan error)
		go func() {
			_, err := regular.ReadFile(fifo)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Error("a FIFO was read")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("waited on a FIFO")
		}
	}
}
