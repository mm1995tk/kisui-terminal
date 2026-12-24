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
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/creack/pty"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/internal/term"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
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

// termManager はサーバー全体のターミナル。
// command-end（OSC 133;D）をサーバーで取り出さない理由は docs/design/gui-protocol.md の「ターミナル」を見る。
type termManager struct {
	srv   *Server
	mu    sync.Mutex
	next  int
	terms map[string]*terminal
	// nameMu は欄の名前を付ける操作を 1 つずつにする（名前が重ならないことを確かめてから付けるまでの間に、
	// ほかの欄が同じ名前を取らないように。panename.go）。mu や terminal.mu を持ったまま取らない
	nameMu sync.Mutex
	wg     sync.WaitGroup
	closed bool
}

func newTermManager(s *Server) *termManager {
	return &termManager{
		srv:    s,
		terms:  map[string]*terminal{},
		mu:     sync.Mutex{},
		next:   0,
		nameMu: sync.Mutex{},
		wg:     sync.WaitGroup{},
		closed: false,
	}
}

// all は今あるターミナルを返す。
func (m *termManager) all() []*terminal {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*terminal, 0, len(m.terms))
	for _, t := range m.terms {
		out = append(out, t)
	}
	return out
}

func (m *termManager) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.terms)
}

// shutdown は全部のシェルに SIGHUP を送り、終わるのを待つ。
func (m *termManager) shutdown() {
	m.mu.Lock()
	m.closed = true
	var all []*terminal
	for _, t := range m.terms {
		all = append(all, t)
	}
	m.mu.Unlock()
	for _, t := range all {
		t.hangup()
	}
	m.wg.Wait()
}

// stopping は shutdown が始まったか（以後に終わるシェルは、shutdown が終わらせたもの）。
func (m *termManager) stopping() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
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

	mu   sync.Mutex
	cwd  string // シェルの今の cwd（workspace.go が更新）
	wsID string // 属するワークスペース（作るときに決まり、cwd が変わっても変わらない）
	// keepOnExit は、終わってもペインを閉じない印。動いているのが kisui pane open のコマンド（シェルではない）のペインに付く。
	// 終わっても出力を残す（wsManager.termExited）。term.restart でシェルを始めたら false。
	// 閉じると、保存していないもののある App ごとワークスペースが閉じてしまうペインにも付ける（wsManager.keepEnded）
	keepOnExit bool
	// standIn は、保存していないもののある App の横で、閉じたターミナルの代わりに始めたシェルか（wsManager.replaceShell）
	standIn    bool
	token      string // 欄の中のコマンド（kisui open など）が名乗る秘密（panecmd.EnvToken）。古い版から引き継いだターミナルでは空
	cols, rows int
	title      string
	name       string // 欄の名前（kisui pane title。空なら無い）。OSC のタイトル（title）とは別
	// ancestors は、このペインを作ったペインの系譜（古いほうから。panereach.go）。作るときに決まり、変わらない。
	// この serve のペインは Server が空。人が Window で開いたペインは空
	ancestors []paneOrigin
	alive     bool
	ring      []byte // 循環バッファ。直近 ringSize バイトが入っている
	total     int64  // これまでに読んだバイト数（seq）
	sent      int64  // ここまで送った
	acked     int64  // GUI が処理したと言ったところ
	osc       oscScan
	modes     modeScan    // 送り方に関わるモード（panesend.go）
	feed      *screenFeed // 画面の状態を持つ coneko-term（screen.go）。term.attach はこの書き出しを返す
	base      int64       // リングに入っている一番古い seq の下限（引き継いだときは、受け取ったリングの先頭）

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

func (t *terminal) info() map[string]any {
	t.mu.Lock()
	defer t.mu.Unlock()
	return map[string]any{
		"termId": t.id, "pid": t.pid, "cwd": t.cwd, "workspaceId": t.wsID,
		"title": t.title, "cols": t.cols, "rows": t.rows, "alive": t.alive,
	}
}

// proc は今のシェルの PTY とプロセス。term.restart で入れ替わる。
func (t *terminal) proc() (*os.File, *os.Process) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ptmx, t.process
}

