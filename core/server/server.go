// Package server は画面を持たない常駐プロセス「kisui serve」の中身。
// Unix ソケットで JSON-RPC を話す。設計は docs/design/gui-protocol.md の 3 章。
//
// 今あるメソッドは session.* / server.info / server.handover（handover.go）/ term.*（panestart.go）/ proxy.*（proxy.go）/ workspace.*（workspace.go）/
// pane.*（paneopen.go、panerelay.go、place.go）/ app.*（apps.go）と、
// 差し込まれた App のもの（db.* など。backend.go）。
package server

import (
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/apps"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/install"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/proxyscope"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// Protocol はこのサーバーが話すプロトコルの版。major が違うとつながらない。minor は互換。
var Protocol = ProtocolVersion{Major: 5, Minor: 0}

// ProtocolVersion はプロトコルの版。
type ProtocolVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
}

// Shj はこの shj の版。
type Shj struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Channel string `json:"channel"` // "stable" か "nightly"
}

// Options は Listen に渡すもの。
type Options struct {
	SocketPath string
	Shj        Shj
	Logger     *slog.Logger // nil なら捨てる
	// IdleStop は GUI が何もつながらないままこの時間が過ぎたら止まる設定（[server] idle_stop_days）。0 なら止まらない。
	IdleStop time.Duration
	// ReadIdleStop は、設定ファイルから IdleStop を読み直す。serve は使うたびに呼ぶ（stop.go の idleStop。設定を変えたら、serve を止めずに効く）。
	// 読めない・間違いがある間は ok == false を返す（最後に読めた値を使う）。nil なら読み直さず、IdleStop のまま。
	ReadIdleStop func() (idle time.Duration, ok bool)
	IdleCheck    time.Duration // 止まる時刻を調べる間隔。0 なら 1 分
	// StartDir は新しいワークスペースの最初のターミナルが始まるフォルダ（[server] start_dir、絶対パス）。"" なら ~。
	StartDir string
	// Shell はこのマシンの既定のシェル（[server] shell、絶対パス）。"" なら $SHELL。実行できるファイルかは、使うたびに確かめる（shell.go）。
	Shell string
	// ReadDefaults は、設定ファイルの [server] の start_dir と shell を読み直す（StartDir・Shell と同じ形）。
	// serve は、このマシンの既定を使うたびに呼ぶ（shell.go の machineDefaults。設定を変えた次のターミナルから、serve を止めずに効かせる）。
	// 読めない・間違いがある間は ok == false を返す（serve は最後に読めた値を使う）。nil なら読み直さず、StartDir・Shell のまま。
	ReadDefaults func() (startDir, shell string, ok bool)
	// Apps は、ペインで動かせる App の名前（apps.go）。この kisui の実行ファイルの `kisui app <名前>` が動かすもの。
	Apps []string
	// PaneReachAll は、設定ファイルの [server] pane_reach が "all" か（ペインの中のコマンドが、このマシンの全部のペインに届いてよいか。
	// panereach.go）。serve は使うたびに呼ぶ（設定を変えたら、serve を止めずに効く）。読めない・間違いがある間は false を返す。
	// nil なら、いつも false（自分が作ったペインだけ）。
	PaneReachAll func() bool
	// StatePath はワークスペースの一覧を保存するファイル。"" なら保存も復元もしない。
	StatePath string
	// CwdInterval はシェルの cwd を読む間隔。0 なら 1 秒。
	CwdInterval time.Duration
	Now         func() time.Time // nil なら time.Now。テストで差し替える
	// Terminal は、ターミナルのペインの中のものを動かす側。必ず要る。
	Terminal *apphost.TerminalSpec
	// Backends は、差し込む App の裏の処理（backend.go）。
	Backends []apphost.Spec
	// ProxyCADir はプロキシ（proxy.*）の認証局を置くフォルダ（ProxyCADir()）。"" ならプロキシを動かせない。
	ProxyCADir string
	// ProxyRootCAs は、プロキシが行き先の証明書を確かめる認証局。nil なら OS のもの（テストで差し替える）。
	ProxyRootCAs *x509.CertPool
}

