package server

// ターミナル管理と term.*。設計は docs/design/gui-protocol.md の 3 章「ターミナル」。
//
// PTY の出力は Screen に変換せず、そのまま term.output で流す（ui/tui/vt は使わない）。
// 出力は 1 ターミナルにつき最大 1 MiB のリングバッファに溜め、seq はそのバイト数の累計。
// GUI が term.ack で返した seq から 256 KiB より先は送らない。止まっても PTY は読み続け、
// 溢れた分は捨てる。リングバッファは、この送り出し（ack の範囲）のためだけに持つ。
//
// GUI が取り直す（つなぎ直し・溢れて欠けた）ときは、過去のバイト列は流さず、欄ごとの画面の状態
// （screen.go の coneko-term）の書き出しを term.attach で返す。過去の出力に入っている端末への問い合わせ
// （DECRQM など）を GUI の coneko-term がもう一度受けて、シェルへ返事を打ち込むことが無いように。
//
// command-end（OSC 133;D）の印はサーバーでは取り出さない。理由は docs/design/gui-protocol.md の「ターミナル」を見る。

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/creack/pty"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/term"
)

const (
	ringSize   = 1 << 20   // 1 ターミナルにつき溜めておく出力
	ackWindow  = 256 << 10 // ack 済みの seq から先へ送ってよい量
	chunkSize  = 32 << 10  // term.output 1 通の最大
	maxTermDim = 1 << 12
	maxTitle   = 256

	// snapshotScrollback は term.attach の書き出しに入れる scrollback の行数（GUI の coneko-term の scrollback と同じ）。
	snapshotScrollback = 5000
)

// termHost は、ターミナルが使う本体（Server）の機能。
type termHost interface {
	// notifyOwner は今の Window に通知を送る。送れたら true。
	notifyOwner(method string, params any) bool
	// program は、ペイン id の中で動くもの。無ければ not_found。
	program(id string) (program, error)
	// programExited は、ペイン id の中の old のプロセスが終わったことを知らせる。exit は term.exit で Window に渡すもの。
	programExited(id string, old program, exit map[string]any)
}

// termManager はサーバー全体のターミナル。ペインの表は本体（paneTable）が持つ。
// command-end（OSC 133;D）をサーバーで取り出さない理由は docs/design/gui-protocol.md の「ターミナル」を見る。
type termManager struct {
	host termHost
	log  *slog.Logger
	wg   sync.WaitGroup // 動いている pump
}

func newTermManager(host termHost, log *slog.Logger) *termManager {
	return &termManager{host: host, log: log, wg: sync.WaitGroup{}}
}

type terminal struct {
	mgr  *termManager
	id   string
	pid  int
	ptmx *os.File
	cmd  *exec.Cmd // このサーバーが始めたシェル。引き継いだシェル（子ではない）は nil
	// process はシェルに合図を送る先。始めたシェルは cmd.Process、引き継いだシェルは pid から引いたもの。
	process *os.Process

	// sendMu は term.output の送り出しと term.attach を 1 つずつにする（順序と二重送りを防ぐ）。
	sendMu sync.Mutex
	// inputMu は kisui pane send / keys の入力を 1 つずつにする（2 つの頼みの文字とキーが混ざらないように）。
	inputMu sync.Mutex

	mu         sync.Mutex
	cwd        string // シェルの今の cwd（workspace.go が更新）
	cols, rows int
	title      string
	alive      bool
	ring       []byte // 循環バッファ。直近 ringSize バイトが入っている
	total      int64  // これまでに読んだバイト数（seq）
	sent       int64  // ここまで送った
	acked      int64  // GUI が処理したと言ったところ
	osc        oscScan
	modes      modeScan    // 送り方に関わるモード（panesend.go）
	feed       *screenFeed // 画面の状態を持つ coneko-term（screen.go）。term.attach はこの書き出しを返す
	base       int64       // リングに入っている一番古い seq の下限（引き継いだときは、受け取ったリングの先頭）

	pumpDone chan struct{} // 今の pump が終わると閉じる。pump が無ければ nil（mu で守る）
	pause    pauser        // 引き継ぎ（handover.go）のために pump を止める
}

