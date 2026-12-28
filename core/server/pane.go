package server

// ターミナルのペインのうち、本体（タブとペインを管理する側）が持つもの。中で動くもの（apphost.Program。apps/terminal）は、ここを知らない。
//
// 本体が持つのは、どのタブ（ワークスペース）のペインか・名前・ペインの中のコマンドが名乗る秘密・作った側のペインの系譜・
// 終わったときに閉じるかの印。ターミナルが持つのは、PTY・プロセス・出力・画面の状態・cwd など、中で動くもの。
// ターミナルでない欄（extra.go）は、ワークスペースが持つ。
//
// ロックの順は nameMu → wsManager.recomputeMu → paneTable.mu → pane.mu・Program の中のロック。

import (
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// pane はターミナルのペイン 1 つ。mu より上のものは、作るときに決まり、変わらない。
type pane struct {
	id   string // "t<番号>"。中のターミナルの termId と同じ
	wsID string // 属するワークスペース（cwd が変わっても変わらない）
	// token は、ペインの中のコマンド（kisui open など）が名乗る秘密（panecmd.EnvToken）。古い版から引き継いだペインでは空
	token string
	// ancestors は、このペインを作ったペインの系譜（古いほうから。panereach.go）。
	// この serve のペインは Server が空。人が Window で開いたペインは空
	ancestors []paneOrigin
	prog      *apphost.Program // 中で動くもの

	mu   sync.Mutex
	name string // ペインの名前（kisui pane title。空なら無い）。OSC のタイトル（terminal.title）とは別
	// keepOnExit は、終わってもペインを閉じない印。動いているのが kisui pane open のコマンド（シェルではない）のペインに付く。
	// 終わっても出力を残す（wsManager.programExited）。term.restart でシェルを始めたら false。
	// 閉じると、保存していないもののある App ごとワークスペースが閉じてしまうペインにも付ける（wsManager.keepEnded）
	keepOnExit bool
	// standIn は、保存していないもののある App の横で、閉じたターミナルの代わりに始めたシェルか（wsManager.replaceShell）
	standIn bool
}

func (p *pane) getName() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.name
}

// size は、中のものの桁数と行数。文字の画面が無ければ、始めるときの大きさ。
func (p *pane) size() (cols, rows int) {
	if p.prog.Screen == nil {
		return startCols, startRows
	}
	return p.prog.Screen.Size()
}

func (p *pane) keeps() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.keepOnExit
}

func (p *pane) setKeep(keep bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.keepOnExit = keep
}

// paneTable は、この serve のターミナルのペインの全部。
type paneTable struct {
	mu     sync.Mutex
	next   int // 最後に振った id の番号
	list   map[string]*pane
	closed bool // serve を止め始めた（以後は足さない）
	// nameMu はペインの名前を付ける操作を 1 つずつにする（名前が重ならないことを確かめてから付けるまでの間に、
	// ほかのペインが同じ名前を取らないように。panename.go）。mu や pane.mu を持ったまま取らない
	nameMu sync.Mutex
}

func newPaneTable() *paneTable {
	return &paneTable{mu: sync.Mutex{}, next: 0, list: map[string]*pane{}, closed: false, nameMu: sync.Mutex{}}
}

// all は今あるペインを返す。
func (l *paneTable) all() []*pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allLocked()
}

func (l *paneTable) allLocked() []*pane {
	out := make([]*pane, 0, len(l.list))
	for _, p := range l.list {
		out = append(out, p)
	}
	return out
}

// in はワークスペース wsID のペインを返す。
func (l *paneTable) in(wsID string) []*pane {
	return slices.DeleteFunc(l.all(), func(p *pane) bool { return p.wsID != wsID })
}

func (l *paneTable) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

func (l *paneTable) get(id string) (*pane, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.list[id]
	if p == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", id)
	}
	return p, nil
}

// add は、id を決めて start にペインを作らせ、表に足す。want は、作り直すペインの id（paneIDFor）。
// start はロックを持ったまま呼ぶ：始まったばかりのプログラムが kisui のコマンドを打っても、ペインが表に入るまで待つように。
func (l *paneTable) add(want string, start func(id string) (*pane, error)) (*pane, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	id, next := l.paneIDFor(want)
	p, err := start(id)
	if err != nil {
		return nil, err
	}
	l.next = next
	l.list[id] = p
	return p, nil
}

// whileIn は、ペイン p がまだ表にあり、serve を止め始めていないことを確かめて、ロックを持ったまま do を行う。
func (l *paneTable) whileIn(p *pane, do func() error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.list[p.id] != p {
		return rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", p.id)
	}
	return do()
}

// remove はペイン id を表から外して返す。無ければ nil。
func (l *paneTable) remove(id string) *pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.list[id]
	delete(l.list, id)
	return p
}

// removeIn はワークスペース wsID のペインを全部、表から外して返す。
func (l *paneTable) removeIn(wsID string) []*pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []*pane
	for id, p := range l.list {
		if p.wsID == wsID {
			out = append(out, p)
			delete(l.list, id)
		}
	}
	return out
}

// close は、serve を止め始めたことを覚え（以後は足さない）、今あるペインを返す。
func (l *paneTable) close() []*pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	return l.allLocked()
}

// closePanes は、serve を止めるときに、全部のペインの中のものを終わらせ、終わるのを待つ。
func (s *Server) closePanes() {
	for _, p := range s.panes.close() {
		p.prog.Discard()
	}
	s.terms.Wait()
}

// terminalHost は apphost.TerminalHost。
type terminalHost struct{ s *Server }

func (h terminalHost) Log() *slog.Logger { return h.s.log }

func (h terminalHost) Notify(method string, params any) bool { return h.s.notifyOwner(method, params) }

func (h terminalHost) ConfiguredShell() string {
	_, sh := h.s.machineDefaults()
	return sh
}

func (h terminalHost) Exited(id string, old *apphost.Program, exit map[string]any) {
	// 終わったペインを閉じる。ワークスペースの最後のターミナルだったら、ワークスペース（画面ではターミナルのタブ）を閉じる
	// （kisui pane open のコマンドのペインは残す）
	h.s.ws.programExited(id, old)
	h.s.notifyOwner("term.exit", exit)
	h.s.ws.recompute()
	h.s.log.Info("term exited", "termId", id, "code", exit["code"])
}

// stopping は、serve を止め始めたか（以後に終わるシェルは、止めるときに終わらせたもの）。
func (l *paneTable) stopping() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}

// paneIDFor は、足すペインの id と、その番号まで使ったあとの next。want が "t<番号>" の形で、まだ無ければ want、そうでなければ
// 次の番号。mu を持って呼ぶ。
func (l *paneTable) paneIDFor(want string) (id string, next int) {
	if n := termIDNum(want); n > 0 && want == fmt.Sprintf("t%d", n) && l.list[want] == nil {
		return want, max(l.next, n)
	}
	n := l.next + 1
	return fmt.Sprintf("t%d", n), n
}

// reserveSaved は、保存していたペインの id の番号までを使ったことにする（作り直す前に呼ぶ）。id の無いペインに振る番号が、
// 後で作り直すペインの id を取らないように。
func (l *paneTable) reserveSaved(list []savedWS) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, x := range list {
		for _, p := range x.Panes {
			l.next = max(l.next, termIDNum(p.ID))
		}
	}
}
