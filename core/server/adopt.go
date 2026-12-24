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

	"github.com/mm1995tk/kisui-terminal/core/internal/emulator"
)

// adoptStateTimeout は、hello を送ってから状態が届くまで待つ時間。
const adoptStateTimeout = 2 * time.Minute

// adoption は前の serve から受け取って、Serve で動かし始めるもの。
type adoption struct {
	primaryLn   *net.UnixListener // nil なら serve-primary.rpc を新しく開く
	primaryPath string
	links       []*primaryLink // 名乗った shj の接続
	gone        []*paneShj     // 接続を受け取らなかった shj（前の serve の中で切れた）。Serve で忘れる
}

// Adopt は、fd 3（f）でつながった古い serve から状態を受け取って、引き継いだ Server を作る。
// 返した Server は Serve で動かし始める（PTY と shj の接続を読み、待ち受ける）。失敗したら、古い serve が
// 動き続けるので、受け取った fd は閉じるだけにする（シェルに合図は送らない）。
func Adopt(opts Options, f *os.File) (*Server, error) {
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
	// wasm のコンパイルは、古い serve を止める前に済ませておく（止めている時間を短くする）。
	if em, err := emulator.New(1, 1); err == nil {
		em.Close()
	}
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
		links:       nil,
		gone:        nil,
	}
	if err := srv.adoptTerms(st, ft); err != nil {
		return nil, err
	}
	srv.adoptWorkspaces(st)
	if err := srv.adoptLinks(st, ft); err != nil {
		return nil, err
	}
	srv.adoptTree(st)
	srv.adoptProxy(st, ft)
	if err := srv.adoptApps(st, ft); err != nil {
		return nil, err
	}
	if err := srv.adoptAppRuns(st, ft); err != nil {
		return nil, err
	}
	return srv, nil
}

// adoptTerms はターミナルを作り直す。画面の状態は書き出しを新しいエミュレーターに書いて戻す。
func (s *Server) adoptTerms(st *handoverState, ft *fdTable) error {
	m := s.terms
	m.next = st.NextTerm
	for _, ht := range st.Terms {
		if ht.Cols <= 0 || ht.Rows <= 0 || ht.RingStart < 0 || ht.RingStart+int64(len(ht.Ring)) < ht.RingStart {
			return fmt.Errorf("terminal %s: bad state", ht.ID)
		}
		t := &terminal{
			mgr: m, id: ht.ID, pid: ht.PID, cwd: ht.Cwd, wsID: ht.Workspace, keepOnExit: ht.KeepOnExit, standIn: false, token: ht.Token,
			cols: ht.Cols, rows: ht.Rows, title: ht.Title, name: ht.Name, ancestors: ht.Ancestors, alive: ht.Alive,
			ring: make([]byte, ringSize), base: ht.RingStart, total: ht.RingStart,
			feed:    newScreenFeed(s.log, ht.Rows, ht.Cols),
			ptmx:    nil,
			cmd:     nil,
			process: nil,
			sendMu:  sync.Mutex{},
			inputMu: sync.Mutex{},
			mu:      sync.Mutex{},
			sent:    0,
			acked:   0,
			osc:     oscScan{state: 0, buf: nil},
			modes: modeScan{
				state:          0,
				priv:           false,
				bad:            false,
				params:         nil,
				bracketedPaste: false,
				appCursor:      false,
			},
			pumpDone: nil,
			pause: pauser{
				mu:      sync.Mutex{},
				pausing: false,
				parked:  nil,
				resume:  nil,
			},
		}
		t.ringAppend(ht.Ring)
		t.sent = min(max(ht.Sent, t.base), t.total)
		t.acked = min(max(ht.Acked, t.base), t.total)
		if len(ht.Screen) > 0 {
			t.feed.write(ht.Screen)
			t.modes.feed(ht.Screen) // 書き出しはモードを立てる列を含むので、送り方のモードも戻る
		}
		m.terms[t.id] = t // 失敗したときに dropAdopted が閉じられるよう、先に入れる
		if !ht.Alive {
			continue
		}
		f, err := ft.take(ht.FD, "/dev/ptmx")
		if err != nil {
			return fmt.Errorf("terminal %s: %w", ht.ID, err)
		}
		t.ptmx = pollable(f, s.log)
		// このサーバーの子ではないので、合図は pid に送り、終わりは PTY の EOF のあとプロセスが無くなるので知る。
		// Linux の os.FindProcess は pidfd を使うので、pid が使い回されても別のプロセスに合図しない。
		if p, err := os.FindProcess(ht.PID); err == nil {
			t.process = p
		}
	}
	return nil
}

// knownExtras は、extras のうち、この serve が知っている種類のもの。
func knownExtras(extras []extraPane) []extraPane {
	return slices.DeleteFunc(slices.Clone(extras), func(e extraPane) bool {
		_, file := fileKinds[e.Kind]
		return !file && e.Kind != kindApp
	})
}