// ringBytes は seq が [from, to) の範囲のバイト列を返す。from が捨てられた分なら残っている先頭から。
// mu を持って呼ぶ。
func (t *terminal) ringBytes(from, to int64) (int64, []byte) {
	oldest := t.oldest()
	from = max(from, oldest)
	to = min(to, t.total)
	if from >= to {
		return max(from, to), nil
	}
	out := make([]byte, to-from)
	pos := int(from % ringSize)
	n := copy(out, t.ring[pos:])
	copy(out[n:], t.ring)
	return from, out
}

// oldest はリングに残っている一番古い seq。mu を持って呼ぶ。
func (t *terminal) oldest() int64 { return max(t.base, t.total-ringSize) }

// ringAppend は mu を持って呼ぶ。ring は常に ringSize バイトの循環バッファで、seq s は ring[s%ringSize] に入る。
func (t *terminal) ringAppend(b []byte) {
	for len(b) > 0 {
		n := copy(t.ring[t.total%ringSize:], b)
		t.total += int64(n)
		b = b[n:]
	}
}

func (t *terminal) state() programState {
	t.mu.Lock()
	defer t.mu.Unlock()
	return programState{alive: t.alive, pid: t.pid, cwd: t.cwd, title: t.title, cols: t.cols, rows: t.rows}
}

// readCwd はシェルの cwd を OS から読んで覚え（シェルが動いていて、読めたときだけ）、覚えている cwd と、それが今の値と言えるか（now）を返す。
// now が false なのは、シェルが動いているのに、OS から読めなかったとき（返すのは、前に読めた値か、ペインを作ったときのフォルダ）。
// シェルが動いていないペイン（コマンドが終わっても残したペイン）は、最後の cwd がそのペインの値なので true。
func (t *terminal) readCwd() (cwd string, now bool) {
	t.mu.Lock()
	alive, pid, old := t.alive, t.pid, t.cwd
	t.mu.Unlock()
	if !alive {
		return old, true
	}
	cwd, err := shellCwd(pid)
	if err != nil || cwd == "" {
		return old, false
	}
	if cwd == old {
		return old, true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	// 読んでいる間に term.restart で別のシェルになっていたら、そのシェルの始めのフォルダを上書きしない
	if t.pid == pid {
		t.cwd = cwd
	}
	return t.cwd, true
}

// proc は今のシェルの PTY とプロセス。term.restart で入れ替わる。
func (t *terminal) proc() (*os.File, *os.Process) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ptmx, t.process
}

// discard は、閉じるターミナルのプロセスを終わらせる。以後の出力は、画面の状態に入れない。
func (t *terminal) discard() {
	t.feed.close()
	t.end()
	t.mu.Lock()
	t.alive = false
	t.mu.Unlock()
}

// end はプロセスを終わらせる（待たない）。画面の状態は残る。
func (t *terminal) end() {
	ptmx, p := t.proc()
	// SIGHUP を無視するシェルで shutdown が止まらないように、少し待って SIGKILL。
	if p != nil {
		time.AfterFunc(3*time.Second, func() { _ = p.Kill() })
		_ = p.Signal(syscall.SIGHUP)
	}
	// ptmx を閉じても SIGHUP が届く。シェルが SIGHUP を無視しても pump は read の失敗で終わる。
	ptmx.Close()
}

// busy は、シェルのほかにプログラムが前面で動いているか。PTY の前面のプロセスグループが、
// シェルのもの（シェルは自分の pid のグループを作る）と違えば動いている。
func (t *terminal) busy() bool {
	t.mu.Lock()
	alive, pid, ptmx := t.alive, t.pid, t.ptmx
	t.mu.Unlock()
	if !alive {
		return false
	}
	rc, err := ptmx.SyscallConn()
	if err != nil {
		return false
	}
	var pgrp int32
	var errno syscall.Errno
	// Fd() は PTY を blocking にして読みを止められなくするので使わない。
	if err := rc.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGPGRP), uintptr(unsafe.Pointer(&pgrp)))
	}); err != nil || errno != 0 {
		return false
	}
	return pgrp != 0 && int(pgrp) != pid
}

