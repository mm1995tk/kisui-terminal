package unixsock

// fd を渡す・受け取る（SCM_RIGHTS）。

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/handover"
)

const (
	// fdBatch は SCM_RIGHTS 1 回で送る fd の数。
	fdBatch = 64
	// fdRoomTimeout・fdRoomPoll は、fd を送る場所がバッファに空くのを待つ時間と、送り直す間隔（sendFDsBy）。
	fdRoomTimeout = 10 * time.Second
	fdRoomPoll    = 5 * time.Millisecond
)

// FDList は、送る fd の並び。持っているものの番号をそのまま使う（止めている間は閉じないので、
// 送り終えるまで有効）。Fd() は呼ばない（呼ぶと fd が blocking になり、失敗して戻したあとに困る）。
type FDList []int

// Add は sc の fd を並びに足し、その位置を返す。
func (l *FDList) Add(sc syscall.Conn) (int, error) {
	rc, err := sc.SyscallConn()
	if err != nil {
		return -1, err
	}
	var fd int
	if err := rc.Control(func(f uintptr) { fd = int(f) }); err != nil {
		return -1, err
	}
	*l = append(*l, fd)
	return len(*l) - 1, nil
}

// SendFDs は fds を fdBatch ずつ送る。1 回は 1 バイト（その回の数）に SCM_RIGHTS を付けたもの。
func SendFDs(c *net.UnixConn, fds []int) error {
	return sendFDsBy(func(b, oob []byte) error {
		_, _, err := c.WriteMsgUnix(b, oob, nil)
		return err
	}, fds, time.Now().Add(fdRoomTimeout))
}

// sendFDsBy は、write で fds を送る。
//
// macOS の Unix ドメインソケットは、相手がまだ読んでいない分だけ、送る側のバッファの上限を下げる。上限が付けた SCM_RIGHTS より
// 小さくなると、空くのを待たずに EMSGSIZE（message too long）を返す。直前に送った state がバッファに残っている間に起きるので、
// until まで、相手が読むのを待って送り直す。待つたびに 1 回の数も減らす（受ける側は、1 回にいくつ来ても受け取れる）。
func sendFDsBy(write func(b, oob []byte) error, fds []int, until time.Time) error {
	batch := fdBatch
	for len(fds) > 0 {
		n := min(len(fds), batch)
		err := write([]byte{byte(n)}, syscall.UnixRights(fds[:n]...))
		if errors.Is(err, syscall.EMSGSIZE) && time.Now().Before(until) {
			batch = max(n/2, 1)
			time.Sleep(fdRoomPoll)
			continue
		}
		if err != nil {
			return err
		}
		fds = fds[n:]
	}
	return nil
}

// RecvFDs は SendFDs が送った n 個の fd を受ける。受けた fd は close-on-exec（net が付ける）。
func RecvFDs(c *net.UnixConn, n int) ([]int, error) {
	var out []int
	buf := make([]byte, 1)
	oob := make([]byte, syscall.CmsgSpace(fdBatch*4))
	for len(out) < n {
		read, oobn, flags, _, err := c.ReadMsgUnix(buf, oob)
		if err == nil && read == 0 {
			err = io.ErrUnexpectedEOF // ストリームの ReadMsgUnix は、相手が閉じても EOF を返さない
		}
		if err != nil {
			closeFDs(out)
			return nil, err
		}
		msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
		if err != nil {
			closeFDs(out)
			return nil, err
		}
		var got []int
		for i := range msgs {
			fds, err := syscall.ParseUnixRights(&msgs[i])
			if err == nil {
				got = append(got, fds...)
			}
		}
		out = append(out, got...)
		if flags&syscall.MSG_CTRUNC != 0 || len(got) != int(buf[0]) {
			closeFDs(out)
			return nil, errors.New("file descriptors were cut off")
		}
	}
	return out, nil
}

func closeFDs(fds []int) {
	for _, fd := range fds {
		syscall.Close(fd)
	}
}

// FDTable は受け取った fd。Take で 1 つずつ使い、失敗したら CloseUnused で使っていないものを閉じる。
type FDTable struct {
	fds  []int
	used []bool
}

// NewFDTable は、RecvFDs が受けた fds の表。
func NewFDTable(fds []int) *FDTable { return &FDTable{fds: fds, used: make([]bool, len(fds))} }

// Take は i 番目の fd を *os.File にする（以後の持ち主は呼んだ側）。
func (ft *FDTable) Take(i int, name string) (*os.File, error) {
	if i < 0 || i >= len(ft.fds) || ft.used[i] {
		return nil, fmt.Errorf("bad file descriptor index %d", i)
	}
	ft.used[i] = true
	return os.NewFile(uintptr(ft.fds[i]), name), nil
}

// Listener は i 番目の fd を待ち受けにする。自分で作ったときと同じく、閉じたら消すようにする。
func (ft *FDTable) Listener(i int, name string) (*net.UnixListener, error) {
	f, err := ft.Take(i, name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ln, err := net.FileListener(f)
	if err != nil {
		return nil, err
	}
	ul, ok := ln.(*net.UnixListener)
	if !ok {
		ln.Close()
		return nil, fmt.Errorf("%s is not a Unix socket", name)
	}
	ul.SetUnlinkOnClose(true)
	return ul, nil
}

// Conn は i 番目の fd を接続にする。
func (ft *FDTable) Conn(i int, name string) (net.Conn, error) {
	f, err := ft.Take(i, name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return net.FileConn(f)
}

// UnixConn は i 番目の fd を Unix ソケットの接続にする。
func (ft *FDTable) UnixConn(i int, name string) (*net.UnixConn, error) {
	c, err := ft.Conn(i, name)
	if err != nil {
		return nil, err
	}
	uc, ok := c.(*net.UnixConn)
	if !ok {
		c.Close()
		return nil, fmt.Errorf("%s is not a Unix socket", name)
	}
	return uc, nil
}

// CloseUnused は、まだ使っていない fd を閉じる。
func (ft *FDTable) CloseUnused() {
	for i, fd := range ft.fds {
		if !ft.used[i] {
			closeFD(fd)
		}
	}
}

func closeFD(fd int) { _ = os.NewFile(uintptr(fd), "").Close() }

// PauseListener は、引き継ぎのために、ln の accept を期限で止める。閉じても消さないようにしておく。戻す処理は undo に渡す。
func PauseListener(ln *net.UnixListener, undo func(func())) error {
	ln.SetUnlinkOnClose(false)
	undo(func() { ln.SetUnlinkOnClose(true) })
	if err := ln.SetDeadline(handover.PastDeadline); err != nil {
		return err
	}
	undo(func() { _ = ln.SetDeadline(time.Time{}) })
	return nil
}
