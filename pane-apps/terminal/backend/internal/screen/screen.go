// Package screen は、ペインの画面の状態を、PTY の出力から作って持つ。
package screen

import (
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/emulator"
)

// maxPending は、エミュレーターが追いつくのを待っている出力をこれ以上は溜めない量。
const maxPending = 4 << 20

// Feed は欄の画面の状態を持つ coneko-term。PTY の出力と欄の大きさの変更を、別のゴルーチンで
// 順にエミュレーターへ届ける。呼び手は Write で出力を渡すだけで、エミュレーターを待たない。
//
// エミュレーターは問い合わせに返事をしない（emulator.Emulator.Write が捨てる）。GUI に画面を取り直させるとき（term.attach）は、
// Snapshot で状態の書き出しを取る。
//
// 出力が速すぎてエミュレーターが追いつかないとき（yes など）は、PTY の読み取りを遅らせる代わりに、
// 溜まった分を捨ててエミュレーターを始めの状態に戻す（Write が false を返す）。リングバッファは別にあり、
// GUI に送る出力は変わらない。そのあとの書き出しは、始めの状態から届いた出力だけの画面になる（プログラムが
// 画面を描き直すまで、捨てた分の状態は無い）。
type Feed struct {
	log *slog.Logger

	mu      sync.Mutex
	wake    chan struct{} // 仕事ができたことを feeder に知らせる（容量 1）
	ops     []screenOp
	pending int // ops の中の出力の合計バイト数
	reset   bool
	closed  bool
}

type screenOp struct {
	data       []byte
	rows, cols int      // data も snap も無ければ大きさの変更
	snap       *snapReq // あれば、ここまでの出力を書き出す
}

// snapReq は画面の状態の書き出しの頼み。feeder が、頼む前に渡された出力と大きさの変更を全部届けたあとで答える。
// text なら、端末に流し直すための書き出しではなく、画面の字（emulator.Emulator.Text）を答える。
type snapReq struct {
	max  int
	text bool
	res  chan Result // 容量 1
}

// Result は、Snapshot の答え。
type Result struct {
	Data []byte
	Err  error
}

// ErrUnavailable は、画面の状態が無い（エミュレーターを作れなかった・Close したあと）。
var ErrUnavailable = errors.New("screen state is not available")

// ErrNotReady は、Text が待つ間に、画面の状態が届いた出力に追いつかなかった。
var ErrNotReady = errors.New("the screen has not caught up with the output")

// New は、rows 行 cols 列の画面を始める。終わりに Close する。
func New(log *slog.Logger, rows, cols int) *Feed {
	f := &Feed{
		log:     log,
		wake:    make(chan struct{}, 1),
		mu:      sync.Mutex{},
		ops:     nil,
		pending: 0,
		reset:   false,
		closed:  false,
	}
	go f.run(rows, cols)
	return f
}

// Write は出力を渡す（コピーする）。待たない。溢れて p まで捨て、始めの状態に戻したときは false。
func (f *Feed) Write(p []byte) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || len(p) == 0 {
		return true
	}
	if f.pending+len(p) > maxPending {
		// 出力だけを捨てる。大きさの変更は残さないと、エミュレーターの大きさが欄とずれる
		f.ops = slices.DeleteFunc(f.ops, func(op screenOp) bool { return len(op.data) > 0 })
		f.pending = 0
		f.reset = true
		f.signal()
		return false
	}
	if n := len(f.ops); n > 0 && len(f.ops[n-1].data) > 0 {
		f.ops[n-1].data = append(f.ops[n-1].data, p...)
	} else {
		f.ops = append(f.ops, screenOp{
			data: append(make([]byte, 0, max(len(p), 4096)), p...),
			rows: 0,
			cols: 0,
			snap: nil,
		})
	}
	f.pending += len(p)
	f.signal()
	return true
}