// start は o のプログラムを新しい PTY で始める。PTY の起動は core/internal/term が行い、読み出しと流量制御はここで持つ。
// paneTable.mu を持って呼ぶ（startPump）。
func (m *termManager) start(id string, o term.Options) (*terminal, error) {
	sess, err := term.Start(o)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), m.log), sess.Cmd()
	t := &terminal{
		mgr: m, id: id, pid: sess.Pid(),
		ptmx: ptmx, cmd: cmd, process: cmd.Process, cols: o.Cols, rows: o.Rows, alive: true,
		ring:    make([]byte, ringSize),
		feed:    newScreenFeed(m.log, o.Rows, o.Cols),
		sendMu:  sync.Mutex{},
		inputMu: sync.Mutex{},
		mu:      sync.Mutex{},
		cwd:     "",
		title:   "",
		total:   0,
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
		base:     0,
		pumpDone: nil,
		pause: pauser{
			mu:      sync.Mutex{},
			pausing: false,
			parked:  nil,
			resume:  nil,
		},
	}
	t.cwd = normalizePath(o.Dir) // 以後 cwd の変化を見るので、読み取った値（実パス）に合わせる
	t.startPump()
	return t, nil
}

// restart は、終わったターミナルで o のプログラムを始める（出力と画面は続きから）。paneTable.mu を持って呼ぶ（startPump）。
func (t *terminal) restart(o term.Options) (programState, error) {
	sess, err := term.Start(o)
	if err != nil {
		return programState{}, rpc.Errorf(rpc.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), t.mgr.log), sess.Cmd()
	t.mu.Lock()
	t.ptmx, t.cmd, t.process, t.pid, t.alive = ptmx, cmd, cmd.Process, sess.Pid(), true
	t.cwd = normalizePath(o.Dir)
	t.osc = oscScan{state: 0, buf: nil}
	t.mu.Unlock()
	st := t.state() // 始めたときの様子（すぐに終わっても、始めたものの pid を返す）
	t.startPump()
	return st, nil
}

func (m *termManager) get(id string) (*terminal, error) {
	p, err := m.host.program(id)
	if err != nil {
		return nil, err
	}
	t, ok := p.(*terminal)
	if !ok {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", id)
	}
	return t, nil
}

// startPump は今の PTY を読む pump を始める。paneTable.mu を持って呼ぶ（shutdown の Wait より前に Add するため）。
func (t *terminal) startPump() {
	t.mu.Lock()
	ptmx, cmd, p := t.ptmx, t.cmd, t.process
	done := make(chan struct{})
	t.pumpDone = done
	t.mu.Unlock()
	t.mgr.wg.Go(func() {
		defer close(done)
		t.pump(ptmx, cmd, p)
	})
}

