package server

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// 相手が読むまで場所が無い（macOS の EMSGSIZE）とき、待って、数を減らしながら全部を順に送る。
func TestSendFDsWaitsForRoom(t *testing.T) {
	fds := make([]int, 150)
	for i := range fds {
		fds[i] = i
	}
	refuse := 3
	var got []int
	err := sendFDsBy(func(b, oob []byte) error {
		if refuse > 0 {
			refuse--
			return os.NewSyscallError("sendmsg", syscall.EMSGSIZE)
		}
		msgs, err := syscall.ParseSocketControlMessage(oob)
		if err != nil {
			return err
		}
		sent, err := syscall.ParseUnixRights(&msgs[0])
		if err != nil {
			return err
		}
		if int(b[0]) != len(sent) {
			t.Errorf("the byte says %d, but %d were attached", b[0], len(sent))
		}
		got = append(got, sent...)
		return nil
	}, fds, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(fds) {
		t.Errorf("sent %v", got)
	}
}

func TestSendFDsGivesUp(t *testing.T) {
	err := sendFDsBy(func(_, _ []byte) error { return syscall.EMSGSIZE }, []int{1}, time.Now().Add(20*time.Millisecond))
	if !errors.Is(err, syscall.EMSGSIZE) {
		t.Errorf("after the deadline: %v", err)
	}
	calls := 0
	err = sendFDsBy(func(_, _ []byte) error { calls++; return syscall.EPIPE }, []int{1}, time.Now().Add(time.Minute))
	if !errors.Is(err, syscall.EPIPE) || calls != 1 {
		t.Errorf("another error: %v after %d calls", err, calls)
	}
}

// 直前の 1 通がバッファに残っている間に fd を送っても、全部届く（macOS では、残りの場所が足りないと EMSGSIZE になる）。
func TestSendFDsRightAfterAFrame(t *testing.T) {
	const n = 30
	fds := make([]int, n)
	for i := range fds {
		fds[i] = int(os.Stdin.Fd())
	}
	// macOS の Unix ドメインソケットの既定のバッファ（8 KiB）の前後と、それよりずっと大きいもの
	for _, size := range []int{7900, 8000, 8100, 8150, 100_000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			a, f, err := socketpair("test")
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			c, err := net.FileConn(f)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			b := c.(*net.UnixConn)
			defer b.Close()
			sent := make(chan error, 1)
			go func() {
				err := writeFrame(a, handoverMsg{
					Type:     "error",
					Error:    strings.Repeat("x", size),
					Versions: nil,
					PID:      0,
					State:    nil,
					Accepts:  nil,
				})
				if err == nil {
					err = sendFDs(a, fds)
				}
				sent <- err
			}()
			time.Sleep(50 * time.Millisecond) // 相手が読み始める前に、送る側をバッファいっぱいまで進める
			var m handoverMsg
			if err := readFrame(b, &m); err != nil {
				t.Fatal(err)
			}
			got, err := recvFDs(b, n)
			if err != nil {
				t.Error(err)
			}
			closeFDs(got)
			if err := <-sent; err != nil {
				t.Error(err)
			}
		})
	}
}