// Server は Unix ソケットで待ち受けるサーバー。
type Server struct {
	opts      Options
	defaults  defaults    // 最後に読めた [server] の start_dir と shell（shell.go）
	idle      idleSetting // 最後に読めた [server] idle_stop_days（stop.go）
	log       *slog.Logger
	ln        *net.UnixListener
	serverID  string
	startedAt time.Time

	mu         sync.Mutex
	sessions   map[*session]struct{}
	closed     bool      // shutdown が始まった。以後の接続は受けずに閉じる
	lastClient time.Time // 最後に GUI がつながっていた時刻。ゼロなら一度も無い
	owner      *session  // いま受けつけている GUI（session.hello を済ませた最新の接続）。無ければ nil
	wg         sync.WaitGroup
	panes      *workspace.Panes
	terms      apphost.Terminals // 差し込まれたターミナル（Options.Terminal）
	ws         *workspace.Manager
	rev        int64                             // サーバー全体の版（mu で守る）
	stopping   bool                              // stop が始まった
	primary    *primaryServer                    // ペインの中のプログラムの頼みを受ける口（Serve で開く）
	updates    windowWaits[panecmd.UpdateResult] // kisui update が GUI の答えを待っている（update.go）
	opens      windowWaits[paneOpenResult]       // kisui pane open が GUI の答えを待っている（paneopen.go）
	relays     windowWaits[paneRelayResult]      // kisui pane の --machine が GUI の答えを待っている（panerelay.go）
	windowRuns windowWaits[windowRunResult]      // Window に頼むコマンド（kisui tab など）が Window の答えを待っている（windowrun.go）
	mics       micTable                          // kisui arecord が Window のマイクの音を待っている（mic.go）
	backends   []*backend                        // 差し込まれた App の裏の処理（backend.go）
	proxy      *proxyscope.Table                 // proxy.* の要求が使うもの（proxy.go）
	apps       *apps.Manager                     // App のペインのプロセス

	// opMu は、状態を変える仕事（GUI の要求・ペインの中のコマンドの頼み・定期の見回り）を読みロックで、
	// 引き継ぎ（handover.go）を書きロックで持つ。引き継ぐ間は、仕事を止めて状態を固める。
	opMu sync.RWMutex
	// 以下は mu で守る。
	ho         *handoverRun // 進んでいる引き継ぎ。無ければ nil
	handedOver bool         // 次の serve に引き継いだ。以後は何もしない
	adopted    *adoption    // 前の serve から引き継いだもの（adopt.go）。Serve で動かし始める
	leaveOnce  sync.Once
}

// ErrRunning はすでに別の kisui serve が動いているときのエラー。
var ErrRunning = errors.New("kisui serve is already running")

// errNoTerminal は、Options.Terminal が無いときのエラー。
var errNoTerminal = errors.New("kisui serve needs Options.Terminal")

// Listen はソケットを作って待ち受ける（0600）。同じ場所で別のサーバーが動いていれば ErrRunning。
// 残っているだけの古いソケットは作り直す。
func Listen(opts Options) (*Server, error) {
	if opts.Terminal == nil {
		return nil, errNoTerminal
	}
	if c, err := net.DialTimeout("unix", opts.SocketPath, time.Second); err == nil {
		c.Close()
		return nil, ErrRunning
	}
	_ = os.Remove(opts.SocketPath)
	ln, err := net.Listen("unix", opts.SocketPath)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(opts.SocketPath, 0o600); err != nil {
		ln.Close()
		return nil, err
	}
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		ln.Close()
		return nil, err
	}
	srv := newServer(opts, ln.(*net.UnixListener))
	srv.serverID = hex.EncodeToString(id)
	srv.startedAt = srv.now()
	return srv, nil
}