// pump は PTY を読み続けてリングバッファに溜め、送れるなら送る。止まった GUI には送らないが読むのはやめない。
// 引き継ぎ（handover.go）のときは、読みの期限を過去にされて止まり（park）、止めるのをやめたら読み直す。
func (t *terminal) pump(ptmx *os.File, cmd *exec.Cmd, p *os.Process) {
	buf := make([]byte, chunkSize)
	for {
		n, err := ptmx.Read(buf)
		if n > 0 {
			t.mu.Lock()
			t.ringAppend(buf[:n])
			t.feed.write(buf[:n]) // ring の seq と画面の状態の位置を合わせるため、同じロックの中で渡す（待たない）
			t.modes.feed(buf[:n])
			title, changed := t.osc.feed(buf[:n])
			if changed {
				t.title = title
			}
			t.mu.Unlock()
			if changed {
				t.mgr.host.notifyOwner("term.title", map[string]any{"termId": t.id, "title": title})
			}
			t.flush()
		}
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.pause.park()
				continue
			}
			break
		}
	}
	exit := map[string]any{"termId": t.id}
	if cmd != nil {
		_ = cmd.Wait()
		if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			exit["code"] = 128 + int(ws.Signal())
			exit["signal"] = ws.Signal().String()
		} else {
			exit["code"] = cmd.ProcessState.ExitCode()
		}
	} else {
		// 引き継いだシェルはこのサーバーの子ではないので、終了コードは分からない（code を省く）。
		// PTY が閉じた（シェルとその子が端末を手放した）あと、プロセスが無くなるのを待つ。
		waitGone(p, 0)
	}
	ptmx.Close()
	t.mu.Lock()
	t.alive = false
	if t.process == p {
		// 終わったシェルには、もう合図を送らない（hangup）。引き継いだシェルの os.Process は、pidfd の無い
		// macOS では終わったことを覚えないので、残すと使い回された pid の別のプロセスに SIGHUP・SIGKILL が届く。
		t.process = nil
	}
	t.mu.Unlock()
	t.flush() // 最後の出力が先に届くように
	t.mgr.host.programExited(t.id, t, exit)
}

// setWinsize は PTY の大きさを変える。pty.Setsize は Fd() で master を blocking にするので使わない。
func setWinsize(f *os.File, cols, rows int) error {
	if f == nil {
		return os.ErrInvalid
	}
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	ws := pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}
	var errno syscall.Errno
	if err := rc.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCSWINSZ), uintptr(unsafe.Pointer(&ws)))
	}); err != nil {
		return err
	}
	if errno != 0 {
		return errno
	}
	return nil
}

// waitGone は p が無くなる（終わって刈り取られる）まで待つ。limit が 0 でなければ、長くても limit まで。p が nil なら待たない。
func waitGone(p *os.Process, limit time.Duration) {
	if p == nil {
		return
	}
	start := time.Now()
	for d := 10 * time.Millisecond; limit == 0 || time.Since(start) < limit; d = min(d*2, time.Second) {
		if err := p.Signal(syscall.Signal(0)); err != nil {
			return
		}
		time.Sleep(d)
	}
}

// pollable は PTY の master を、読みの期限（SetReadDeadline）で読みを止められるものにして返す。引き継ぎで pump を
// 止めるのに使う。creack/pty は ioctl のたびに Fd() を呼んで master を blocking にする（macOS では初めから blocking の
// fd を包む）ので、dup して O_NONBLOCK にしたものを包み直す。以後この master には Fd() を呼ばない（setWinsize を使う）。
// 包み直せなければ元のまま返す（読みは止められないので、そのターミナルがあると引き継ぎは断る）。
func pollable(f *os.File, log *slog.Logger) *os.File {
	rc, err := f.SyscallConn()
	if err != nil {
		return f
	}
	nfd := -1
	_ = rc.Control(func(fd uintptr) {
		syscall.ForkLock.RLock()
		defer syscall.ForkLock.RUnlock()
		if d, err := syscall.Dup(int(fd)); err == nil {
			syscall.CloseOnExec(d)
			nfd = d
		}
	})
	if nfd < 0 {
		return f
	}
	if err := syscall.SetNonblock(nfd, true); err != nil {
		syscall.Close(nfd)
		return f
	}
	nf := os.NewFile(uintptr(nfd), f.Name())
	if err := nf.SetReadDeadline(time.Time{}); err != nil {
		log.Warn("pty does not take deadlines; handover is not possible", "err", err)
		// O_NONBLOCK は f と共有なので、blocking に戻してから閉じる（f の読みが EAGAIN で終わらないように）
		_ = syscall.SetNonblock(nfd, false)
		nf.Close()
		return f
	}
	f.Close()
	return nf
}

