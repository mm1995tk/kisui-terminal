package ctl

import (
	"io/fs"
	"os"
	"syscall"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

// CheckSocketDir checks that dir can hold the sockets of this user: it is a
// directory itself (not a symbolic link to one), it belongs to this user, and
// its permission is 0700, so that no other user can put a socket there or
// reach one. It changes nothing: a directory that does not pass is not used,
// and the error (a *msg.Error with a "socketdir." key) says why. A directory
// that is not there is the error of os.Lstat (fs.ErrNotExist).
func CheckSocketDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if fi.Mode()&fs.ModeSymlink != 0 {
		return msg.Err("socketdir.symlink", dir)
	}
	if !fi.IsDir() {
		return msg.Err("socketdir.notdir", dir)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return msg.Err("socketdir.notdir", dir)
	}
	if st.Uid != uint32(os.Getuid()) {
		return msg.Err("socketdir.owner", dir, int(st.Uid), os.Getuid())
	}
	if perm := fi.Mode().Perm(); perm != 0o700 {
		return msg.Err("socketdir.mode", dir, uint32(perm))
	}
	return nil
}