func newServer(opts Options, ln *net.UnixListener) *Server {
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	srv := &Server{
		opts:     opts,
		log:      log,
		ln:       ln,
		sessions: map[*session]struct{}{},
		updates: windowWaits[panecmd.UpdateResult]{
			prefix: "u",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		opens: windowWaits[paneOpenResult]{
			prefix: "o",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		relays: windowWaits[paneRelayResult]{
			prefix: "r",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		windowRuns: windowWaits[windowRunResult]{
			prefix: "x",
			mu:     sync.Mutex{},
			next:   0,
			wait:   nil,
		},
		defaults: defaults{
			mu:       sync.Mutex{},
			read:     false,
			startDir: "",
			shell:    "",
		},
		idle:       idleSetting{mu: sync.Mutex{}, read: false, stop: 0},
		serverID:   "",
		startedAt:  time.Time{},
		mu:         sync.Mutex{},
		closed:     false,
		lastClient: time.Time{},
		owner:      nil,
		wg:         sync.WaitGroup{},
		panes:      nil,
		terms:      nil,
		ws:         nil,
		rev:        0,
		stopping:   false,
		primary:    nil,
		mics:       micTable{mu: sync.Mutex{}, next: 0, m: nil},
		backends:   nil,
		proxy:      nil,
		apps:       nil,
		opMu:       sync.RWMutex{},
		ho:         nil,
		handedOver: false,
		adopted:    nil,
		leaveOnce:  sync.Once{},
	}
	srv.panes = workspace.NewPanes()
	srv.terms = opts.Terminal.New(terminalHost{s: srv})
	srv.ws = workspace.New(srv.wsDeps())
	srv.backends = newBackends(srv)
	srv.proxy = proxyscope.New(srv.proxyDeps())
	srv.apps = apps.New(srv.appsDeps())
	return srv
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

// ServerID はこのサーバーの 1 回の起動ごとの番号。引き継いだ serve は、前の serve の番号を受け継ぐ（状態が同じなので）。
func (s *Server) ServerID() string { return s.serverID }

// Serve は ctx が終わるか Close されるまで接続を受ける。終わるとソケットを消す。
// 次の serve に引き継いだら、ソケットもシェルもそのままにして戻る。
func (s *Server) Serve(ctx context.Context) error {
	stop := context.AfterFunc(ctx, func() { s.ln.Close() })
	defer stop()
	s.log.Info("serving", "socket", s.opts.SocketPath, "serverId", s.serverID, "pid", os.Getpid())
	// 版によらないフォルダ（install.PointCurrent）を、この版の kisui と shj に向け直す。引き継いだときは、
	// 前から動いているシェルの shj・pbcopy・pbpaste も、ここから新しい版を起動するようになる。
	if _, err := install.PointCurrent(); err != nil {
		s.log.Warn("current dir", "err", err)
	}
	idleDone := make(chan struct{})
	defer close(idleDone)
	s.mu.Lock()
	ad := s.adopted
	s.mu.Unlock()
	if ad != nil {
		s.startAdopted()
		s.mu.Lock()
		s.adopted = nil
		s.mu.Unlock()
	} else {
		s.ws.Restore()
	}
	go s.watchIdle(idleDone)
	go s.ws.Watch(idleDone)
	if ad == nil {
		s.startPrimary()
	}
	for {
		c, err := s.ln.Accept()
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) && ctx.Err() == nil {
				if !s.waitHandover() {
					continue // 引き継ぎが失敗した。受け直す
				}
				s.leave()
				return nil
			}
			s.shutdown()
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		s.accept(c)
	}
}

// Close は待ち受けをやめ、つながっている接続も閉じる。
func (s *Server) Close() {
	s.ln.Close()
	s.shutdown()
}

func (s *Server) shutdown() {
	// 引き継ぎの最中に止められたら、結果を待つ。引き継いだなら、シェルは次の serve のものなので触らない。
	if s.waitHandover() {
		s.leave()
		return
	}
	_ = os.Remove(s.opts.SocketPath)
	s.mu.Lock()
	s.closed = true
	var open []*session
	for ss := range s.sessions {
		open = append(open, ss)
	}
	s.mu.Unlock()
	for _, ss := range open {
		ss.conn.Close()
	}
	s.proxy.Shutdown()
	s.apps.CloseAll()
	s.stopPrimary()
	s.closePanes()
	s.apps.WaitEnding()
	s.wg.Wait()
}

// isClosed は、serve を止め始めたか。
func (s *Server) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Server) accept(c net.Conn) {
	ss := &session{
		srv:          s,
		conn:         nil,
		mu:           sync.Mutex{},
		hello:        false,
		client:       ClientInfo{Name: "", Version: "", Kind: ""},
		connectedAt:  time.Time{},
		superseded:   false,
		capabilities: nil,
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		c.Close()
		return
	}
	// 接続はロックを持ったまま作る。作った直後に来た要求（server.info など）が、一覧に載る前の
	// セッションを見ないように。
	ss.conn = rpc.NewConnWith(c, rpc.JSON{MaxLine: 0}, ss.handle, rpc.Options{Ordered: orderedLane})
	s.sessions[ss] = struct{}{}
	// Add と Wait の順はこのロックで決まる。
	s.wg.Go(func() {
		<-ss.conn.Done()
		s.mu.Lock()
		delete(s.sessions, ss)
		ownerGone := s.owner == ss
		if ownerGone {
			s.owner = nil
			s.backendsOwnerGone()
		}
		s.lastClient = s.now()
		s.mu.Unlock()
		s.apps.ViewerGone(ss.conn)
		if ownerGone {
			// プロキシで止めている要求（#411）を流す・捨てる相手がいなくなった
			s.proxy.ReleaseHolds()
		}
		// 状態（ワークスペース・ターミナル）はそのまま残す。
		s.log.Info("client gone", "reason", fmt.Sprint(ss.conn.Err()))
		ss.conn.Close() // fd と Handler の終わりを待つ。Done のあとなので詰まらない
	})
	s.mu.Unlock()
	s.log.Info("client connected")
}

// lastClientAt は GUI が最後につながっていた時刻。つながっている間は今。一度も無ければ nil。
func (s *Server) lastClientAt() *time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.sessions) > 0 {
		t := s.now()
		return &t
	}
	if s.lastClient.IsZero() {
		return nil
	}
	t := s.lastClient
	return &t
}