// flush は送ってよい分（ack から 256 KiB まで）を term.output にして owner に送る。
func (t *terminal) flush() {
	t.sendMu.Lock()
	defer t.sendMu.Unlock()
	for {
		t.mu.Lock()
		// 範囲は ack 済みか、リングに残っている先頭のどちらか進んだ方から数える。溢れて捨てられた分は
		// GUI が受け取れず ack も進められないので、ack だけを基準にすると永久に止まる。
		// 捨てられた分は seq が飛んで届くので、GUI は欠けを知って term.attach で取り直せる。
		base := max(t.acked, t.oldest())
		from, data := t.ringBytes(t.sent, min(t.total, base+ackWindow, t.sent+chunkSize))
		// 溢れて捨てられた分は送れないので、送った扱いにして先へ進む。
		if len(data) == 0 {
			t.sent = max(t.sent, from)
			t.mu.Unlock()
			return
		}
		seq := from + int64(len(data))
		id := t.id
		t.mu.Unlock()
		if !t.mgr.host.notifyOwner("term.output", map[string]any{
			"termId": id, "seq": seq, "data": base64.StdEncoding.EncodeToString(data),
		}) {
			return // つながっている GUI がいない。溜めたままにして、attach で取り直してもらう。
		}
		t.mu.Lock()
		t.sent = seq
		t.mu.Unlock()
	}
}

func (t *terminal) ack(seq int64) {
	t.mu.Lock()
	if seq > t.acked && seq <= t.total {
		t.acked = seq
	}
	t.mu.Unlock()
	t.flush()
}

// attach は term.attach。画面の状態の書き出しと、その時点の seq を返す。書き出しは、seq までの出力を全部
// 反映した画面で、GUI は reset してから書き、seq より先の term.output を続ける。
//
// seq の位置は、pump が ring と画面の状態へ同じロックの中で出力を渡すので、ここで t.total を読んで書き出しを頼めば
// 一致する。書き出しができるのを待つ間は、ロックを持たない（PTY の読みと term.output を止めない）。
// seq より先の term.output は、返事より先に GUI に届くことがある（GUI が取っておく）。
func (t *terminal) attach() (any, error) {
	t.sendMu.Lock()
	t.mu.Lock()
	res := t.feed.snapshot(snapshotScrollback)
	seq, cols, rows := t.total, t.cols, t.rows
	// seq までは書き出しに入っているので、GUI が受け取ったことになる。ここから先を流す。
	t.sent, t.acked = seq, seq
	t.mu.Unlock()
	t.sendMu.Unlock()
	r := <-res
	if r.err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "screen snapshot: %v", r.err)
	}
	return map[string]any{
		"seq": seq, "snapshot": base64.StdEncoding.EncodeToString(r.data), "cols": cols, "rows": rows,
	}, nil
}

// request は term.* の要求のうち、ターミナルの中のもの（term.attach・resize・input・cd）を行う。
func (m *termManager) request(method string, params json.RawMessage) (any, error) {
	var p struct {
		TermID string  `json:"termId"`
		Cols   int     `json:"cols"`
		Rows   int     `json:"rows"`
		Data   string  `json:"data"`
		Path   *string `json:"path"` // term.cd
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
	}
	t, err := m.get(p.TermID)
	if err != nil {
		return nil, err
	}
	switch method {
	case "term.attach":
		return t.attach()
	case "term.resize":
		if p.Cols <= 0 || p.Rows <= 0 || p.Cols > maxTermDim || p.Rows > maxTermDim {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "cols and rows must be 1..%d", maxTermDim)
		}
		ptmx, _ := t.proc()
		if err := setWinsize(ptmx, p.Cols, p.Rows); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id)
		}
		t.mu.Lock()
		t.cols, t.rows = p.Cols, p.Rows
		t.feed.resize(p.Rows, p.Cols) // attach が返す cols・rows と書き出しの大きさをそろえるため、同じロックの中で渡す
		t.mu.Unlock()
		return struct{}{}, nil
	case "term.cd":
		if p.Path == nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "path is required")
		}
		// 制御文字（行の編集や端末の行の規律が解釈する）を含むパスは、引用しても守れないので何も打たない
		if hasControlChar(*p.Path) {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "path contains control characters")
		}
		// シェルでないプログラム（vim・REPL・確認待ちなど）が前面にいるときは、打った文字がそのプログラムへの入力になる
		if t.busy() {
			e := rpc.Errorf(rpc.CodeBusy, "a program is running in the terminal: %s", t.id)
			e.Data, _ = json.Marshal(map[string]any{"reason": reasonRunning})
			return nil, e
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, cdInput(*p.Path)); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id)
		}
		return struct{}{}, nil
	case "term.input":
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "data is not base64: %v", err)
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, b); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id)
		}
		return struct{}{}, nil
	}
	return nil, rpc.Errorf(rpc.CodeMethodNotFound, "method not found: %s", method)
}