// hangup は、忘れるターミナルのプロセスを終わらせる。以後の出力は、画面の状態に入れない。
func (t *terminal) hangup() {
	t.feed.close()
	t.end()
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

// termStart は新しいターミナルの始め方。
type termStart struct {
	// id は、作り直すペインの id（止まる前のもの。workspace_store.go）。空・使えない形・もうあるものなら、新しい番号を振る
	id         string
	cols, rows int
	dir        string // 始めるフォルダ
	shell      string // 始めるシェル（実行できるファイルの絶対パス）。空なら、ワークスペースが覚えているシェル（shell.go）
	env        []string
	wsID       string
	argv       []string // 空でなければ、シェルの代わりに動かすコマンド（kisui pane split・kisui pane open のコマンド）
	// keepOnExit は、終わってもペインを閉じず、出力を残す印（terminal.keepOnExit）。付けるのは呼ぶ側で、kisui pane open の
	// コマンドのペインだけ（wsManager.createLocked）。付けなければ、終わるとペインを閉じる（シェルと、kisui pane split のコマンド）
	keepOnExit bool
	name       string // 欄の名前（kisui pane split --name）。呼ぶ側が nameMu を持って、重ならないことを確かめておく
	// ancestors は、このペインを作ったペインの系譜（panereach.go。人が Window で開いたペインは空）
	ancestors []paneOrigin
	// proxy は、シェルの通信を、このペインだけのプロキシに通す印（proxy.go）
	proxy bool
}

// paneIDFor は、始めるターミナルの id と、その番号まで使ったあとの next。want が "t<番号>" の形で、まだ無ければ want、そうでなければ
// 次の番号。mu を持って呼ぶ。
func (m *termManager) paneIDFor(want string) (id string, next int) {
	if n := termIDNum(want); n > 0 && want == fmt.Sprintf("t%d", n) && m.terms[want] == nil {
		return want, max(m.next, n)
	}
	n := m.next + 1
	return fmt.Sprintf("t%d", n), n
}

// reserveSaved は、保存していたペインの id の番号までを使ったことにする（作り直す前に呼ぶ）。id の無いペインに振る番号が、
// 後で作り直すペインの id を取らないように。
func (m *termManager) reserveSaved(list []savedWS) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range list {
		for _, p := range x.Panes {
			m.next = max(m.next, termIDNum(p.ID))
		}
	}
}

