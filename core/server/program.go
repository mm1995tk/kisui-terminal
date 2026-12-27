package server

// ペインの中で動くもの（program）を、本体（ペイン・ワークスペース・引き継ぎ）が使う口。
//
// 本体は、中がターミナル（term.go）であることも、PTY やプロセスの持ち方も知らず、この口だけを使う。

import "github.com/mm1995tk/kisui-terminal/core/internal/term"

// program は、ペイン 1 つの中で動くもの。どの関数も、同時に呼ばれることがある。
type program interface {
	// state は今の様子（1 度のロックでまとめて読む）。
	state() programState
	// readCwd は、シェルの cwd を OS から読んで覚え、覚えている cwd と、それが今の値と言えるか（now）を返す。
	readCwd() (cwd string, now bool)
	// busy は、シェルのほかにプログラムが前面で動いているか。
	busy() bool

	// readScreen・sendText・sendKeys は、ほかのペインからの頼み（kisui pane read・send・keys）。
	readScreen(lines int) (string, error)
	sendText(text string) error
	sendKeys(keys []string) error

	// end はプロセスを終わらせる（待たない）。画面と出力は残る。
	end()
	// discard は、プロセスを終わらせて（待たない）、画面の状態も捨てる。ペインを閉じるときに呼び、以後は使わない。
	discard()

	// restart は、終わったあとに、同じ場所で o のプログラムを始める。paneTable.mu を持って呼ぶ。
	restart(o term.Options) (programState, error)

	programHandover
}

// programHandover は、serve の引き継ぎ（handover.go）で使う部分。
type programHandover interface {
	// freeze は出力を読むのを止める。戻す処理は undo に足す。
	freeze(undo *undoList) error
	// collect は、止めたあとの状態を、新しい serve に渡す形にする。ペインのもの（id・名前など）は空のままで、呼ぶ側が入れる。
	collect(fds *fdList) (handoverTerm, error)
	// resume は、引き継いだものを動かし始める。paneTable.mu を持って呼ぶ。
	resume()
	// release は、持っているものを閉じる（プロセスに合図は送らない。新しい serve が使い続けるか、前の serve に戻す）。
	release()
	// reap は、渡した自分の子のプロセスが終わったら刈り取る（待たない）。
	reap()
}

// programState は、program の今の様子。
type programState struct {
	alive      bool
	pid        int
	cwd        string // 覚えている cwd（OS からは読まない）
	title      string // プログラムが付けたタイトル（OSC 0 / 2）
	cols, rows int
}
