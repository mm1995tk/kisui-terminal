//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package shj

import "golang.org/x/sys/unix"

const (
	getTermios = unix.TIOCGETA
	// setTermiosFlush also discards the input that was not read.
	setTermiosFlush = unix.TIOCSETAF
	// noKey in Termios.Cc is no key (_POSIX_VDISABLE).
	noKey = 0xff
)