// session は 1 本の接続の状態。
type session struct {
	srv   *Server
	conn  *rpc.Conn
	mu    sync.Mutex
	hello bool

	// 以下は srv.mu で守る。
	client      ClientInfo // session.hello で名乗ったもの
	connectedAt time.Time  // session.hello が通った時刻
	superseded  bool       // 後からつないだ GUI に引き継がれた。以後の要求は not_owner
	// session.hello で知らせた、この Window が受けられること（CapWindowRun など）
	capabilities []string
}

// ClientInfo は GUI が session.hello で名乗る内容。
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Kind    string `json:"kind"`
}

// Peer は引き継ぎの相手（session.hello の supersedes と session.superseded の by）。
type Peer struct {
	Client      ClientInfo `json:"client"`
	ConnectedAt time.Time  `json:"connectedAt"`
}

// HelloParams は session.hello のパラメータ。
type HelloParams struct {
	Protocol ProtocolVersion `json:"protocol"`
	Client   ClientInfo      `json:"client"`
	Encoding []string        `json:"encoding"`
	Resume   *struct {
		ServerID string `json:"serverId"`
		Rev      int64  `json:"rev"`
	} `json:"resume,omitempty"`
	// Capabilities は、この Window が受けられる通知の印（CapWindowRun）。古い Window は送らない。
	// serve は、印の無い Window には、その通知を送らない
	Capabilities []string `json:"capabilities,omitempty"`
}

// HelloResult は session.hello の結果。workspaces は後の Issue で埋まる（今は空）。
type HelloResult struct {
	Protocol     ProtocolVersion   `json:"protocol"`
	Encoding     string            `json:"encoding"`
	Shj          Shj               `json:"shj"`
	ServerID     string            `json:"serverId"`
	StartedAt    time.Time         `json:"startedAt"`
	Supersedes   *Peer             `json:"supersedes,omitempty"`
	Capabilities []string          `json:"capabilities"`
	Workspaces   []*workspace.Info `json:"workspaces"`
	Rev          int64             `json:"rev"`
}

// InfoResult は server.info の結果。idleStopAt は GUI がつながっている間と、止まらない設定（0）のとき null。
type InfoResult struct {
	Shj          Shj        `json:"shj"`
	ServerID     string     `json:"serverId"`
	PID          int        `json:"pid"`
	Uptime       int64      `json:"uptime"` // 秒
	LastClientAt *time.Time `json:"lastClientAt"`
	IdleStopAt   *time.Time `json:"idleStopAt"`
	Workspaces   int        `json:"workspaces"`
	Terminals    int        `json:"terminals"`
}