// adoptWorkspaces はワークスペースと、連携している shj を作り直す。
func (s *Server) adoptWorkspaces(st *handoverState) {
	w := s.ws
	w.next, w.nextExtra, w.focus = st.NextWorkspace, st.NextExtra, st.Focus
	for _, hw := range st.Workspaces {
		x := &wsState{
			id:        hw.ID,
			seq:       hw.Seq,
			focus:     hw.Focus,
			focusTerm: hw.FocusTerm,
			label:     hw.Label,
			shell:     hw.Shell,
			gws:       hw.Gws,
			extras:    knownExtras(hw.Extras),
			shjs:      nil,
			linked:    nil,
			places:    maps.Clone(hw.Places),
			layout:    oldLayout(hw.Layout),
		}
		for i, e := range x.extras {
			x.extras[i].EnvPath = hw.AppPaths[e.ID]
		}
		shjs := hw.Shjs
		if len(shjs) == 0 && hw.Shj != nil { // #551 より前の serve（版 1）から：連携は、そのときのプライマリターミナルの shj だけ
			shjs = []handoverShj{*hw.Shj}
		}
		for _, hs := range shjs {
			if hs.Pane == "" {
				hs.Pane = hw.Primary
			}
			if x.shjIn(hs.Pane) != nil {
				continue // 1 つのペインに 1 つまで
			}
			c := &paneShj{
				Pane:    hs.Pane,
				Socket:  hs.Socket,
				PID:     hs.PID,
				File:    hs.File,
				Diff:    hs.Diff,
				Git:     hs.Git,
				Root:    shjRoot(hs.Root),
				wsID:    hw.ID,
				panes:   slices.Clone(hs.Panes),
				extras:  knownExtras(hs.Extras),
				askedAt: time.Time{},
			}
			x.shjs = append(x.shjs, c)
			if hs.Linked {
				x.linked = c
			}
		}
		w.reg[x.id] = x
	}
}

// adoptLinks は serve-primary.rpc の待ち受けと、名乗った shj の接続を受け取る。接続を受け取らなかった shj
// （古い serve の中で切れた）は、Serve で終わったものとして扱う。adoptWorkspaces のあとに呼ぶ。
func (s *Server) adoptLinks(st *handoverState, ft *fdTable) error {
	ad := s.adopted
	if st.PrimaryLn >= 0 {
		var err error
		if ad.primaryLn, err = ft.listener(st.PrimaryLn, "serve-primary.rpc"); err != nil {
			return err
		}
		ad.primaryPath = st.PrimaryPath
	}
	w := s.ws
	linked := map[*paneShj]bool{}
	for _, hl := range st.Links {
		c, err := ft.conn(hl.FD, "shj")
		if err != nil {
			return err
		}
		var claim *paneShj
		if x := w.reg[hl.Workspace]; x != nil {
			pane := hl.Pane
			if pane == "" && len(x.shjs) == 1 { // #551 より前の serve（版 1）から：ワークスペースの shj は 1 つだけ
				pane = x.shjs[0].Pane
			}
			claim = x.shjIn(pane)
		}
		if claim == nil || linked[claim] {
			c.Close() // 渡されても持ち主がいない。切れば shj はつなぎ直さずに終わったことになる
			continue
		}
		l := newPrimaryLink(c, hl.Pending)
		l.claim = claim
		ad.links = append(ad.links, l)
		linked[claim] = true
	}
	for _, x := range w.reg {
		for _, c := range x.shjs {
			if !linked[c] {
				ad.gone = append(ad.gone, c)
			}
		}
	}
	return nil
}

// adoptTree はツリーの監視を受け取る。
func (s *Server) adoptTree(st *handoverState) {
	if st.Tree != nil {
		s.tree.w.ws = st.Tree
	}
	s.tree.rev.Store(st.TreeRev)
	s.tree.gitRev.Store(st.GitRev)
}

// startAdopted は引き継いだものを動かし始める（Serve から、接続を受ける前に呼ぶ）。
func (s *Server) startAdopted(ad *adoption) {
	m := s.terms
	m.mu.Lock()
	for _, t := range m.terms {
		if t.isAlive() {
			t.startPump()
		}
	}
	m.mu.Unlock()
	if ad.primaryLn != nil {
		s.servePrimary(ad.primaryLn, ad.primaryPath, ad.links)
	} else {
		s.startPrimary()
	}
	s.ws.recompute()
	s.startAdoptedProxy()
	for _, a := range s.apps.all() {
		a.run()
	}
	s.startAppRuns()
	for _, claim := range ad.gone {
		s.ws.releaseShj(claim)
	}
	// 終わっているのに残っているペインは、残す印（keepOnExit）のあるものを除いて閉じる。この serve は、終わったペインを自分で
	// 閉じる（termExited）。#552 より前の serve は、分割したターミナルを閉じるのを Window に任せていたので、Window が
	// つながっていない間に終わったものが残っていることがある
	for _, t := range s.terms.all() {
		if !t.isAlive() {
			s.ws.termExited(t)
		}
	}
}

// dropAdopted は、動かし始める前にやめたときに、受け取ったものを閉じる（シェルに合図は送らない）。
func (s *Server) dropAdopted() {
	for _, t := range s.terms.all() {
		t.feed.close()
		if t.ptmx != nil {
			t.ptmx.Close()
		}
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
		for _, l := range ad.links {
			l.conn.Close()
		}
	}
}

func closeFD(fd int) { _ = os.NewFile(uintptr(fd), "").Close() }
