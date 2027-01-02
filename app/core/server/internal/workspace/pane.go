package workspace

// ターミナルのペインのうち、本体（タブとペインを管理する側）が持つもの。中で動くもの（apphost.Program）は、ここを知らない。
//
// 本体が持つのは、どのタブ（ワークスペース）のペインか・名前・ペインの中のコマンドが名乗る秘密・作った側のペインの系譜・
// 終わったときに閉じるかの印。ターミナルが持つのは、PTY・プロセス・出力・画面の状態・cwd など、中で動くもの。
// ターミナルでない欄（extra.go）は、ワークスペースが持つ。
//
// ロックの順は nameMu → Manager.recomputeMu → Panes.mu → pane.mu・Program の中のロック。

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
)

// Pane はターミナルのペイン 1 つ。mu より上のものは、作るときに決まり、変わらない。
type Pane struct {
	ID          string // "t<番号>"。中のターミナルの termId と同じ
	WorkspaceID string // 属するワークスペース（cwd が変わっても変わらない）
	// Token は、ペインの中のコマンド（kisui open など）が名乗る秘密（panecmd.EnvToken）。古い版から引き継いだペインでは空
	Token string
	// Ancestors は、このペインを作ったペインの系譜（古いほうから。app/core/server/internal/commands/reach.go）。
	// この serve のペインは Server が空。人が Window で開いたペインは空
	Ancestors []Origin
	Prog      *apphost.Program // 中で動くもの

	mu   sync.Mutex
	name string // ペインの名前（kisui pane title。空なら無い）。OSC のタイトル（terminal.title）とは別
	// keepOnExit は、終わってもペインを閉じない印。動いているのが kisui pane open のコマンド（シェルではない）のペインに付く。
	// 終わっても出力を残す（Manager.ProgramExited）。term.restart でシェルを始めたら false。
	// 閉じると、保存していないもののある App ごとワークスペースが閉じてしまうペインにも付ける（Manager.keepEnded）
	keepOnExit bool
	// standIn は、保存していないもののある App の横で、閉じたターミナルの代わりに始めたシェルか（Manager.replaceShell）
	standIn bool
}

// NewPane は、ペイン id。prog は、中で動いているもの。
func NewPane(id, wsID, token, name string, ancestors []Origin, keepOnExit bool, prog *apphost.Program) *Pane {
	return &Pane{
		ID: id, WorkspaceID: wsID, Token: token, Ancestors: ancestors, Prog: prog,
		mu: sync.Mutex{}, name: name, keepOnExit: keepOnExit, standIn: false,
	}
}

func (p *Pane) Name() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.name
}

// Size は、中のものの桁数と行数。文字の画面が無ければ、始めるときの大きさ。
func (p *Pane) Size() (cols, rows int) {
	if p.Prog.Screen == nil {
		return startCols, startRows
	}
	return p.Prog.Screen.Size()
}

func (p *Pane) Keeps() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.keepOnExit
}

func (p *Pane) SetKeep(keep bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.keepOnExit = keep
}

// Panes は、この serve のターミナルのペインの全部。
type Panes struct {
	mu     sync.Mutex
	next   int // 最後に振った id の番号
	list   map[string]*Pane
	closed bool // serve を止め始めた（以後は足さない）
	// nameMu はペインの名前を付ける操作を 1 つずつにする（名前が重ならないことを確かめてから付けるまでの間に、
	// ほかのペインが同じ名前を取らないように。pane.go）。mu や pane.mu を持ったまま取らない
	nameMu sync.Mutex
}

func NewPanes() *Panes {
	return &Panes{mu: sync.Mutex{}, next: 0, list: map[string]*Pane{}, closed: false, nameMu: sync.Mutex{}}
}

// All は今あるペインを返す。
func (l *Panes) All() []*Pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allLocked()
}

func (l *Panes) allLocked() []*Pane {
	out := make([]*Pane, 0, len(l.list))
	for _, p := range l.list {
		out = append(out, p)
	}
	return out
}

// LastID は、最後に振った id の番号。
func (l *Panes) LastID() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.next
}

// Adopt は、前の serve から受け取ったペインを入れる。last は、最後に振った id の番号。
func (l *Panes) Adopt(last int, panes []*Pane) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.next = last
	for _, p := range panes {
		l.list[p.ID] = p
	}
}

// in はワークスペース wsID のペインを返す。
func (l *Panes) in(wsID string) []*Pane {
	return slices.DeleteFunc(l.All(), func(p *Pane) bool { return p.WorkspaceID != wsID })
}

func (l *Panes) Count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

func (l *Panes) Get(id string) (*Pane, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.list[id]
	if p == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", id)
	}
	return p, nil
}

// Add は、id を決めて start にペインを作らせ、表に足す。want は、作り直すペインの id（paneIDFor）。
// start はロックを持ったまま呼ぶ：始まったばかりのプログラムが kisui のコマンドを打っても、ペインが表に入るまで待つように。
func (l *Panes) Add(want string, start func(id string) (*Pane, error)) (*Pane, error) {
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

// WhileIn は、ペイン p がまだ表にあり、serve を止め始めていないことを確かめて、ロックを持ったまま do を行う。
func (l *Panes) WhileIn(p *Pane, do func() error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.list[p.ID] != p {
		return rpc.Errorf(rpc.CodeNotFound, "no such terminal: %s", p.ID)
	}
	return do()
}

// Remove はペイン id を表から外して返す。無ければ nil。
func (l *Panes) Remove(id string) *Pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	p := l.list[id]
	delete(l.list, id)
	return p
}

