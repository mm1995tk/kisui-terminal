//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package main_test

import "golang.org/x/sys/unix"

const (
	getTermios = unix.TIOCGETA
	// setTermiosFlush also discards the input that was not read.
	setTermiosFlush = unix.TIOCSETAF
	// unreadInput is the ioctl for how much input waits to be read (FIONREAD).
	unreadInput = 0x4004667f
)