// notifyAck は term.ack を受ける。
func (m *termManager) notifyAck(params json.RawMessage) {
	var p struct {
		TermID string `json:"termId"`
		Seq    int64  `json:"seq"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}
	if t, err := m.get(p.TermID); err == nil {
		t.ack(p.Seq)
	}
}

// oscScan は出力の流れから OSC 0 / 2（タイトル）だけを拾う。画面は作らない。
type oscScan struct {
	state int // 0 通常, 1 ESC の次, 2 OSC の中, 3 OSC の中で ESC
	buf   []byte
}

// feed は b を読み、タイトルが決まったら (title, true) を返す（1 度の呼びで最後のもの）。
func (o *oscScan) feed(b []byte) (title string, changed bool) {
	for _, c := range b {
		switch o.state {
		case 0:
			if c == 0x1b {
				o.state = 1
			}
		case 1:
			if c == ']' {
				o.state, o.buf = 2, o.buf[:0]
			} else if c != 0x1b {
				o.state = 0
			}
		case 2:
			switch c {
			case 0x07:
				title, changed = o.end(title, changed)
			case 0x1b:
				o.state = 3
			default:
				if len(o.buf) < 4*maxTitle {
					o.buf = append(o.buf, c)
				}
			}
		case 3:
			if c == '\\' {
				title, changed = o.end(title, changed)
			} else {
				o.state = 0
			}
		}
	}
	return
}

func (o *oscScan) end(title string, changed bool) (string, bool) {
	o.state = 0
	s := string(o.buf)
	if rest, ok := strings.CutPrefix(s, "0;"); ok {
		s = rest
	} else if rest, ok := strings.CutPrefix(s, "2;"); ok {
		s = rest
	} else {
		return title, changed
	}
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
	for len(s) > maxTitle {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s, true
}

// hasControlChar は、s に制御文字（C0・DEL・C1）が入っているか。
func hasControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return true
		}
	}
	return false
}

// cdInput は term.cd がシェルに打つ文字。打ちかけの行に続けて実行されないよう、行末へ行って行頭まで消してから打つ（Ctrl+E・Ctrl+U）。
func cdInput(path string) []byte {
	return []byte("\x05\x15cd -- " + quoteWord(path) + "\r")
}

// quoteWord は s を、bash・zsh・fish のどれでも元の s の 1 語になる形に引用する。単引用符で囲み、' と \ は、二重引用符で書いて
// 外に出す（fish は、単引用符の中の \' と \\ をエスケープとして読む）。
func quoteWord(s string) string {
	return "'" + strings.NewReplacer("'", `'"'"'`, `\`, `'"\\"'`).Replace(s) + "'"
}

func (t *terminal) isAlive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.alive
}

// writeInput は GUI の入力（term.input・term.cd）を PTY に書く。書きの期限は *os.File に付くので、kisui pane send が
// 詰まった PTY のために付けた期限（panesend.go の typeIn）に、GUI の書きも当たることがある。そのときは書けなかった残りを
// 書き直し、前と同じく読まれるまで待つ（期限切れを「ターミナルが終わった」と取り違えない）。
func writeInput(ptmx *os.File, b []byte) error {
	for {
		n, err := ptmx.Write(b)
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			return err
		}
		b = b[n:]
		time.Sleep(10 * time.Millisecond) // 期限が外れるまで（typeIn が書き終えるまで）回り続けないように
	}
}