// RemoveIn はワークスペース wsID のペインを全部、表から外して返す。
func (l *Panes) RemoveIn(wsID string) []*Pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []*Pane
	for id, p := range l.list {
		if p.WorkspaceID == wsID {
			out = append(out, p)
			delete(l.list, id)
		}
	}
	return out
}

// Close は、serve を止め始めたことを覚え（以後は足さない）、今あるペインを返す。
func (l *Panes) Close() []*Pane {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	return l.allLocked()
}

// stopping は、serve を止め始めたか（以後に終わるシェルは、止めるときに終わらせたもの）。
func (l *Panes) stopping() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}

// paneIDFor は、足すペインの id と、その番号まで使ったあとの next。want が "t<番号>" の形で、まだ無ければ want、そうでなければ
// 次の番号。mu を持って呼ぶ。
func (l *Panes) paneIDFor(want string) (id string, next int) {
	if n := TermIDNum(want); n > 0 && want == fmt.Sprintf("t%d", n) && l.list[want] == nil {
		return want, max(l.next, n)
	}
	n := l.next + 1
	return fmt.Sprintf("t%d", n), n
}

// reserveSaved は、保存していたペインの id の番号までを使ったことにする（作り直す前に呼ぶ）。id の無いペインに振る番号が、
// 後で作り直すペインの id を取らないように。
func (l *Panes) reserveSaved(list []savedWS) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, x := range list {
		for _, p := range x.Panes {
			l.next = max(l.next, TermIDNum(p.ID))
		}
	}
}

var (
	errNameTaken = errors.New("the name is already used by another pane")
)

var (
	ErrNameLikeID = errors.New("the name looks like the id of a pane (t or x and a number)")
)

// paneIDLike はペインの id の形（"t" と番号。ターミナルでない欄は "x" と番号）。名前には使えない。
var paneIDLike = regexp.MustCompile(`^[tx][0-9]+$`)

// checkNameLocked は、ペイン self（新しいペインなら ""）に name（CleanPaneName を通したもの）を付けてよいかを確かめる。
// 空（名前を外す）はよい。nameMu を持って呼ぶ。
func (l *Panes) checkNameLocked(name, self string) error {
	if name == "" {
		return nil
	}
	if paneIDLike.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrNameLikeID, name)
	}
	for _, p := range l.All() {
		if p.ID != self && p.Name() == name {
			return fmt.Errorf("%w (%s): %q", errNameTaken, p.ID, name)
		}
	}
	return nil
}

// CheckName は、新しいペインに name（CleanPaneName を通したもの）を付けてよいかを確かめる。
func (l *Panes) CheckName(name string) error {
	l.nameMu.Lock()
	defer l.nameMu.Unlock()
	return l.checkNameLocked(name, "")
}

// SetName はペイン p に名前 name（CleanPaneName を通したもの）を付ける。ほかのペインの名前と重なるか、id の形なら断る。
func (l *Panes) SetName(p *Pane, name string) error {
	l.nameMu.Lock()
	defer l.nameMu.Unlock()
	if err := l.checkNameLocked(name, p.ID); err != nil {
		return err
	}
	p.mu.Lock()
	p.name = name
	p.mu.Unlock()
	return nil
}

type Origin struct {
	// Server は、そのペインの serve の serverId。空なら、この serve
	Server string `json:"server,omitempty"`
	// Pane は、その serve でのターミナルの id
	Pane string `json:"pane"`
}

// SplitParams は term.create の split：欄 Target を Dir（"right"・"down"・"left"・"up"）に分けて、新しい欄を足す。
type SplitParams struct {
	Target string `json:"target"`
	Dir    string `json:"dir"`
}

// Window が大きさを知らせるまでの、ターミナルの桁数と行数。
const (
	startCols = 80
	startRows = 24
)

// PaneStart は新しいターミナルの始め方。
type PaneStart struct {
	// ID は、作り直すペインの id（止まる前のもの。store.go）。空・使えない形・もうあるものなら、新しい番号を振る
	ID          string
	Cols, Rows  int
	Dir         string // 始めるフォルダ
	Shell       string // 始めるシェル（実行できるファイルの絶対パス）。Manager.startPane では、空なら、ワークスペースが覚えているシェル（shell.go）
	Env         []string
	WorkspaceID string
	Argv        []string // 空でなければ、シェルの代わりに動かすコマンド（kisui pane split・kisui pane open のコマンド）
	// KeepOnExit は、終わってもペインを閉じず、出力を残す印（Pane.keepOnExit）。付けるのは呼ぶ側で、kisui pane open の
	// コマンドのペインだけ（Manager.createLocked）。付けなければ、終わるとペインを閉じる（シェルと、kisui pane split のコマンド）
	KeepOnExit bool
	Name       string // 欄の名前（kisui pane split --name）。呼ぶ側が nameMu を持って、重ならないことを確かめておく
	// Ancestors は、このペインを作ったペインの系譜（app/core/server/internal/commands/reach.go。人が Window で開いたペインは空）
	Ancestors []Origin
	// Proxy は、シェルの通信を、このペインだけのプロキシに通す印（proxy.go）
	Proxy bool
}

func TermIDNum(id string) int {
	var n int
	fmt.Sscanf(id, "t%d", &n)
	return n
}
