package server

// 引き継ぎで、古い serve の仕事を止める（handover.go の手順の 2）。

import (
	"net"
	"slices"
	"time"
)

// pastDeadline は読みと accept をすぐ止める期限。
var pastDeadline = time.Unix(1, 0)

// undoList は、止めたものを戻す処理を、止めたのと逆の順に呼ぶ。
type undoList []func()

func (u *undoList) add(f func()) { *u = append(*u, f) }

func (u undoList) run() {
	for _, v := range slices.Backward(u) {
		v()
	}
}

// freeze は、状態を変えるものを止める。s.opMu の書きロックを持って呼ぶ（GUI の要求などはもう止まっている）。
// 待ち受け・PTY の読み・App の読み書き・App を待つプログラムの接続を、期限で止める（閉じない）。戻すときは unfreeze を呼ぶ。
func (s *Server) freeze() (unfreeze func(), err error) {
	var undo undoList
	for _, pause := range []func(*undoList) error{s.pauseListeners, s.pauseTerms, s.pauseApps, s.pauseAppRuns} {
		if err := pause(&undo); err != nil {
			undo.run()
			return nil, err
		}
	}
	return undo.run, nil
}

// pauseListeners は serve.rpc と serve-primary.rpc の accept を止める。閉じても消さないようにしておく。
func (s *Server) pauseListeners(undo *undoList) error {
	s.mu.Lock()
	p := s.primary
	s.mu.Unlock()
	lns := []*net.UnixListener{s.ln}
	if p != nil {
		lns = append(lns, p.ln)
	}
	for _, ln := range lns {
		ln.SetUnlinkOnClose(false)
		undo.add(func() { ln.SetUnlinkOnClose(true) })
		if err := ln.SetDeadline(pastDeadline); err != nil {
			return err
		}
		undo.add(func() { _ = ln.SetDeadline(time.Time{}) })
	}
	return nil
}

// pauseTerms は、ペインの中のものの出力を読むのを止める。
func (s *Server) pauseTerms(undo *undoList) error {
	for _, p := range s.panes.all() {
		if err := p.prog.freeze(undo); err != nil {
			return err
		}
	}
	return nil
}

// waitParked は、止まったか（parked）、読みが終わったか（done。nil なら見ない）まで待つ。時間切れなら false。
func waitParked(parked, done <-chan struct{}) bool {
	select {
	case <-parked:
		return true
	case <-done:
		return true
	case <-time.After(handoverPauseTimeout):
		return false
	}
}

func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}
