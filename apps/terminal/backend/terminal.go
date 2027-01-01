package backend

// ターミナル管理と term.*。設計は docs/design/gui-protocol.md の 3 章「ターミナル」。
//
// PTY の出力は Screen に変換せず、そのまま term.output で流す（apps/editor/tui/internal/vt は使わない）。
// 出力は 1 ターミナルにつき最大 1 MiB のリングバッファに溜め、seq はそのバイト数の累計。
// GUI が term.ack で返した seq から 256 KiB より先は送らない。止まっても PTY は読み続け、溢れた分は捨てる。
// ただし、画像のデータを受け取っている途中で、GUI が受け取り続けている間は、送り残しが maxUnsent を超えたら PTY を読むのも
// 待つ（waitForWindow。画像は、途中が欠けると取り直せない）。字の出力は待たない（GUI の速さに合わせると、大量に出すプログラムが
// 何倍も遅くなる）。
// リングバッファは、この送り出し（ack の範囲）のためだけに持つ。
//
// GUI が取り直す（つなぎ直し・溢れて欠けた）ときは、過去のバイト列は流さず、欄ごとの画面の状態
// （screen.go の coneko-term）の書き出しを term.attach で返す。過去の出力に入っている端末への問い合わせ
// （DECRQM など）を GUI の coneko-term がもう一度受けて、シェルへ返事を打ち込むことが無いように。
//
// command-end（OSC 133;D）の印はサーバーでは取り出さない。理由は docs/design/gui-protocol.md の「ターミナル」を見る。

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	creackpty "github.com/creack/pty"

	"github.com/mm1995tk/kisui-terminal/apps/terminal/backend/emulator"
	"github.com/mm1995tk/kisui-terminal/apps/terminal/backend/pty"
	"github.com/mm1995tk/kisui-terminal/apps/terminal/backend/shellinit"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/handover"
)

const (
	ringSize  = 1 << 20   // 1 ターミナルにつき溜めておく出力
	ackWindow = 256 << 10 // ack 済みの seq から先へ送ってよい量
	chunkSize = 32 << 10  // term.output 1 通の最大
	maxTitle  = 256

	// maxUnsent は、画像を GUI の速さに合わせて読む間に、送らずに溜めてよい量。多いほど、Ctrl+C で止めたあとに流れる残りが増える。
	maxUnsent = 128 << 10
	// ackWait は、ack がこの間進まなければ、GUI は受け取っていない（ペインを外した・止まった）とみなす時間。
	ackWait = 3 * time.Second

	// snapshotScrollback は term.attach の書き出しに入れる scrollback の行数（GUI の coneko-term の scrollback と同じ）。
	snapshotScrollback = 5000
)

// manager はサーバー全体のターミナル。ペインの表は本体（core/server）が持つ。
// command-end（OSC 133;D）をサーバーで取り出さない理由は docs/design/gui-protocol.md の「ターミナル」を見る。
type manager struct {
	host apphost.TerminalHost
	log  *slog.Logger
	wg   sync.WaitGroup // 動いている pump

	mu      sync.Mutex
	terms   map[string]*terminal // 捨てていない（Discard の前の）ターミナル。ペインの id で持つ
	ackWait time.Duration        // ackWait（テストで短くする）
	// warnedShell は、実行できないと警告した [server] shell（shell.go）
	warnedShell string

	dropMu  sync.Mutex
	uploads map[string]upload // 続きを待っている、落とされたファイル（drop.go）。置いたパスで持つ
}

// Spec は、kisui serve に差し込むもの。
func Spec() apphost.TerminalSpec {
	return apphost.TerminalSpec{
		New: func(h apphost.TerminalHost) apphost.Terminals { return newManager(h) },
		Prepare: func() { // wasm のコンパイルを済ませる
			if em, err := emulator.New(1, 1); err == nil {
				em.Close()
			}
		},
	}
}

func newManager(host apphost.TerminalHost) *manager {
	return &manager{host: host, log: host.Log(), wg: sync.WaitGroup{}, mu: sync.Mutex{}, terms: map[string]*terminal{}, ackWait: ackWait, warnedShell: "", dropMu: sync.Mutex{}, uploads: map[string]upload{}}
}

