package shj

import "golang.org/x/sys/unix"

// unreadInput is the ioctl for how much input waits to be read.
const unreadInput = unix.TIOCINQ
