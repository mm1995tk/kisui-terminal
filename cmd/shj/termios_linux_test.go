package main_test

import "golang.org/x/sys/unix"

const (
	getTermios = unix.TCGETS
	// setTermiosFlush also discards the input that was not read.
	setTermiosFlush = unix.TCSETSF
	// unreadInput is the ioctl for how much input waits to be read.
	unreadInput = unix.TIOCINQ
)
