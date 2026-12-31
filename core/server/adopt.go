package server

// 引き継ぎの、新しい serve の側（`kisui serve --handover`）。手順は handover.go の先頭を見る。

import (
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/workspace"
)

// adoptStateTimeout は、hello を送ってから状態が届くまで待つ時間。
const adoptStateTimeout = 2 * time.Minute

// adoption は前の serve から受け取って、Serve で動かし始めるもの。
type adoption struct {
	primaryLn   *net.UnixListener // nil なら serve-primary.rpc を新しく開く
	primaryPath string
}

// Adopt は、fd 3（f）でつながった古い serve から状態を受け取って、引き継いだ Server を作る。
// 返した Server は Serve で動かし始める（PTY を読み、待ち受ける）。失敗したら、古い serve が
// 動き続けるので、受け取った fd は閉じるだけにする（シェルに合図は送らない）。
func Adopt(opts Options, f *os.File) (*Server, error) {
	if opts.Terminal == nil {
		f.Close()
		return nil, errNoTerminal
	}
	c, err := net.FileConn(f)
	f.Close()
	if err != nil {
		return nil, err
	}
	conn, ok := c.(*net.UnixConn)
	if !ok {
		c.Close()
		return nil, errors.New("handover: fd 3 is not a Unix socket")
	}
	defer conn.Close()
	// 時間のかかる準備（画面の状態を持つ wasm のコンパイル）は、古い serve を止める前に済ませておく（止めている時間を短くする）。
	opts.Terminal.Prepare()
	if err := writeFrame(conn, handoverMsg{
		Type:     "hello",
		Versions: handoverVersions,
		PID:      0,
		Error:    "",
		State:    nil,
		Accepts:  []string{acceptsApps, acceptsAppRuns},
	}); err != nil {
		return nil, err
	}
	_ = conn.SetReadDeadline(time.Now().Add(adoptStateTimeout))
	var m handoverMsg
	if err := readFrame(conn, &m); err != nil {
		return nil, fmt.Errorf("handover: %w", err)
	}
	if m.Type == "error" {
		return nil, fmt.Errorf("handover: the old kisui serve refused: %s", m.Error)
	}
	if m.Type != "state" || m.State == nil {
		return nil, fmt.Errorf("handover: unexpected message %q", m.Type)
	}
	fds, err := recvFDs(conn, m.State.FDs)
	if err != nil {
		return nil, fmt.Errorf("handover: %w", err)
	}
	srv, err := adoptState(opts, m.State, fds)
	if err != nil {
		_ = writeFrame(conn, handoverMsg{
			Type:     "error",
			Error:    err.Error(),
			Versions: nil,
			PID:      0,
			State:    nil,
			Accepts:  nil,
		})
		return nil, fmt.Errorf("handover: %w", err)
	}
	if err := writeFrame(conn, handoverMsg{
		Type:     "ready",
		PID:      os.Getpid(),
		Versions: nil,
		Error:    "",
		State:    nil,
		Accepts:  nil,
	}); err != nil {
		srv.dropAdopted()
		return nil, fmt.Errorf("handover: %w", err)
	}
	// go が来るか、古い serve が終わって接続が閉じたら、こちらのもの。引き継ぎをやめるとき、古い serve は
	// このプロセスを SIGKILL で止めるので、ここから先へは進まない。
	_ = conn.SetReadDeadline(time.Time{})
	var g handoverMsg
	_ = readFrame(conn, &g)
	srv.log.Info("handover: adopted", "terminals", len(m.State.Terms), "workspaces", len(m.State.Workspaces))
	return srv, nil
}

// fdTable は受け取った fd。take で 1 つずつ使い、失敗したら closeUnused で使っていないものを閉じる。
type fdTable struct {
	fds  []int
	used []bool
}

func newFDTable(fds []int) *fdTable { return &fdTable{fds: fds, used: make([]bool, len(fds))} }

