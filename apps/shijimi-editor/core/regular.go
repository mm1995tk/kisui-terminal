package core

import (
	"io"
	"os"

	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// openRegular opens p for reading when it is a regular file (a symlink is
// followed). A device, a FIFO or a socket is refused: reading /dev/zero never
// ends and opening a FIFO waits for a writer. The file is checked before it is
// opened and again after, in case it was replaced in between.
func openRegular(p string) (*os.File, os.FileInfo, error) {
	// look before opening: opening a FIFO waits for a writer
	if st, err := os.Stat(p); err != nil {
		return nil, nil, err
	} else if !st.Mode().IsRegular() {
		return nil, nil, msg.Err("app.notregular", p)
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
		return nil, nil, msg.Err("app.notregular", p)
	}
	return f, st, nil
}

// readRegular reads the regular file p, or reports ok false when it is not a
// regular file or is larger than limit bytes. It reads at most limit+1 bytes,
// so a file that grows while it is read does not get past the limit.
func readRegular(p string, limit int64) (b []byte, ok bool) {
	f, st, err := openRegular(p)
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

// readRegularFile reads the regular file p whole (see openRegular). It is for
// what is read whatever its size; readRegular takes a limit.
func readRegularFile(p string) ([]byte, error) {
	f, _, err := openRegular(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
