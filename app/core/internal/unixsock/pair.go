// Package unixsock は、Unix ソケットでだけできることの道具：つながった組を作る、開いたファイル（fd）を別のプロセスに渡す、
// 相手のプロセスを OS に聞く。何を渡すか・なぜ聞くかは知らない。
package unixsock

import (
	"net"
	"os"
	"syscall"
)

// Pair は Unix ソケットの組。mine はこちらで使う端、theirs は子のプロセスに渡す端（渡したら閉じる）。
func Pair(name string) (mine *net.UnixConn, theirs *os.File, err error) {
	syscall.ForkLock.RLock()
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(pair[0])
		syscall.CloseOnExec(pair[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, err
	}
	f, theirs := os.NewFile(uintptr(pair[0]), name), os.NewFile(uintptr(pair[1]), name)
	defer f.Close()
	c, err := net.FileConn(f)
	if err != nil {
		theirs.Close()
		return nil, nil, err
	}
	return c.(*net.UnixConn), theirs, nil
}