// add は、作ったターミナル t を覚えて、本体に見せる形にする。
func (m *manager) add(t *terminal) *apphost.Program {
	t.prog = &apphost.Program{
		State: t.State, ReadFolder: t.ReadCwd, End: t.End, Discard: t.Discard,
		Screen:   &apphost.Screen{Read: t.ReadScreen, Size: t.size},
		Input:    &apphost.Input{Text: t.SendText, Keys: t.SendKeys},
		Restart:  &apphost.Restart{Start: t.Restart},
		Handover: &apphost.Handover{Freeze: t.Freeze, Collect: t.Collect, Resume: t.Resume, Release: t.Release, Reap: t.Reap},
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.terms[t.id] = t
	return t.prog
}

// remove は、捨てたターミナル t を忘れる（同じ id で作り直したものは残す）。
func (m *manager) remove(t *terminal) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.terms[t.id] == t {
		delete(m.terms, t.id)
	}
}

// Wait は、全部の pump が終わるのを待つ。
func (m *manager) Wait() { m.wg.Wait() }

type terminal struct {
	mgr  *manager
	id   string
	pid  int
	prog *apphost.Program // 本体に見せる形（manager.add が入れる）
	ptmx *os.File
	cmd  *exec.Cmd // このサーバーが始めたシェル。引き継いだシェル（子ではない）は nil
	// process はシェルに合図を送る先。始めたシェルは cmd.Process、引き継いだシェルは pid から引いたもの。
	process *os.Process

	// sendMu は term.output の送り出しと term.attach を 1 つずつにする（順序と二重送りを防ぐ）。
	sendMu sync.Mutex
	// inputMu は kisui pane send / keys の入力を 1 つずつにする（2 つの頼みの文字とキーが混ざらないように）。
	inputMu sync.Mutex

	mu         sync.Mutex
	cwd        string // シェルの今の cwd（ReadCwd が更新）
	cols, rows int
	title      string
	alive      bool
	ring       []byte    // 循環バッファ。直近 ringSize バイトが入っている
	total      int64     // これまでに読んだバイト数（seq）
	sent       int64     // ここまで送った
	acked      int64     // GUI が処理したと言ったところ
	following  bool      // GUI が受け取り続けている（ack か attach が来た）
	progress   time.Time // 最後に ack か attach が来たとき
	osc        oscScan
	partial    partialSeq  // 途中まで届いたシーケンス。画面の状態の書き出しに足す
	modes      modeScan    // 送り方に関わるモード（send.go）
	feed       *screenFeed // 画面の状態を持つ coneko-term（screen.go）。term.attach はこの書き出しを返す
	base       int64       // リングに入っている一番古い seq の下限（引き継いだときは、受け取ったリングの先頭）

	room     chan struct{}   // 送り残しの様子が変わったことを、待っている pump（waitForWindow）に知らせる（容量 1）
	pumpDone chan struct{}   // 今の pump が終わると閉じる。pump が無ければ nil（mu で守る）
	pause    handover.Pauser // 引き継ぎ（handover.go）のために pump を止める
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

func (t *terminal) State() apphost.State {
	loses := apphost.LosesNothing
	if t.Busy() {
		loses = apphost.LosesRunning
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return apphost.State{Alive: t.alive, PID: t.pid, Title: t.title, Folder: t.cwd, Loses: loses}
}

// size は PTY の桁数と行数。
func (t *terminal) size() (cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cols, t.rows
}

// ReadCwd はシェルの cwd を OS から読んで覚え（シェルが動いていて、読めたときだけ）、覚えている cwd と、それが今の値と言えるか（now）を返す。
// now が false なのは、シェルが動いているのに、OS から読めなかったとき（返すのは、前に読めた値か、ペインを作ったときのフォルダ）。
// シェルが動いていないペイン（コマンドが終わっても残したペイン）は、最後の cwd がそのペインの値なので true。
func (t *terminal) ReadCwd() (cwd string, now bool) {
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

// Discard は、閉じるターミナルのプロセスを終わらせる。以後の出力は、画面の状態に入れない。
func (t *terminal) Discard() {
	t.mgr.remove(t)
	t.feed.close()
	t.End()
	t.mu.Lock()
	t.alive = false
	t.mu.Unlock()
}

// End はプロセスを終わらせる（待たない）。画面の状態は残る。
func (t *terminal) End() {
	t.stopFollowing() // 待っている pump を起こす
	ptmx, p := t.proc()
	// SIGHUP を無視するシェルで shutdown が止まらないように、少し待って SIGKILL。
	if p != nil {
		time.AfterFunc(3*time.Second, func() { _ = p.Kill() })
		_ = p.Signal(syscall.SIGHUP)
	}
	// ptmx を閉じても SIGHUP が届く。シェルが SIGHUP を無視しても pump は read の失敗で終わる。
	ptmx.Close()
}

// Busy は、シェルのほかにプログラムが前面で動いているか。PTY の前面のプロセスグループが、
// シェルのもの（シェルは自分の pid のグループを作る）と違えば動いている。
func (t *terminal) Busy() bool {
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

// startProgram は、o のシェル（o.Argv があれば、そのコマンド）を新しい PTY で始める。
func startProgram(o apphost.TerminalOptions) (*pty.Session, error) {
	run := pty.Options{Shell: o.Shell, Args: nil, Dir: o.Dir, Env: o.Env, Cols: o.Cols, Rows: o.Rows}
	if len(o.Argv) > 0 {
		run.Shell, run.Args = o.Argv[0], o.Argv[1:]
	} else {
		if run.Shell == "" {
			run.Shell = pty.DefaultShell()
		}
		run.Args, run.Env = shellinit.Command(run.Shell, o.Env, o.Tools)
	}
	return pty.Start(run)
}

// Start は o のプログラムを新しい PTY で始める。PTY の起動は apps/terminal/backend/pty が行い、読み出しと流量制御はここで持つ。
// ペインの表のロック（apphost.Terminals.Start）を持って呼ぶ（startPump）。
func (m *manager) Start(id string, o apphost.TerminalOptions) (*apphost.Program, error) {
	sess, err := startProgram(o)
	if err != nil {
		return nil, apphost.Errorf(apphost.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), m.log), sess.Cmd()
	t := &terminal{
		mgr: m, id: id, pid: sess.Pid(), prog: nil,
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
		partial:   partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil},
		following: false,
		progress:  time.Time{},
		room:      make(chan struct{}, 1),
		base:      0,
		pumpDone:  nil,
		pause:     handover.Pauser{},
	}
	t.cwd = normalizePath(o.Dir) // 以後 cwd の変化を見るので、読み取った値（実パス）に合わせる
	p := m.add(t)                // すぐに終わっても、Exited に渡せるように、読み始める前に
	t.startPump()
	return p, nil
}

// Restart は、終わったターミナルで o のプログラムを始める（出力と画面は続きから）。ペインの表のロック（apphost.Terminals.Start）を持って呼ぶ（startPump）。
func (t *terminal) Restart(o apphost.TerminalOptions) (apphost.State, error) {
	sess, err := startProgram(o)
	if err != nil {
		return apphost.State{}, apphost.Errorf(apphost.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), t.mgr.log), sess.Cmd()
	t.mu.Lock()
	t.ptmx, t.cmd, t.process, t.pid, t.alive = ptmx, cmd, cmd.Process, sess.Pid(), true
	t.cwd = normalizePath(o.Dir)
	t.osc = oscScan{state: 0, buf: nil}
	t.partial = partialSeq{state: partialNone, osc: false, uploading: false, plain: 0, buf: nil} // 前のプログラムが書きかけたものに、続きは来ない
	t.mu.Unlock()
	st := t.State() // 始めたときの様子（すぐに終わっても、始めたものの pid を返す）
	t.startPump()
	return st, nil
}

func (m *manager) get(id string) (*terminal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.terms[id]
	if t == nil {
		return nil, apphost.Errorf(apphost.CodeNotFound, "no such terminal: %s", id)
	}
	return t, nil
}

// startPump は今の PTY を読む pump を始める。ペインの表のロック（apphost.Terminals.Start）を持って呼ぶ（shutdown の Wait より前に Add するため）。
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

// waitForWindow は、画像のデータの途中で、GUI が受け取り続けているのに送り残しが溜まっている間、待つ。ack が ackWait の間進まなければ、
// 次に ack か attach が来るまで待たないことにする。引き継ぎ（Freeze）が止めに来たら戻る。
func (t *terminal) waitForWindow() {
	start := time.Now()
	for {
		t.mu.Lock()
		if !t.partial.image() || !t.following || t.total-t.sent < maxUnsent || t.pause.Pausing() {
			t.mu.Unlock()
			return
		}
		since := t.progress
		if start.After(since) {
			since = start
		}
		left := t.mgr.ackWait - time.Since(since)
		if left <= 0 {
			t.following = false
			t.mu.Unlock()
			return
		}
		t.mu.Unlock()
		select {
		case <-t.room:
		case <-time.After(left):
		}
	}
}

// stopFollowing は、GUI が受け取っていないことにして、待っている pump を起こす。
func (t *terminal) stopFollowing() {
	t.mu.Lock()
	t.following = false
	t.mu.Unlock()
	t.signalRoom()
}

// signalRoom は、待っている pump（waitForWindow）に見直させる。
func (t *terminal) signalRoom() {
	select {
	case t.room <- struct{}{}:
	default:
	}
}

// pump は PTY を読み続けてリングバッファに溜め、送れるなら送る。止まった GUI には送らないが、読むのはやめない（画像の途中だけ待つ。waitForWindow）。
// 引き継ぎ（handover.go）のときは、読みの期限を過去にされて止まり（park）、止めるのをやめたら読み直す。
func (t *terminal) pump(ptmx *os.File, cmd *exec.Cmd, p *os.Process) {
	buf := make([]byte, chunkSize)
	for {
		t.waitForWindow()
		n, err := ptmx.Read(buf)
		if n > 0 {
			t.mu.Lock()
			t.ringAppend(buf[:n])
			t.partial.feed(buf[:n])
			if !t.feed.write(buf[:n]) { // ring の seq と画面の状態の位置を合わせるため、同じロックの中で渡す（待たない）
				t.feed.write(t.partial.bytes()) // 始めの状態に戻ったので、シーケンスの途中なら、続きが字にならないようにする
			}
			t.modes.feed(buf[:n])
			title, changed := t.osc.feed(buf[:n])
			if changed {
				t.title = title
			}
			t.mu.Unlock()
			if changed {
				t.mgr.host.Notify("term.title", map[string]any{"termId": t.id, "title": title})
			}
			t.flush()
		}
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.pause.Park()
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
		handover.WaitGone(p, 0)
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
	t.mgr.host.Exited(t.id, t.prog, exit)
}

// setWinsize は PTY の大きさを変える。Fd() は master を blocking にして読みを止められなくするので、SyscallConn で ioctl する
// （creack/pty の Setsize も、1.1.25 からは同じ）。
func setWinsize(f *os.File, cols, rows int) error {
	if f == nil {
		return os.ErrInvalid
	}
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	ws := creackpty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}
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

// pollable は PTY の master を、読みの期限（SetReadDeadline）で読みを止められるものにして返す。引き継ぎで pump を
// 止めるのに使う。creack/pty が返す master は、macOS では blocking の fd を包んだもので、期限が効かない（Linux では、
// 1.1.25 からは初めから効く）。どの OS でも同じに扱えるように、dup して O_NONBLOCK にしたものを包み直す。
// 以後この master には Fd() を呼ばない（setWinsize を使う）。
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
		// GUI がまだ処理していない分が範囲いっぱいなら、リングが溢れても送らない。ここで捨てられた分を飛ばして送り続けると、
		// 出力が GUI より速い間（yes など）は範囲が効かず、GUI に溜まり続けて、打ったキーや session.ping の返事が何秒も遅れる。
		// 範囲の残りが 1 通に満たないときも、ack が進むまで待つ。小さい ack のたびに小さい 1 通を送ると、小さい通が回り続けて
		// 遅くなる（TCP の silly window syndrome と同じ）。
		if t.acked+ackWindow-t.sent < min(chunkSize, t.total-t.sent) {
			t.mu.Unlock()
			return
		}
		// 溢れて捨てられた分は送れないので、受け取ったことにして、残っている先頭から送る。seq が飛んで届くので、GUI は欠けを
		// 知って term.attach で取り直す（そのとき sent と acked が今の位置にそろう）。
		if oldest := t.oldest(); oldest > t.sent {
			t.sent, t.acked = oldest, oldest
		}
		from, data := t.ringBytes(t.sent, min(t.total, t.acked+ackWindow, t.sent+chunkSize))
		if len(data) == 0 {
			t.mu.Unlock()
			return
		}
		seq := from + int64(len(data))
		id := t.id
		t.mu.Unlock()
		if !t.mgr.host.Notify("term.output", map[string]any{
			"termId": id, "seq": seq, "data": base64.StdEncoding.EncodeToString(data),
		}) {
			t.stopFollowing()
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
		t.acked, t.following, t.progress = seq, true, time.Now()
	}
	t.mu.Unlock()
	t.flush()
	t.signalRoom()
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
	t.sent, t.acked, t.following, t.progress = seq, seq, true, time.Now()
	var partial []byte
	if t.alive { // 終わったプログラムの書きかけに続きは来ない。足すと、GUI が次に書く知らせが読み捨てられる
		partial = bytes.Clone(t.partial.bytes())
	}
	t.mu.Unlock()
	t.sendMu.Unlock()
	t.signalRoom()
	r := <-res
	if r.err != nil {
		return nil, apphost.Errorf(apphost.CodeInternalError, "screen snapshot: %v", r.err)
	}
	return map[string]any{
		"seq": seq, "snapshot": base64.StdEncoding.EncodeToString(append(r.data, partial...)), "cols": cols, "rows": rows,
	}, nil
}

// Request は term.* の要求のうち、ターミナルの中のもの（term.attach・resize・input・cd・putFile）を行う。
func (m *manager) Request(method string, params json.RawMessage) (any, error) {
	var p struct {
		TermID string  `json:"termId"`
		Cols   int     `json:"cols"`
		Rows   int     `json:"rows"`
		Data   string  `json:"data"`
		Path   *string `json:"path"` // term.cd
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "invalid params: %v", err)
	}
	t, err := m.get(p.TermID)
	if err != nil {
		return nil, err
	}
	switch method {
	case "term.putFile":
		var f putFileParams
		if err := json.Unmarshal(params, &f); err != nil {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "invalid params: %v", err)
		}
		return m.putFile(f)
	case "term.attach":
		return t.attach()
	case "term.resize":
		if p.Cols <= 0 || p.Rows <= 0 || p.Cols > apphost.MaxTerminalDim || p.Rows > apphost.MaxTerminalDim {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "cols and rows must be 1..%d", apphost.MaxTerminalDim)
		}
		ptmx, _ := t.proc()
		if err := setWinsize(ptmx, p.Cols, p.Rows); err != nil {
			return nil, apphost.Errorf(apphost.CodeNotFound, "terminal has exited: %s", t.id)
		}
		t.mu.Lock()
		t.cols, t.rows = p.Cols, p.Rows
		t.feed.resize(p.Rows, p.Cols) // attach が返す cols・rows と書き出しの大きさをそろえるため、同じロックの中で渡す
		t.mu.Unlock()
		return struct{}{}, nil
	case "term.cd":
		if p.Path == nil {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "path is required")
		}
		// 制御文字（行の編集や端末の行の規律が解釈する）を含むパスは、引用しても守れないので何も打たない
		if hasControlChar(*p.Path) {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "path contains control characters")
		}
		// シェルでないプログラム（vim・REPL・確認待ちなど）が前面にいるときは、打った文字がそのプログラムへの入力になる
		if t.Busy() {
			e := apphost.Errorf(apphost.CodeBusy, "a program is running in the terminal: %s", t.id)
			e.Data, _ = json.Marshal(map[string]any{"reason": apphost.ReasonRunning})
			return nil, e
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, cdInput(*p.Path)); err != nil {
			return nil, apphost.Errorf(apphost.CodeNotFound, "terminal has exited: %s", t.id)
		}
		return struct{}{}, nil
	case "term.input":
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return nil, apphost.Errorf(apphost.CodeInvalidParams, "data is not base64: %v", err)
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, b); err != nil {
			return nil, apphost.Errorf(apphost.CodeNotFound, "terminal has exited: %s", t.id)
		}
		return struct{}{}, nil
	}
	return nil, apphost.Errorf(apphost.CodeMethodNotFound, "method not found: %s", method)
}

// Ack は term.ack を受ける。
func (m *manager) Ack(params json.RawMessage) {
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
// 詰まった PTY のために付けた期限（send.go の typeIn）に、GUI の書きも当たることがある。そのときは書けなかった残りを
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

// normalizePath はシンボリックリンクをたどった絶対パスにする。できなければ Clean しただけ。
func normalizePath(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
