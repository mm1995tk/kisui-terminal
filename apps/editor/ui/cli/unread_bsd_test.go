//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package cli

// unreadInput is the ioctl for how much input waits to be read (FIONREAD).
const unreadInput = 0x4004667f
