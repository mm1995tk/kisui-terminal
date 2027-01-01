// Package regular reads only regular files: a device, a FIFO or a socket is
// refused, because reading a device may never end and opening a FIFO waits for
// a writer. The linters stop a direct os.Open or os.ReadFile elsewhere
// (forbidigo in .golangci.yml).
package regular

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"syscall"
)

var (
	// ErrNotRegular is in the error for what is not a regular file.
	ErrNotRegular = errors.New("not a regular file")
	// ErrTooLarge is in the error for a file over the limit of Read.
	ErrTooLarge = errors.New("the file is too large")
)

// Open opens p for reading when it is a regular file (a symlink is followed).
// It is looked at before it is opened, and again after in case it was replaced
// in between; O_NONBLOCK keeps the opening from waiting then.
func Open(p string) (*os.File, fs.FileInfo, error) {
	st, err := os.Stat(p)
	if err != nil {
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, nil, &fs.PathError{Op: "open", Path: p, Err: ErrNotRegular}
	}
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	st, err = f.Stat()
	if err == nil && !st.Mode().IsRegular() {
		err = &fs.PathError{Op: "open", Path: p, Err: ErrNotRegular}
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, st, nil
}

// Read reads the regular file p when it is at most limit bytes. It reads at
// most limit+1 bytes, so a file that grows while it is read does not get past
// the limit. Use it for a file someone else may have made, such as what is in
// a folder the user opens.
func Read(p string, limit int64) ([]byte, error) {
	f, st, err := Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tooLarge := &fs.PathError{Op: "read", Path: p, Err: ErrTooLarge}
	if st.Size() > limit {
		return nil, tooLarge
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, tooLarge
	}
	return b, nil
}

// ReadFile reads the regular file p whole, whatever its size. It is for the
// user's own files and those the app itself writes.
func ReadFile(p string) ([]byte, error) {
	f, _, err := Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
