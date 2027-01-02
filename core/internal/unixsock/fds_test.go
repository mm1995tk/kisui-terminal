package unixsock_test

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
)

// writer は、1 回の送りを受ける、接続の代わり。
type writer func(b, oob []byte) error

func (w writer) WriteMsgUnix(b, oob []byte, _ *net.UnixAddr) (n, oobn int, err error) {
	return len(b), len(oob), w(b, oob)
}

// 相手が読むまで場所が無い（macOS の EMSGSIZE）とき、待って、数を減らしながら全部を順に送る。
func TestSendFDsWaitsForRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fds := make([]int, 150)
		for i := range fds {
			fds[i] = i
		}
		refuse := 3
		var got []int
		err := unixsock.SendFDs(writer(func(b, oob []byte) error {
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
		}), fds)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, fds) {
			t.Errorf("sent %v", got)
		}
	})
}

// 場所がずっと空かなければ、やがてあきらめる。ほかの失敗では、送り直さない。
func TestSendFDsGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		err := unixsock.SendFDs(writer(func(_, _ []byte) error { calls++; return syscall.EMSGSIZE }), []int{1})
		if !errors.Is(err, syscall.EMSGSIZE) || calls < 2 {
			t.Errorf("after the deadline: %v after %d calls", err, calls)
		}
		calls = 0
		err = unixsock.SendFDs(writer(func(_, _ []byte) error { calls++; return syscall.EPIPE }), []int{1})
		if !errors.Is(err, syscall.EPIPE) || calls != 1 {
			t.Errorf("another error: %v after %d calls", err, calls)
		}
	})
}

// 直前に書いたものがバッファに残っている間に fd を送っても、全部届く（macOS では、残りの場所が足りないと EMSGSIZE になる）。
func TestSendFDsRightAfterAFrame(t *testing.T) {
	const n = 30
	fds := make([]int, n)
	for i := range fds {
		fds[i] = int(os.Stdin.Fd())
	}
	// macOS の Unix ドメインソケットの既定のバッファ（8 KiB）の前後と、それよりずっと大きいもの
	for _, size := range []int{7900, 8000, 8100, 8150, 100_000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			a, f, err := unixsock.Pair("test")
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
				_, err := a.Write(make([]byte, size))
				if err == nil {
					err = unixsock.SendFDs(a, fds)
				}
				sent <- err
			}()
			time.Sleep(50 * time.Millisecond) // 相手が読み始める前に、送る側をバッファいっぱいまで進める
			if _, err := io.ReadFull(b, make([]byte, size)); err != nil {
				t.Fatal(err)
			}
			got, err := unixsock.RecvFDs(b, n)
			if err != nil {
				t.Error(err)
			}
			unixsock.NewFDTable(got).CloseUnused()
			if err := <-sent; err != nil {
				t.Error(err)
			}
		})
	}
}

// 途中で相手がいなくなったら、それまでに受けた fd を閉じて、失敗を返す。
func TestRecvFDsClosesWhatItGotWhenCutOff(t *testing.T) {
	a, f, err := unixsock.Pair("test")
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.FileConn(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := unixsock.SendFDs(a, []int{int(w.Fd())}); err != nil {
		t.Fatal(err)
	}
	a.Close()
	w.Close()
	if got, err := unixsock.RecvFDs(c.(*net.UnixConn), 2); !errors.Is(err, io.ErrUnexpectedEOF) || got != nil {
		t.Errorf("got %v, %v", got, err)
	}
	_ = r.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := r.Read(make([]byte, 1)); !errors.Is(err, io.EOF) { // 書く側がどこにも残っていない
		t.Errorf("the received end of the pipe stays open: %v", err)
	}
}
