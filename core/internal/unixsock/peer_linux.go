package unixsock

import "golang.org/x/sys/unix"

// socketPeerPID は、unix ソケット fd の相手（つないだプロセス）の pid。
func socketPeerPID(fd int) (int, error) {
	cred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return 0, err
	}
	return int(cred.Pid), nil
}