func (ss *session) handle(ctx context.Context, req *rpc.Message) (any, error) {
	if req.Method == "server.handover" && !req.IsNotification() {
		// 引き継ぎは自分で書きロックを取るので、読みロックの外で受ける。
		if ss.isSuperseded() {
			return nil, errNotOwner()
		}
		if err := ss.needHello(); err != nil {
			return nil, err
		}
		return ss.srv.handoverReq(req)
	}
	if !req.IsNotification() {
		if b := ss.srv.backendOf(req.Method, "."); b != nil {
			// 長くかかるので、読みロックの外で受ける（backendRequest の説明）。
			return ss.backendRequest(ctx, b, req)
		}
	}
	// 引き継ぎの間は待つ。引き継いだあとは何もしていないので、GUI は次の serve に送り直せる。
	ss.srv.opMu.RLock()
	defer ss.srv.opMu.RUnlock()
	if ss.srv.isHandedOver() {
		if req.IsNotification() {
			return nil, nil
		}
		return nil, errHandedOverRPC()
	}
	if req.IsNotification() {
		ss.termNotify(req)
		switch req.Method {
		case "update.result":
			ss.updateNotify(req.Params)
		case "pane.opened":
			ss.paneOpenedNotify(req.Params)
		case "pane.relayed":
			ss.paneRelayedNotify(req.Params)
		case "window.ran":
			ss.windowRanNotify(req.Params)
		case "app.ack", "app.leave":
			ss.appNotify(req)
		case "mic.started":
			ss.micStartedNotify(req.Params)
		case "mic.data":
			ss.micDataNotify(req.Params)
		case "mic.stopped":
			ss.micStoppedNotify(req.Params)
		default:
			ss.backendNotify(req)
		}
		return nil, nil // 知らない通知は無視する
	}
	if ss.isSuperseded() {
		return nil, errNotOwner()
	}
	if res, err, ok := ss.termRequest(req); ok {
		return res, err
	}
	if res, err, ok := ss.workspaceRequest(req); ok {
		return res, err
	}
	if res, err, ok := ss.proxyRequest(req); ok {
		return res, err
	}
	if res, err, ok := ss.appRequest(req); ok {
		return res, err
	}
	switch req.Method {
	case "session.hello":
		return ss.helloReq(req)
	case "pane.run":
		return ss.paneRunReq(req)
	case "extra.close":
		return ss.closeExtraReq(req)
	case "gws.set":
		return ss.gwsSetReq(req)
	case "session.ping":
		return struct{}{}, nil
	case "session.bye":
		// GUI を閉じるだけ。シェルは止めない。接続は GUI が閉じる。
		return struct{}{}, nil
	case "server.shutdown":
		if err := ss.needHello(); err != nil {
			return nil, err
		}
		return ss.srv.shutdownReq(req)
	case "server.info":
		if err := ss.needHello(); err != nil {
			return nil, err
		}
		s := ss.srv
		return InfoResult{
			Shj:          s.opts.Shj,
			ServerID:     s.serverID,
			PID:          os.Getpid(),
			Uptime:       int64(s.now().Sub(s.startedAt) / time.Second),
			LastClientAt: s.lastClientAt(),
			IdleStopAt:   s.idleStopAt(),
			Workspaces:   s.ws.Count(),
			Terminals:    s.panes.Count(),
		}, nil
	}
	return nil, rpc.Errorf(rpc.CodeMethodNotFound, "method not found: %s", req.Method)
}

func invalidParams(err error) *rpc.Error {
	return rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
}

func errNotOwner() *rpc.Error {
	return rpc.Errorf(rpc.CodeNotOwner, "another GUI took over this server")
}

func (ss *session) isSuperseded() bool {
	ss.srv.mu.Lock()
	defer ss.srv.mu.Unlock()
	return ss.superseded
}

func (ss *session) needHello() error {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	if !ss.hello {
		return rpc.Errorf(rpc.CodeInvalidRequest, "session.hello must come first")
	}
	return nil
}