// start はシェルを始めてターミナルを足す。ワークスペースの一覧は作り直さない（呼ぶ側がする）。
func (m *termManager) start(a termStart) (*terminal, error) {
	if fi, err := os.Stat(a.dir); err != nil || !fi.IsDir() {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "cwd is not a directory: %s", a.dir)
	}
	sh := a.shell
	if sh == "" {
		sh = m.srv.ws.rememberedShell(a.wsID)
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	id, next := m.paneIDFor(a.id)
	// プロキシに通すペイン（proxy.go。#409）には、プロキシと認証局の環境変数を渡す
	// （頼まれた env を後ろに置くので、同じ名前は頼まれた方が勝つ）
	if a.proxy {
		if _, err := m.srv.proxy.start(paneScopePrefix+id, id); err != nil {
			m.mu.Unlock()
			return nil, err
		}
	}
	started := false
	defer func() {
		if !started {
			m.srv.proxy.closeTerm(id)
		}
	}()
	env := append(m.srv.proxy.envFor(id), a.env...)
	// 起動する shj が自分で名乗れるように、すべての欄に渡す（値はその欄の id。KISUI_PANE と同じ）。
	// どの欄の shj でも名乗れる（#551）。
	env = append(slices.Clone(env), ctl.EnvGUIPrimary+"="+id)
	if a.wsID != "" {
		// 同じワークスペースのどのターミナルからも、連携している shj に届くように（ctl.GUILinkPath。どの shj に向けるかは wsState.relink）。
		env = append(slices.Clone(env), ctl.EnvGUIWorkspace+"="+a.wsID)
	}
	// 欄の中のコマンド（kisui open など。panecmd）が serve に話しかけるための、ソケット・ターミナルの id・秘密。
	// kisui 自身のフォルダも PATH に足す（Nix のように kisui が PATH に無い配り方でも打てるように）
	token, err := newPaneToken()
	if err != nil {
		m.mu.Unlock()
		return nil, rpc.Errorf(rpc.CodeInternalError, "pane token: %v", err)
	}
	env = append(slices.Clone(env),
		panecmd.EnvSocket+"="+m.srv.primarySocketPath(),
		panecmd.EnvPane+"="+id,
		panecmd.EnvToken+"="+token)
	// PTY の起動は ui/internal/term と同じ（TUI のターミナルも使う）。読み出しと流量制御はここで持つ。
	// 欄の中の shj は、kisui と一緒に配った shj を先に使う（PATH の先頭に足し、起動ファイルのあとにも入れ直す）
	dirs := lookupPaneDirs()
	var args []string
	if len(a.argv) > 0 {
		sh, args = a.argv[0], a.argv[1:]
		env = withKisuiPath(env, dirs)
	} else {
		args, env = bundledShellWith(sh, shellEnv(sh, env), dirs)
	}
	sess, err := term.Start(term.Options{Shell: sh, Args: args, Dir: a.dir, Env: env, Cols: a.cols, Rows: a.rows})
	if err != nil {
		m.mu.Unlock()
		return nil, rpc.Errorf(rpc.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), m.srv.log), sess.Cmd()
	m.next = next
	t := &terminal{
		mgr: m, id: id, pid: sess.Pid(),
		ptmx: ptmx, cmd: cmd, process: cmd.Process, cols: a.cols, rows: a.rows, alive: true,
		ring: make([]byte, ringSize), wsID: a.wsID, keepOnExit: a.keepOnExit, standIn: false, token: token, name: a.name, ancestors: a.ancestors,
		feed:    newScreenFeed(m.srv.log, a.rows, a.cols),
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
	t.cwd = normalizePath(a.dir) // 以後 cwd の変化を見るので、読み取った値（実パス）に合わせる
	m.terms[t.id] = t
	started = true
	t.startPump()
	m.mu.Unlock()
	m.srv.log.Info("term created", "termId", t.id, "pid", t.pid, "shell", sh, "cwd", a.dir, "workspace", a.wsID, "keepOnExit", a.keepOnExit)
	return t, nil
}

// startDirFor は、term.create で足すペインを始めるフォルダ。ワークスペースが無ければ not_found。
//   - p.Dir がある（#610）：そのフォルダでだけ始める。絶対パスのフォルダでなければ、ほかのフォルダでは始めずに断る（shell.go の requiredDir）。
//   - 無い：分けるペイン target（split.target）のシェルの cwd。split が無い（古い Window）・ターミナルでないペインを分けるときは、
//     フォーカスしているペインの cwd（focus.go の paneDir）。
func (m *termManager) startDirFor(p termCreateParams, target string) (string, *rpc.Error) {
	if p.Dir != nil {
		if !m.srv.ws.has(p.WorkspaceID) {
			return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID)
		}
		return requiredDir(*p.Dir)
	}
	dir, ok := m.srv.ws.paneDir(p.WorkspaceID, target)
	if !ok {
		return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID)
	}
	return dir, nil
}

// create は term.create。ワークスペースにターミナルのペインを足す。
func (m *termManager) create(p termCreateParams) (any, error) {
	if p.Cols <= 0 || p.Rows <= 0 || p.Cols > maxTermDim || p.Rows > maxTermDim {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "cols and rows must be 1..%d", maxTermDim)
	}
	var env []string
	for k, v := range p.Env {
		if k == "" || strings.ContainsAny(k, "=\x00") {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid env name: %q", k)
		}
		env = append(env, k+"="+v)
	}
	var want splitParams
	if p.Split != nil {
		want = *p.Split
		if want.Target == "" {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "split.target is required")
		}
	}
	dir, derr := m.startDirFor(p, want.Target)
	if derr != nil {
		return nil, derr
	}
	// 足す場所を決めるのと作るのを、recompute と同じロックで 1 つずつにする
	m.srv.ws.recomputeMu.Lock()
	defer m.srv.ws.recomputeMu.Unlock()
	place, perr := m.srv.ws.planSplit(p.WorkspaceID, want.Target, want.Dir)
	if perr != nil {
		code := rpc.CodeBusy
		switch {
		case errors.Is(perr, errNoWorkspace), errors.Is(perr, errNoPane):
			code = rpc.CodeNotFound
		case errors.Is(perr, errBadDir):
			code = rpc.CodeInvalidParams
		}
		return nil, rpc.Errorf(code, "%v", perr)
	}
	sh, serr := m.srv.ws.shellFor(p.WorkspaceID, p.Shell)
	if serr != nil {
		return nil, serr
	}
	t, err := m.start(termStart{
		id:         "",
		cols:       p.Cols,
		rows:       p.Rows,
		dir:        dir,
		shell:      sh,
		env:        env,
		wsID:       p.WorkspaceID,
		argv:       nil,
		keepOnExit: false,
		name:       "",
		ancestors:  nil,
		proxy:      p.Proxy,
	})
	if err != nil {
		return nil, err
	}
	m.srv.ws.rememberShell(p.WorkspaceID, p.Shell)
	m.srv.ws.placePane(p.WorkspaceID, t.id, place)
	m.srv.ws.recomputeLocked()
	t.mu.Lock()
	defer t.mu.Unlock()
	return map[string]any{"termId": t.id, "pid": t.pid, "cwd": t.cwd}, nil
}

