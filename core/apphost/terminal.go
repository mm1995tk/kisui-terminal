package apphost

// ターミナル（ペインの中で、PTY のプログラムを動かすもの。apps/terminal）を kisui serve に差し込む口。
//
// どのペインがあるか・どこに・何を・どの環境変数で始めるかは serve（core/server）が決めて持ち、PTY・プロセス・出力・画面の状態は
// 差し込まれた側が持つ。serve は PTY やプロセスの持ち方を知らず、Terminals と Terminal だけを使う。

import (
	"encoding/json"
	"log/slog"
	"os"
)

// MaxTerminalDim は、ターミナルの桁数・行数の上限。
const MaxTerminalDim = 1 << 12

// ReasonRunning は、シェルのほかにプログラムが動いているので断るとき（CodeBusy）の data の reason。
const ReasonRunning = "running"

// TerminalSpec は、差し込むターミナル。
type TerminalSpec struct {
	// New は Terminals を作る。kisui serve が起動するときに 1 度呼ぶ。
	New func(TerminalHost) Terminals
	// Prepare は、Terminals.Adopt を速くするための、時間のかかる準備を済ませる。前の serve を止める前に呼ぶ（止めている時間を短くする）。
	Prepare func()
}

// TerminalHost は、ターミナルが使える kisui serve の機能。
type TerminalHost interface {
	Log() *slog.Logger
	// Notify は今の Window に通知を送る。送れたら true。
	Notify(method string, params any) bool
	// Terminal は、ペイン id の中で動くもの。無ければ CodeNotFound。
	Terminal(id string) (Terminal, error)
	// Exited は、ペイン id の中の old のプロセスが終わったことを知らせる。exit は term.exit で Window に渡すもの。
	Exited(id string, old Terminal, exit map[string]any)
}

// Terminals は、kisui serve 1 つのターミナルの全部を動かす側。どの関数も、同時に呼ばれることがある。
type Terminals interface {
	// Start は、ペイン id の中で o のプログラムを始める。ペインの表のロックを持って呼ばれるので、TerminalHost は、
	// 戻るまで呼ばない（別の goroutine からは呼んでよい）。
	Start(id string, o TerminalOptions) (Terminal, error)
	// Adopt は、前の serve の Terminal.Collect が渡したもの h を作り直す。動かし始めるのは Terminal.Resume。
	// h.PTY の持ち主は、error を返すときも、呼ばれた側になる。
	Adopt(id string, h TerminalHandover) (Terminal, error)
	// Request は、Window の要求のうち、ターミナルの中のもの（term.attach・term.resize・term.input・term.cd）を行う。
	Request(method string, params json.RawMessage) (any, error)
	// Ack は、Window の通知 term.ack を受ける。
	Ack(params json.RawMessage)
	// Wait は、全部のターミナルを Discard したあとに、出力を読み終えるのを待つ。
	Wait()
}

// TerminalOptions は、ターミナルで動かすプログラムの始め方。
type TerminalOptions struct {
	Shell string    // 始めるシェルのパス。空なら $SHELL（それも無ければ /bin/sh）。どう始めるか（引数・起動ファイル）は、ターミナルの側が決める
	Argv  []string  // 空でなければ、シェルの代わりに動かすコマンド
	Dir   string    // 始めるフォルダ。空なら serve のフォルダ
	Env   []string  // serve の環境変数と TERM のあとに足す KEY=value
	Tools PaneTools // シェルから使えるようにするもの（Argv のコマンドには使わない）
	Cols  int       // PTY の大きさ（1 以上）
	Rows  int
}

// PaneTools は、ペインのシェルから使えるようにする、kisui と一緒に配ったプログラムの場所。
type PaneTools struct {
	ShjDir   string // shj のフォルダ。空なら無い
	KisuiExe string // kisui の実行ファイル。空なら分からない（PATH の kisui を使う）
}

// Terminal は、ペイン 1 つの中で動くもの。どの関数も、同時に呼ばれることがある。
type Terminal interface {
	// State は今の様子（1 度のロックでまとめて読む）。
	State() TerminalState
	// ReadCwd は、シェルの cwd を OS から読んで覚え、覚えている cwd と、それが今の値と言えるか（now）を返す。
	ReadCwd() (cwd string, now bool)
	// Busy は、シェルのほかにプログラムが前面で動いているか。
	Busy() bool

	// ReadScreen・SendText・SendKeys は、ほかのペインからの頼み（kisui pane read・send・keys）。
	ReadScreen(lines int) (string, error)
	SendText(text string) error
	SendKeys(keys []string) error

	// End はプロセスを終わらせる（待たない）。画面と出力は残る。
	End()
	// Discard は、プロセスを終わらせて（待たない）、画面の状態も捨てる。ペインを閉じるときに呼び、以後は使わない。
	Discard()

	// Restart は、終わったあとに、同じ場所で o のプログラムを始める。Terminals.Start と同じロックを持って呼ばれる。
	Restart(o TerminalOptions) (TerminalState, error)

	// Freeze は、serve の引き継ぎのために、出力を読むのを止める。戻す処理は undo に渡す（error を返すときも、渡したものは呼ばれる）。
	Freeze(undo func(func())) error
	// Collect は、止めたあとの状態を、新しい serve に渡す形にする。
	Collect() TerminalHandover
	// Resume は、引き継いだものを動かし始める。Terminals.Start と同じロックを持って呼ばれる。
	Resume()
	// Release は、持っているものを閉じる（プロセスに合図は送らない。新しい serve が使い続けるか、前の serve に戻す）。
	Release()
	// Reap は、渡した自分の子のプロセスが終わったら刈り取る（待たない）。
	Reap()
}

// TerminalState は、Terminal の今の様子。
type TerminalState struct {
	Alive      bool
	PID        int
	Cwd        string // 覚えている cwd（OS からは読まない）
	Title      string // プログラムが付けたタイトル（OSC 0 / 2）
	Cols, Rows int
}

// TerminalHandover は、引き継ぎで次の serve に渡すターミナルの状態。serve どうしの間の形は core/server/handover.go の handoverTerm。
type TerminalHandover struct {
	TerminalState
	// PTY は PTY の master。プロセスが終わっていれば nil。Collect が返すものは、渡した側が持ち続ける（閉じない）。
	PTY *os.File
	// RingStart は Ring の先頭の seq。
	RingStart int64
	// Ring は、溜めてある出力（seq は RingStart から）。
	Ring []byte
	// Sent・Acked は、Window に送った・Window が処理したと言った seq。
	Sent, Acked int64
	// Screen は、画面の状態の書き出し（seq は RingStart+len(Ring) まで）。取れなければ空。
	Screen []byte
}