// take は i 番目の fd を *os.File にする（以後の持ち主は呼んだ側）。
func (ft *fdTable) take(i int, name string) (*os.File, error) {
	if i < 0 || i >= len(ft.fds) || ft.used[i] {
		return nil, fmt.Errorf("bad file descriptor index %d", i)
	}
	ft.used[i] = true
	return os.NewFile(uintptr(ft.fds[i]), name), nil
}

// listener は i 番目の fd を待ち受けにする。自分で作ったときと同じく、閉じたら消すようにする。
func (ft *fdTable) listener(i int, name string) (*net.UnixListener, error) {
	f, err := ft.take(i, name)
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

// conn は i 番目の fd を接続にする。
func (ft *fdTable) conn(i int, name string) (net.Conn, error) {
	f, err := ft.take(i, name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return net.FileConn(f)
}

// unixConn は i 番目の fd を Unix ソケットの接続にする。
func (ft *fdTable) unixConn(i int, name string) (*net.UnixConn, error) {
	c, err := ft.conn(i, name)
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

func (ft *fdTable) closeUnused() {
	for i, fd := range ft.fds {
		if !ft.used[i] {
			closeFD(fd)
		}
	}
}

// adoptState は受け取った状態から Server を作る。まだ何も読まない。失敗したら受け取ったものを全部閉じる
// （シェルに合図は送らない。古い serve が動き続ける）。
func adoptState(opts Options, st *handoverState, fds []int) (_ *Server, err error) {
	ft := newFDTable(fds)
	var srv *Server
	defer func() {
		if err != nil {
			ft.closeUnused()
			if srv != nil {
				srv.dropAdopted()
			}
		}
	}()
	if !slices.Contains(handoverVersions, st.Version) {
		return nil, fmt.Errorf("unsupported handover version %d", st.Version)
	}
	if st.SocketPath != opts.SocketPath {
		return nil, fmt.Errorf("socket differs: the old kisui serve listens on %s, this one would on %s", st.SocketPath, opts.SocketPath)
	}
	if len(fds) != st.FDs {
		return nil, fmt.Errorf("got %d file descriptors, want %d", len(fds), st.FDs)
	}
	ln, err := ft.listener(st.Listener, "serve.rpc")
	if err != nil {
		return nil, err
	}
	srv = newServer(opts, ln)
	srv.serverID, srv.startedAt, srv.lastClient, srv.rev = st.ServerID, st.StartedAt, st.LastClient, st.Rev
	srv.adopted = &adoption{
		primaryLn:   nil,
		primaryPath: "",
	}
	for _, p := range srv.handoverParts() {
		if err := p.adopt(st, ft); err != nil {
			return nil, err
		}
	}
	return srv, nil
}

// startAdopted は引き継いだものを動かし始める（Serve から、接続を受ける前に呼ぶ）。
func (s *Server) startAdopted() {
	for _, p := range s.handoverParts() {
		p.resume()
	}
	// 終わっているのに残っているペインは、残す印（keepOnExit）のあるものを除いて閉じる。この serve は、終わったペインを自分で
	// 閉じる（programExited）。#552 より前の serve は、分割したターミナルを閉じるのを Window に任せていたので、Window が
	// つながっていない間に終わったものが残っていることがある
	for _, p := range s.panes.All() {
		if !p.Prog.State().Alive {
			s.ws.ProgramExited(p.ID, p.Prog)
		}
	}
	// この serve の知らない種類のペイン（knownExtras）だけだったワークスペース
	s.ws.AddMissingTerminals(workspace.NoPanes)
}

// dropAdopted は、動かし始める前にやめたときに、受け取ったものを閉じる（シェルに合図は送らない）。
func (s *Server) dropAdopted() {
	s.ln.SetUnlinkOnClose(false)
	s.ln.Close()
	for _, p := range s.handoverParts() {
		p.release()
	}
}

func closeFD(fd int) { _ = os.NewFile(uintptr(fd), "").Close() }
