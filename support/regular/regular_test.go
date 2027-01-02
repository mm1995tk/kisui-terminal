package regular_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// within fails the test when f does not return soon.
func within(t *testing.T, f func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		panic("the read does not return")
	}
}

func TestReadsOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	device := filepath.Join(dir, "device")
	if err := os.Symlink("/dev/zero", device); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{device, fifo, dir} {
		if err := within(t, func() error { _, err := regular.ReadFile(p); return err }); !errors.Is(err, regular.ErrNotRegular) {
			t.Errorf("ReadFile(%s): %v", p, err)
		}
		if err := within(t, func() error { _, err := regular.Read(p, 10); return err }); !errors.Is(err, regular.ErrNotRegular) {
			t.Errorf("Read(%s): %v", p, err)
		}
	}
	if _, err := regular.ReadFile(filepath.Join(dir, "none")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
}

func TestReadStopsAtTheLimit(t *testing.T) {
	dir := t.TempDir()
	p, link := filepath.Join(dir, "f"), filepath.Join(dir, "link")
	if err := os.WriteFile(p, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p, link); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{p, link} {
		if b, err := regular.Read(p, 5); err != nil || string(b) != "12345" {
			t.Errorf("at the limit: %q, %v", b, err)
		}
		if _, err := regular.Read(p, 4); !errors.Is(err, regular.ErrTooLarge) {
			t.Errorf("over the limit: %v", err)
		}
	}
}
