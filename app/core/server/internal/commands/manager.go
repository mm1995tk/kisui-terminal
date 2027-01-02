// Package commands は、ペインの中のプログラムの頼みを受ける：kisui open・kisui pane・kisui tab・kisui arecord などのコマンドと、
// ターミナルの場所に App を出させる shj。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// 頼みは serve-primary.rpc（listen.go）に届く。頼んだペインを秘密で確かめ（command.go）、届いてよいペインかを決め（reach.go）、
// このマシンで行うか、Window に頼んで答えを待つ（waits.go）。Window の答えは Answer で受ける。
//
// kisui serve の状態（app/core/server）は知らない。要るものは Deps で受け取る。
package commands

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// Deps は、Manager が使うものの全部。
type Deps struct {
	Log *slog.Logger
	// SocketPath は serve-primary.rpc の場所
	SocketPath string
	// ServerID は、この serve の番号（別のマシンのペインと見分ける）。引き継ぐと、前の serve の番号に替わる
	ServerID func() string
	// ReachAll は、ペインの中のコマンドが、このマシンの全部のペインに届いてよいか（server.Options.PaneReachAll）。nil なら、いつも false
	ReachAll   func() bool
	Panes      *workspace.Panes
	Workspaces *workspace.Manager
	Apps       *apps.Manager
	// AppNames は、始めてよい App の名前（server.Options.Apps）
	AppNames []string
	// ProgramOf は、ターミナルでない欄 e の中で動くもの
	ProgramOf func(e workspace.Extra) *apphost.Program
	Targets   Targets
	// AppCommand は、App のコマンド（kisui db など）の頼み rq を行うもの。App のコマンドでなければ nil
	AppCommand func(rq panecmd.Request) func(ctx context.Context) (panecmd.Reply, error)
	Window     Window
	// PersonWait は、Window の前の人が決めることのある頼み（kisui pane の --machine と、long の付いた window.run）の答えを待つ時間
	PersonWait time.Duration
	Serving    Serving
}

// Targets は、kisui open の相手から、欄を作る（ID は付けない）。
type Targets interface {
	// File は、path のファイルを出す欄
	File(path string) (workspace.Extra, error)
	// App は、App name で path を開く欄。pathEnv は、App に渡す PATH
	App(name, path, pathEnv string) (workspace.Extra, error)
}

// Window は、いまつながっている Window。
type Window interface {
	// Notify は通知を送る。送れたら true
	Notify(method string, params any) bool
	// Capabilities は、Window が session.hello で知らせた印。つながっていなければ ok は false
	Capabilities() (caps []string, ok bool)
}

// Serving は、次の serve への引き継ぎとの兼ね合い。
type Serving interface {
	// While は、引き継ぎを待たせて f を動かす。もう引き継いでいれば、f を動かさずに、その理由を返す
	While(f func()) error
	// WaitHandover は、進んでいる引き継ぎがあれば終わるまで待ち、引き継いだかを返す
	WaitHandover() bool
	// HandedOver は、もう引き継いだか
	HandedOver() bool
}

// Manager は、ペインの中のプログラムの頼みを受ける。
type Manager struct {
	deps Deps

	mu      sync.Mutex
	open    *listener         // 開いている serve-primary.rpc。無ければ nil
	adopted *net.UnixListener // 前の serve から受け取って、まだ開いていない待ち受け。無ければ nil
	path    string            // adopted の場所
	closed  bool              // 止め始めた。以後は開かない

	// Window の答えを待っている頼み
	updates    *Waits[panecmd.UpdateResult] // kisui update（update.go）
	opens      *Waits[paneOpenResult]       // kisui pane open（open.go）
	relays     *Waits[paneRelayResult]      // kisui pane の --machine（relay.go）
	windowRuns *Waits[windowRunResult]      // Window に頼むコマンド（window.go）
	mics       micTable                     // 録っているマイク（mic.go）
}

// New は Manager を作る。まだ頼みを受けない（Start か Resume で受け始める）。
func New(deps Deps) *Manager {
	return &Manager{
		deps: deps, mu: sync.Mutex{}, open: nil, adopted: nil, path: "", closed: false,
		updates: NewWaits[panecmd.UpdateResult]("u"), opens: NewWaits[paneOpenResult]("o"),
		relays: NewWaits[paneRelayResult]("r"), windowRuns: NewWaits[windowRunResult]("x"),
		mics: micTable{mu: sync.Mutex{}, next: 0, m: nil},
	}
}

// Answer は、頼みへの Window の答えの通知 method を受ける。いまの Window のものだけを渡す。答えの通知でなければ false。
func (m *Manager) Answer(method string, params json.RawMessage) bool {
	switch method {
	case "update.result":
		m.updated(params)
	case "pane.opened":
		m.paneOpened(params)
	case "pane.relayed":
		m.paneRelayed(params)
	case "window.ran":
		m.windowRan(params)
	case "mic.started":
		m.micStarted(params)
	case "mic.data":
		m.micData(params)
	case "mic.stopped":
		m.micStopped(params)
	default:
		return false
	}
	return true
}

// listening は、開いている待ち受け。無ければ nil。
func (m *Manager) listening() *listener {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.open
}

// Pause は、引き継ぎのために、頼みを受けるのを止める。閉じない。戻す処理は undo に渡す。
func (m *Manager) Pause(undo func(func())) error {
	if l := m.listening(); l != nil {
		return unixsock.PauseListener(l.ln, undo)
	}
	return nil
}

// Collect は、待ち受けを次の serve に渡す形にする。fd は、fds の中の位置。開いていなければ ok は false。
func (m *Manager) Collect(fds *unixsock.FDList) (path string, fd int, ok bool, err error) {
	l := m.listening()
	if l == nil {
		return "", 0, false, nil
	}
	fd, err = fds.Add(l.ln)
	return l.path, fd, true, err
}

// Adopt は、前の serve の待ち受けを受け取る。まだ受けない。
func (m *Manager) Adopt(path string, ln *net.UnixListener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.adopted, m.path = ln, path
}

// Resume は、受け取った待ち受けで受け始める。受け取っていなければ、新しく開く。
func (m *Manager) Resume() {
	m.mu.Lock()
	ln, path := m.adopted, m.path
	m.adopted = nil
	m.mu.Unlock()
	if ln == nil {
		m.Start()
		return
	}
	m.serve(ln, path)
}

// Release は、次の serve に渡した（または、受け取ったが動かさずにやめた）こちらの fd を閉じる。ソケットは消さない。
func (m *Manager) Release() {
	m.mu.Lock()
	l, ln := m.open, m.adopted
	m.mu.Unlock()
	switch {
	case l != nil:
		l.close()
	case ln != nil:
		ln.SetUnlinkOnClose(false)
		ln.Close()
	}
}
