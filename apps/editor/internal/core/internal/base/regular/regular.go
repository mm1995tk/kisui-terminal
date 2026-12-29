// Package regular reads only regular files: a device, a FIFO or a socket is
// refused, because reading /dev/zero never ends and opening a FIFO waits for a
// writer.
package regular

import (
	"io"
	"os"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Open opens p for reading when it is a regular file (a symlink is
// followed). A device, a FIFO or a socket is refused: reading /dev/zero never
// ends and opening a FIFO waits for a writer. The file is checked before it is
// opened and again after, in case it was replaced in between.
func Open(p string) (*os.File, os.FileInfo, error) {
	// look before opening: opening a FIFO waits for a writer
	if st, err := os.Stat(p); err != nil {
		return nil, nil, err
	} else if !st.Mode().IsRegular() {
		return nil, nil, msg.Err1(dict.Dict.NotRegular, p)
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		f.Close()
		return nil, nil, msg.Err1(dict.Dict.NotRegular, p)
	}
	return f, st, nil
}

// Read reads the regular file p, or reports ok false when it is not a
// regular file or is larger than limit bytes. It reads at most limit+1 bytes,
// so a file that grows while it is read does not get past the limit.
func Read(p string, limit int64) (b []byte, ok bool) {
	f, st, err := Open(p)
	if err != nil || st.Size() > limit {
		if f != nil {
			f.Close()
		}
		return nil, false
	}
	defer f.Close()
	b, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, false
	}
	return b, true
}

// ReadFile reads the regular file p whole (see Open). It is for
// what is read whatever its size; Read takes a limit.
func ReadFile(p string) ([]byte, error) {
	f, _, err := Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