// Snapshot は、ここまでに渡した出力と大きさの変更を全部届けた時点の、画面の状態の書き出しを頼む。
// 待たない。答えは返したチャンネルに 1 つだけ来る（エミュレーターが無い・閉じたあとなら err）。
// 頼んだ時点と出力の位置（seq）を合わせたい呼び手は、Write と同じロックの中で呼ぶ。
func (f *Feed) Snapshot(maxScrollback int) <-chan Result {
	return f.request(&snapReq{max: maxScrollback, res: make(chan Result, 1), text: false})
}

// Text は、ここまでに渡した出力と大きさの変更を全部届けた時点の、画面の字を返す。見えている画面に、その上の scrollback を
// 新しいほうから scrollback 行まで足したもの。色や装飾は入らず、行末の空白と、終わりの空の行（プロンプトより下の、まだ何も
// 書かれていない行）を落とし、字があれば改行で終える。wait より長くかかるなら ErrNotReady。
func (f *Feed) Text(scrollback int, wait time.Duration) (string, error) {
	began := time.Now()
	res := f.request(&snapReq{max: scrollback, text: true, res: make(chan Result, 1)})
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case r := <-res:
		if r.Err != nil {
			return "", r.Err
		}
		// 答えと timer が両方揃っていると、select はどちらを選ぶか決まらない
		if time.Since(began) > wait {
			return "", ErrNotReady
		}
		return trimBlank(string(r.Data)), nil
	case <-timer.C:
		return "", ErrNotReady
	}
}

func (f *Feed) request(req *snapReq) <-chan Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		req.res <- Result{Err: ErrUnavailable, Data: nil}
		return req.res
	}
	f.ops = append(f.ops, screenOp{
		snap: req,
		data: nil,
		rows: 0,
		cols: 0,
	})
	f.signal()
	return req.res
}

// failSnapshots は、溜まっている書き出しの頼みに失敗を答える。mu を持って呼ぶ。
func failSnapshots(ops []screenOp) {
	for _, op := range ops {
		if op.snap != nil {
			op.snap.res <- Result{Err: ErrUnavailable, Data: nil}
		}
	}
}

// Resize は欄の大きさの変更を、それまでの出力のあとに届ける。
func (f *Feed) Resize(rows, cols int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	f.ops = append(f.ops, screenOp{
		rows: rows,
		cols: cols,
		data: nil,
		snap: nil,
	})
	f.signal()
}

// signal は mu を持って呼ぶ。
func (f *Feed) signal() {
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

// Close は feeder を止めてエミュレーターを閉じる。何度呼んでもよい。
func (f *Feed) Close() {
	f.mu.Lock()
	f.closed = true
	failSnapshots(f.ops)
	f.ops, f.pending = nil, 0
	f.signal()
	f.mu.Unlock()
}

func (f *Feed) run(rows, cols int) {
	em, err := emulator.New(rows, cols)
	if err != nil {
		// 画面の状態が無くても欄は動く。出力は捨てる
		f.log.Error("screen emulator unavailable", "err", err)
		f.mu.Lock()
		f.closed = true
		failSnapshots(f.ops)
		f.ops = nil
		f.mu.Unlock()
		return
	}
	defer em.Close()
	for range f.wake {
		for {
			f.mu.Lock()
			if f.closed {
				f.mu.Unlock()
				return
			}
			ops, reset := f.ops, f.reset
			f.ops, f.pending, f.reset = nil, 0, false
			if len(ops) == 0 && !reset {
				f.mu.Unlock()
				break
			}
			f.mu.Unlock()
			if reset {
				_ = em.Reset()
			}
			for _, op := range ops {
				if op.snap != nil && op.snap.text {
					s, err := em.Text(op.snap.max)
					op.snap.res <- Result{Data: []byte(s), Err: err}
				} else if op.snap != nil {
					data, err := em.Serialize(op.snap.max)
					op.snap.res <- Result{Data: data, Err: err}
				} else if len(op.data) > 0 {
					if _, err := em.Write(op.data); err != nil {
						f.log.Error("screen emulator write", "err", err)
					}
				} else if err := em.Resize(op.rows, op.cols); err != nil {
					f.log.Error("screen emulator resize", "err", err)
				}
			}
		}
	}
}

// trimBlank は、行末の空白と、終わりの空の行を落とし、字があれば改行で終える。
func trimBlank(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
