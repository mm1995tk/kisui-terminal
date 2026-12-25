package shj

import "golang.org/x/sys/unix"

const (
	getTermios = unix.TCGETS
	// setTermiosFlush also discards the input that was not read.
	setTermiosFlush = unix.TCSETSF
	// noKey in Termios.Cc is no key (_POSIX_VDISABLE).
	noKey = 0
)
