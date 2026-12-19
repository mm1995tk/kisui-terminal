package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/regular"
)

// Only regular files are read: a device or a FIFO, also behind a symlink, is
// refused instead of read without end or waited on.
func TestReadOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if _, ok := readTextLines(zero); ok {
		t.Error("/dev/zero behind a symlink was read")
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		// with no writer, opening it would wait for ever
		done := make(chan bool)
		go func() {
			_, ok := readTextLines(fifo)
			done <- ok
		}()
		select {
		case ok := <-done:
			if ok {
				t.Error("a FIFO was read")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("reading a FIFO waited for a writer")
		}
	}
	text := filepath.Join(dir, "a.txt")
	os.WriteFile(text, []byte("hello\n"), 0o644)
	if lines, ok := readTextLines(text); !ok || lines[0] != "hello" {
		t.Errorf("a regular file: %q, %v", lines, ok)
	}
}

// A symlink that points out of the folder is neither searched nor replaced.
func TestSearchSkipsSymlinksOutOfTheFolder(t *testing.T) {
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("needle\n"), 0o644)
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "in.txt"), []byte("needle\n"), 0o644)
	os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "out.txt"))
	os.Symlink(filepath.Join(root, "in.txt"), filepath.Join(root, "alias.txt"))
	res := SearchProject(root, SearchOpts{Query: "needle"}, nil, func() bool { return false })
	var got []string
	for _, h := range res.Hits {
		got = append(got, filepath.Base(h.Path))
	}
	joined := strings.Join(got, ",")
	if strings.Contains(joined, "out.txt") || !strings.Contains(joined, "in.txt") || !strings.Contains(joined, "alias.txt") {
		t.Fatalf("hits = %v", got)
	}
}

// A folder that git lists from its index but that is a symlink out of the
// folder in the working tree is not searched.
func TestSearchSkipsFoldersLinkedOutOfTheFolder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "x.txt"), []byte("needle\n"), 0o644)
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "d"), 0o755)
	os.WriteFile(filepath.Join(root, "d", "x.txt"), []byte("other\n"), 0o644)
	os.WriteFile(filepath.Join(root, "in.txt"), []byte("needle\n"), 0o644)
	for _, args := range [][]string{{"init", "-q"}, {"add", "d/x.txt", "in.txt"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	os.RemoveAll(filepath.Join(root, "d"))
	if err := os.Symlink(outside, filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	res := SearchProject(root, SearchOpts{Query: "needle"}, nil, func() bool { return false })
	var got []string
	for _, h := range res.Hits {
		got = append(got, h.Path)
	}
	if len(got) != 1 || filepath.Base(got[0]) != "in.txt" {
		t.Fatalf("hits = %v", got)
	}
}

// A name inside the folder that starts with two dots is inside.
func TestInRootTwoDots(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "p")
	for p, want := range map[string]bool{
		"/p/..notes.txt": true,
		"/p/a/..b":       true,
		"/p":             true,
		"/q":             false,
		"/p/../q":        false,
		"/":              false,
	} {
		if got := inRoot(root, filepath.FromSlash(p)); got != want {
			t.Errorf("inRoot(%s) = %v, want %v", p, got, want)
		}
	}
}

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