// closeWorkspace はワークスペースのターミナルを全部終わらせて忘れる。
func (m *termManager) closeWorkspace(wsID string) {
	m.mu.Lock()
	var mine []*terminal
	for id, t := range m.terms {
		t.mu.Lock()
		own := t.wsID == wsID
		t.mu.Unlock()
		if own {
			mine = append(mine, t)
			delete(m.terms, id)
		}
	}
	m.mu.Unlock()
	for _, t := range mine {
		m.srv.proxy.closeTerm(t.id)
		t.hangup()
		t.mu.Lock()
		t.alive = false
		t.mu.Unlock()
	}
}

// restart は、プロセスが終わっても残したペイン（keepOnExit）に新しいシェルを始める（termId はそのまま）。フォルダは、
// そのペインの最後の cwd。shell は Window が渡したシェル（nil なら渡していない。shell.go）。残したペインでなければ断る
// （ほかのペインは、終わると serve が閉じるので、始め直すものが無い）。
func (m *termManager) restart(t *terminal, shell *string) (any, error) {
	t.mu.Lock()
	keep, alive, wsID, cols, rows, dir := t.keepOnExit, t.alive, t.wsID, t.cols, t.rows, t.cwd
	t.mu.Unlock()
	if alive {
		return nil, rpc.Errorf(rpc.CodeBusy, "the shell is still running: %s", t.id)
	}
	if !keep {
		return nil, rpc.Errorf(rpc.CodeDenied, "only a pane kept after its command ended can be restarted: %s", t.id)
	}
	if !m.srv.ws.has(wsID) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	if fi, err := os.Stat(dir); dir == "" || err != nil || !fi.IsDir() {
		// フォルダが無くなっていたら、start_dir（それも無ければ ~）で始める。
		dir = m.srv.ws.startDir()
	}
	sh, serr := m.srv.ws.shellFor(wsID, shell)
	if serr != nil {
		return nil, serr
	}
	m.mu.Lock()
	if m.closed || m.terms[t.id] != t {
		m.mu.Unlock()
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", t.id)
	}
	args, env := bundledShell(sh, shellEnv(sh, append(m.srv.proxy.envFor(t.id), ctl.EnvGUIPrimary+"="+t.id, ctl.EnvGUIWorkspace+"="+wsID)))
	sess, err := term.Start(term.Options{Shell: sh, Args: args, Dir: dir, Env: env, Cols: cols, Rows: rows})
	if err != nil {
		m.mu.Unlock()
		return nil, rpc.Errorf(rpc.CodeInternalError, "start shell: %v", err)
	}
	ptmx, cmd := pollable(sess.File(), m.srv.log), sess.Cmd()
	t.mu.Lock()
	t.ptmx, t.cmd, t.process, t.pid, t.alive = ptmx, cmd, cmd.Process, sess.Pid(), true
	t.keepOnExit = false // 始めたのはシェル。終わればペインを閉じる
	t.cwd = normalizePath(dir)
	t.osc = oscScan{state: 0, buf: nil}
	cwd, pid := t.cwd, t.pid
	t.mu.Unlock()
	t.startPump()
	m.mu.Unlock()
	m.srv.ws.recomputeMu.Lock()
	m.srv.ws.rememberShell(wsID, shell)
	m.srv.ws.recomputeMu.Unlock()
	m.srv.log.Info("term restarted", "termId", t.id, "pid", pid, "cwd", dir)
	return map[string]any{"pid": pid, "cwd": cwd}, nil
}

