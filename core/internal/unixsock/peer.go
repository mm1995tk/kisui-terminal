package unixsock

import (
	"errors"
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

// PeerSession は、unix ソケットの接続 c の相手（つないだプロセス）のセッションの id。相手の pid は、名乗らせずに OS に聞く。
//
// ペインのシェルは、PTY を作るときにセッションのリーダーになる（id はシェルの pid）。シェルから始めたプログラムは、子の子や
// 入れ子のシェルでも、同じセッションにいる。別の端末（script・エディタの中のターミナル・マルチプレクサ）の中のものは、違う。
func PeerSession(c net.Conn) (int, error) {
	sc, ok := c.(syscall.Conn)
	if !ok {
		return 0, errors.ErrUnsupported
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return 0, err
	}
	var pid int
	var perr error
	if err := raw.Control(func(fd uintptr) { pid, perr = socketPeerPID(int(fd)) }); err != nil {
		return 0, err
	}
	if perr != nil {
		return 0, perr
	}
	if pid <= 0 { // 別の pid 名前空間などで見えない相手。Getsid(0) は、この serve 自身のセッションになる
		return 0, errors.New("the process of the other side is not visible")
	}
	return unix.Getsid(pid)
}
