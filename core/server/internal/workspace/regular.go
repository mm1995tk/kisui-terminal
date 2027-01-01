package workspace

import (
	"errors"
	"os"
	"syscall"
)

var (
	errNotRegular = errors.New("not a regular file")
	errTooLarge   = errors.New("the file is too large")
)

// openRegular は、p が普通のファイル（シンボリックリンクはたどる）で、limit バイト以下のときだけ開く。
// デバイスは読み終わらないことがあり、FIFO は開くだけで相手を待つので、開く前に確かめる。
// 確かめてから開くまでに置き換わることがあるので、待たずに開き（O_NONBLOCK）、開いた後にも確かめる。
// 開いた後に大きくなることはあるので、読む側も limit で止める。
func openRegular(p string, limit int64) (*os.File, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if err := checkRegular(fi, limit); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	fi, err = f.Stat()
	if err == nil {
		err = checkRegular(fi, limit)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func checkRegular(fi os.FileInfo, limit int64) error {
	if !fi.Mode().IsRegular() {
		return errNotRegular
	}
	if fi.Size() > limit {
		return errTooLarge
	}
	return nil
}