func (m *termManager) get(id string) (*terminal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.terms[id]
	if t == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", id)
	}
	return t, nil
}

// startPump は今の PTY を読む pump を始める。m.mu を持って呼ぶ（shutdown の Wait より前に Add するため）。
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
				t.mgr.srv.notifyOwner("term.title", map[string]any{"termId": t.id, "title": title})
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
	// 終わったペインを閉じる。ワークスペースの最後のターミナルだったら、ワークスペース（画面ではターミナルのタブ）を閉じる
	// （kisui pane open のコマンドのペインは残す）
	t.mgr.srv.ws.termExited(t)
	t.mgr.srv.notifyOwner("term.exit", exit)
	t.mgr.srv.ws.recompute()
	t.mgr.srv.log.Info("term exited", "termId", t.id, "code", exit["code"])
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
		if !t.mgr.srv.notifyOwner("term.output", map[string]any{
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

type termCreateParams struct {
	WorkspaceID string `json:"workspaceId"`
	Cols        int    `json:"cols"`
	Rows        int    `json:"rows"`
	// Shell は始めるシェル（shell.go）。無ければ、ワークスペースが覚えているシェル
	Shell *string           `json:"shell"`
	Env   map[string]string `json:"env"`
	// Split は足す場所。無ければ Window が決める
	Split *splitParams `json:"split,omitempty"`
	// Dir は始めるフォルダ（Workspace context のパスを、今のタブのペインで開く。#610。CapTermCreateDir）。あれば、分けるペインの cwd を
	// 使わず、このフォルダでだけ始める。~ と ~/x はこのマシンのホーム。絶対パスのフォルダでなければ、ペインを足さずに断る
	// （workspace.create の requireDir と同じ確かめ。shell.go の requiredDir）
	Dir *string `json:"dir"`
	// Proxy は、このペインの通信を、このペインだけのプロキシに通して始める印（proxy.go。CapProxyPane）
	Proxy bool `json:"proxy"`
}

// splitParams は term.create の split：欄 Target を Dir（"right"・"down"・"left"・"up"）に分けて、新しい欄を足す。
type splitParams struct {
	Target string `json:"target"`
	Dir    string `json:"dir"`
}

// notifyOwner は今の GUI に通知を送る。送れたら true。
func (s *Server) notifyOwner(method string, params any) bool {
	s.mu.Lock()
	o := s.owner
	s.mu.Unlock()
	if o == nil {
		return false
	}
	return o.conn.Notify(method, params) == nil
}

// termRequest は term.* のうち返事のあるもの。扱わないメソッドは handled == false。
func (ss *session) termRequest(req *rpc.Message) (res any, err error, handled bool) {
	m := ss.srv.terms
	switch req.Method {
	case "term.create", "term.list", "term.attach", "term.close", "term.restart", "term.resize", "term.input", "term.cd":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	switch req.Method {
	case "term.create":
		var p termCreateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
		}
		res, err = m.create(p)
		return res, err, true
	case "term.list":
		m.mu.Lock()
		all := make([]*terminal, 0, len(m.terms))
		for _, t := range m.terms {
			all = append(all, t)
		}
		m.mu.Unlock()
		list := make([]map[string]any, 0, len(all))
		for _, t := range all {
			list = append(list, t.info())
		}
		sortTerms(list)
		return map[string]any{"terms": list}, nil, true
	}
	var p struct {
		TermID string  `json:"termId"`
		Cols   int     `json:"cols"`
		Rows   int     `json:"rows"`
		Data   string  `json:"data"`
		Path   *string `json:"path"`
		Shell  *string `json:"shell"` // term.restart：始めるシェル（shell.go）
		// WorkspaceID は term.cd だけ：あれば、termId の代わりに、そのワークスペースのフォーカスしているターミナルのペインに打つ
		WorkspaceID string `json:"workspaceId"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
	}
	if req.Method == "term.cd" && p.WorkspaceID != "" {
		// ツリーの「ここへ移動」は、ツリーの根（フォルダ）を求めた元のペイン（フォーカスしているターミナルのペイン。focus.go）に打つ。
		// そのシェルが cd すれば、フォルダとツリーが切り替わる。termId は、workspaceId を知らない古い serve のためのもの
		ft, ok := ss.srv.ws.focusTermOf(p.WorkspaceID)
		if !ok {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID), true
		}
		if ft == nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no terminal pane in the workspace: %s", p.WorkspaceID), true
		}
		p.TermID = ft.id
	}
	t, err := m.get(p.TermID)
	if err != nil {
		return nil, err, true
	}
	switch req.Method {
	case "term.attach":
		res, err = t.attach()
		return res, err, true
	case "term.restart":
		res, err = m.restart(t, p.Shell)
		return res, err, true
	case "term.close":
		ss.srv.ws.closeTerminal(t.id)
		return struct{}{}, nil, true
	case "term.resize":
		if p.Cols <= 0 || p.Rows <= 0 || p.Cols > maxTermDim || p.Rows > maxTermDim {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "cols and rows must be 1..%d", maxTermDim), true
		}
		ptmx, _ := t.proc()
		if err := setWinsize(ptmx, p.Cols, p.Rows); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id), true
		}
		t.mu.Lock()
		t.cols, t.rows = p.Cols, p.Rows
		t.feed.resize(p.Rows, p.Cols) // attach が返す cols・rows と書き出しの大きさをそろえるため、同じロックの中で渡す
		t.mu.Unlock()
		return struct{}{}, nil, true
	case "term.cd":
		// 制御文字（行の編集や端末の行の規律が解釈する）を含むパスは、引用しても守れないので何も打たない。
		if p.Path == nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "path is required"), true
		}
		if hasControlChar(*p.Path) {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "path contains control characters"), true
		}
		// ツリーの「ここへ移動」。シェルでないプログラム（vim・REPL・確認待ちなど）が
		// 前面にいるときは、打った文字がそのプログラムへの入力になってしまうので送らず、busy で断る。
		if t.busy() {
			e := rpc.Errorf(rpc.CodeBusy, "a program is running in the terminal: %s", t.id)
			e.Data, _ = json.Marshal(map[string]any{"reason": "running"})
			return nil, e, true
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, cdInput(*p.Path)); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id), true
		}
		return struct{}{}, nil, true
	default: // term.input
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "data is not base64: %v", err), true
		}
		ptmx, _ := t.proc()
		if err := writeInput(ptmx, b); err != nil {
			return nil, rpc.Errorf(rpc.CodeNotFound, "terminal has exited: %s", t.id), true
		}
		return struct{}{}, nil, true
	}
}

// termNotify は term.ack を受ける。
func (ss *session) termNotify(req *rpc.Message) {
	if req.Method != "term.ack" || ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		TermID string `json:"termId"`
		Seq    int64  `json:"seq"`
	}
	if json.Unmarshal(req.Params, &p) != nil {
		return
	}
	if t, err := ss.srv.terms.get(p.TermID); err == nil {
		t.ack(p.Seq)
	}
}

func sortTerms(l []map[string]any) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && termNum(l[j]) < termNum(l[j-1]); j-- {
			l[j], l[j-1] = l[j-1], l[j]
		}
	}
}

func termNum(m map[string]any) int { return termIDNum(m["termId"].(string)) }

func termIDNum(id string) int {
	var n int
	fmt.Sscanf(id, "t%d", &n)
	return n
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

// shellQuote は、シェルに渡す 1 語にする（単引用符で囲み、中の ' は '\” にする。bash・zsh・fish で同じ意味）。
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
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

// cdInput は term.cd がシェルに打つ文字。入力の途中の行に続けて実行されないよう、行末へ行って
// 行頭まで消してから打つ（Ctrl+E・Ctrl+U）。
func cdInput(path string) []byte {
	return []byte("\x05\x15cd -- " + shellQuote(path) + "\r")
}

// closeTerm はターミナルを終わらせて忘れる（term.close と欄を閉じるときで同じ）。呼ぶ側が一覧を作り直す。
// ワークスペースの最後のターミナルかどうかは見ない（見るのは wsManager.closeTerminal）。
func (m *termManager) closeTerm(id string) {
	t, err := m.get(id)
	if err != nil {
		return
	}
	m.mu.Lock()
	delete(m.terms, id)
	m.mu.Unlock()
	m.srv.proxy.closeTerm(id)
	t.hangup()
	t.mu.Lock()
	t.alive = false
	t.mu.Unlock()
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