func (ss *session) helloReq(req *rpc.Message) (any, error) {
	var p HelloParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
	}
	if p.Protocol.Major != Protocol.Major {
		e := rpc.Errorf(rpc.CodeIncompatibleProtocol, "incompatible protocol: server speaks major %d, client major %d", Protocol.Major, p.Protocol.Major)
		e.Data, _ = json.Marshal(map[string]any{"protocol": Protocol})
		return nil, e
	}
	// いまは json だけ。encoding を省いたら json とみなす。
	if len(p.Encoding) > 0 && !slices.Contains(p.Encoding, "json") {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "no common encoding: server supports json")
	}
	s := ss.srv
	if !slices.Contains(p.Capabilities, CapBareWorkspace) {
		s.ws.AddMissingTerminals(workspace.AnyBare)
	}
	now := time.Now()
	s.mu.Lock()
	if ss.superseded || s.closed {
		s.mu.Unlock()
		return nil, errNotOwner()
	}
	// 同じ接続からの hello のやり直しは引き継ぎではない。
	prev := s.owner
	if prev == ss {
		prev = nil
	}
	var sup *Peer
	if prev != nil {
		sup = &Peer{Client: prev.client, ConnectedAt: prev.connectedAt}
		prev.superseded = true
		// App が前の持ち主のために覚えたもの（DB のパスワードなど）を、新しい持ち主に使わせない。この接続が要求を出せるように
		// なる（下の ss.hello）より前に忘れさせる。
		s.backendsOwnerGone()
	}
	ss.client, ss.connectedAt = p.Client, now
	ss.capabilities = cleanCapabilities(p.Capabilities)
	s.owner = ss
	s.mu.Unlock()
	ss.mu.Lock()
	ss.hello = true
	ss.mu.Unlock()
	if prev != nil {
		// この要求の Handler の中では閉じられない（自分を待って詰まる）ので別の goroutine で。
		// 前の GUI が出した返事前の要求は、閉じることで返事が届かず捨てられる。
		s.wg.Go(func() {
			_ = prev.conn.Notify("session.superseded", map[string]any{"by": Peer{Client: p.Client, ConnectedAt: now}})
			prev.conn.Close()
		})
	}
	wsl, _ := s.ws.Snapshot()
	ss.srv.log.Info("hello", "client", p.Client.Name, "version", p.Client.Version, "kind", p.Client.Kind)
	return HelloResult{
		Protocol:     Protocol,
		Encoding:     "json",
		Shj:          s.opts.Shj,
		ServerID:     s.serverID,
		StartedAt:    s.startedAt,
		Supersedes:   sup,
		Capabilities: s.capabilities(),
		Workspaces:   wsl,
		Rev:          s.currentRev(),
	}, nil
}

// cleanCapabilities は、Window が session.hello で知らせた capabilities を覚えられる形にする（多すぎる・長すぎるものは捨てる）。
func cleanCapabilities(in []string) []string {
	var out []string
	for _, c := range in {
		if c == "" || len(c) > 64 || len(out) >= 64 {
			continue
		}
		out = append(out, c)
	}
	return out
}

// bumpRev はサーバー全体の版を 1 つ進める。
func (s *Server) bumpRev() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rev++
	return s.rev
}

func (s *Server) currentRev() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rev
}

// orderedLane は、届いた順に 1 件ずつ受ける要求の列（rpc.Options.Ordered）。打ったキーの順を守るため。
//   - term.input と term.cd は、ターミナルごとに別の列。入力を読まないターミナルがあっても、ほかのターミナルは待たない。
//   - app.open と app.send は 1 つの列。app.open の返事の received に、先に届いた app.send を全部数える。どちらも待つ仕事をしない。
func orderedLane(req *rpc.Message) string {
	switch req.Method {
	case "app.open", "app.send":
		return "app"
	case "term.input", "term.cd":
		var p struct {
			TermID string `json:"termId"`
		}
		_ = json.Unmarshal(req.Params, &p) // 読めなければ、受けた所がエラーを返す
		return "term " + p.TermID
	}
	return ""
}
