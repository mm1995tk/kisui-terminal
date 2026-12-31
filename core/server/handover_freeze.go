package server

// 引き継ぎで、古い serve の仕事を止める（handover.go の手順の 2）。

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/core/internal/unixsock"
)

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
	if err := unixsock.PauseListener(s.ln, undo.add); err != nil {
		undo.run()
		return nil, err
	}
	for _, p := range s.handoverParts() {
		if err := p.pause(&undo); err != nil {
			undo.run()
			return nil, err
		}
	}
	return undo.run, nil
}

func isClosed(c <-chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}
