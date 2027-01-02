// Package regular is support/regular (it reads only regular files) with its
// error in the language of the UI.
package regular

import (
	"errors"
	"os"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// Open opens p for reading when it is a regular file (a symlink is
// followed).
func Open(p string) (*os.File, os.FileInfo, error) {
	f, st, err := regular.Open(p)
	return f, st, translated(p, err)
}

// Read reads the regular file p, or reports ok false when it cannot be read,
// is not a regular file or is larger than limit bytes.
func Read(p string, limit int64) (b []byte, ok bool) {
	b, err := regular.Read(p, limit)
	return b, err == nil
}

// ReadFile reads the regular file p whole (see Open). It is for
// what is read whatever its size; Read takes a limit.
func ReadFile(p string) ([]byte, error) {
	b, err := regular.ReadFile(p)
	return b, translated(p, err)
}

func translated(p string, err error) error {
	if errors.Is(err, regular.ErrNotRegular) {
		return msg.Err1(dict.Dict.NotRegular, p)
	}
	return err
}
