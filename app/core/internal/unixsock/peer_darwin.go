package unixsock

import "golang.org/x/sys/unix"

// socketPeerPID は、unix ソケット fd の相手（つないだプロセス）の pid。
func socketPeerPID(fd int) (int, error) {
	return unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)
}
