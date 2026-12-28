package server

// 引き継ぎの、新しい serve の側（`kisui serve --handover`）。手順は handover.go の先頭を見る。

import (
	"errors"
	"fmt"
	"maps"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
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
	if err := srv.adoptTerms(st, ft); err != nil {
		return nil, err
	}
	srv.adoptWorkspaces(st)
	if err := srv.adoptPrimary(st, ft); err != nil {
		return nil, err
	}
	srv.adoptProxy(st, ft)
	if err := srv.adoptApps(st, ft); err != nil {
		return nil, err
	}
	if err := srv.adoptAppRuns(st, ft); err != nil {
		return nil, err
	}
	return srv, nil
}

// adoptTerms はペインと、その中のものを作り直す。
func (s *Server) adoptTerms(st *handoverState, ft *fdTable) error {
	s.panes.next = st.NextTerm
	for _, ht := range st.Terms {
		t, err := s.adoptTerm(ht, ft)
		if err != nil {
			return fmt.Errorf("terminal %s: %w", ht.ID, err)
		}
		s.panes.list[ht.ID] = &pane{
			id: ht.ID, wsID: ht.Workspace, token: ht.Token, ancestors: ht.Ancestors, prog: t,
			mu: sync.Mutex{}, name: ht.Name, keepOnExit: ht.KeepOnExit, standIn: false,
		}
	}
	return nil
}

// adoptTerm は、ペイン 1 つの中のものを作り直す。
func (s *Server) adoptTerm(ht handoverTerm, ft *fdTable) (*apphost.Program, error) {
	var ptmx *os.File
	if ht.Alive {
		var err error
		if ptmx, err = ft.take(ht.FD, "/dev/ptmx"); err != nil {
			return nil, err
		}
	}
	return s.terms.Adopt(ht.ID, apphost.TerminalHandover{
		Alive: ht.Alive, PID: ht.PID, Cwd: ht.Cwd, Title: ht.Title, Cols: ht.Cols, Rows: ht.Rows,
		PTY:       ptmx,
		RingStart: ht.RingStart,
		Ring:      ht.Ring,
		Sent:      ht.Sent,
		Acked:     ht.Acked,
		Screen:    ht.Screen,
	})
}

// adoptWorkspaces はワークスペースを作り直す。
func (s *Server) adoptWorkspaces(st *handoverState) {
	w := s.ws
	w.next, w.nextExtra, w.focus = st.NextWorkspace, st.NextExtra, st.Focus
	for _, hw := range st.Workspaces {
		x := &wsState{
			id:        hw.ID,
			seq:       hw.Seq,
			focus:     hw.Focus,
			focusTerm: hw.FocusTerm,
			folder:    hw.Folder,
			label:     hw.Label,
			shell:     hw.Shell,
			gws:       hw.Gws,
			extras:    s.knownExtras(hw.Extras),
			places:    maps.Clone(hw.Places),
			layout:    oldLayout(hw.Layout),
		}
		for i, e := range x.extras {
			x.extras[i].EnvPath = hw.AppPaths[e.ID]
			x.extras[i].Ancestors = hw.ExtraAncestors[e.ID]
		}
		w.reg[x.id] = x
	}
}

// adoptPrimary は serve-primary.rpc の待ち受けを受け取る。ペインの shj が名乗った接続（この serve は使わない）を渡す、
// 前の版の serve からなら、その接続は閉じる。
func (s *Server) adoptPrimary(st *handoverState, ft *fdTable) error {
	if st.PrimaryLn >= 0 {
		ln, err := ft.listener(st.PrimaryLn, "serve-primary.rpc")
		if err != nil {
			return err
		}
		s.adopted.primaryLn, s.adopted.primaryPath = ln, st.PrimaryPath
	}
	for _, l := range st.Links {
		c, err := ft.conn(l.FD, "announced connection")
		if err != nil {
			return err
		}
		c.Close()
	}
	return nil
}

// startAdopted は引き継いだものを動かし始める（Serve から、接続を受ける前に呼ぶ）。
func (s *Server) startAdopted(ad *adoption) {
	s.panes.mu.Lock()
	for _, p := range s.panes.list {
		if p.prog.State().Alive {
			p.prog.Handover.Resume()
		}
	}
	s.panes.mu.Unlock()
	if ad.primaryLn != nil {
		s.servePrimary(ad.primaryLn, ad.primaryPath)
	} else {
		s.startPrimary()
	}
	s.ws.recompute()
	s.startAdoptedProxy()
	for _, a := range s.apps.all() {
		a.run()
	}
	s.startAppRuns()
	// 終わっているのに残っているペインは、残す印（keepOnExit）のあるものを除いて閉じる。この serve は、終わったペインを自分で
	// 閉じる（programExited）。#552 より前の serve は、分割したターミナルを閉じるのを Window に任せていたので、Window が
	// つながっていない間に終わったものが残っていることがある
	for _, p := range s.panes.all() {
		if !p.prog.State().Alive {
			s.ws.programExited(p.id, p.prog)
		}
	}
	// この serve の知らない種類のペイン（knownExtras）だけだったワークスペース
	s.ws.addMissingTerminals(noPanes)
}

// dropAdopted は、動かし始める前にやめたときに、受け取ったものを閉じる（シェルに合図は送らない）。
func (s *Server) dropAdopted() {
	for _, p := range s.panes.all() {
		p.prog.Handover.Release()
	}
	s.ln.SetUnlinkOnClose(false)
	s.ln.Close()
	s.dropApps()
	s.proxy.shutdown()
	if ad := s.adopted; ad != nil {
		if ad.primaryLn != nil {
			ad.primaryLn.SetUnlinkOnClose(false)
			ad.primaryLn.Close()
		}
	}
}

func closeFD(fd int) { _ = os.NewFile(uintptr(fd), "").Close() }
