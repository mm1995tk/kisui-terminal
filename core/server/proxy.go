package server

// プロキシ（proxy.*。#409）。Window が選んだ Pane の HTTP・HTTPS の通信を、このマシンで動かすプロキシ（proxy パッケージ）に通して
// 記録する。取り決めは docs/design/gui-protocol.md の「プロキシ」。
//
// 通す単位（scope）ごとに、待ち受け口（127.0.0.1 の空いているポート）と記録を 1 つずつ持つ。
//   - ターミナルのペイン：scope は "pane:<ターミナルの id>"。動いているシェルの環境変数は変えられないので、通すペインは、
//     初めから通すものとして作る（term.create の proxy。panestart.go の launchPane が、プロキシと認証局の環境変数を渡す）。
//   - 内蔵ブラウザのページ：scope は Window が決めた名前。Window が、その待ち受け口をプロキシにした webview を作る。
//
// 傍受は、通信の層（layer）ごとに入れる・やめる。今あるのは HTTP（HTTPS を含む）だけ。どの層もやめた scope は、中身を見ず・
// 記録もせずに中継だけをする。
//
// ターミナルのペインの scope は、通すのをやめても待ち受け口を閉じない（中継だけにする）。環境変数を持ったままのプログラムが、
// やめたあとも通信できるように。閉じるのは、ペインを閉じたとき。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/services/proxy"
)

// CapProxy は session.hello の capabilities に入れる、proxy.* を受けられる印。
const CapProxy = "proxy"

// CapProxyResend は capabilities に入れる、proxy.resend（記録した通信の要求を書き換えて送り直す。#410）を受けられる印。
const CapProxyResend = "proxy.resend"

// CapProxyHold は capabilities に入れる、proxy.hold・proxy.release（要求を行き先に送る前に止めて、流す・書き換える・捨てる。#411）を
// 受けられる印。
const CapProxyHold = "proxy.hold"

// CapProxyPane は capabilities に入れる、ターミナルを 1 ペインずつ通せる印（#763）：term.create の proxy・proxy.start の termId・
// proxy.layers。
const CapProxyPane = "proxy.pane"

// layerHTTP は、傍受する層のうち、HTTP・HTTPS（WebSocket の始まりを含む）。SQL と TCP はまだ無い。
const layerHTTP = "http"

// proxy.start の loopback：別名の指す先が、このマシンのループバックか、ワークスペースのリモートのマシンのループバックか。
const (
	loopbackLocal  = "local"
	loopbackRemote = "remote"
)

// maxProxyScopes は同時に通せる単位の数。
const maxProxyScopes = 64

// Window が決める scope には使えない頭。paneScopePrefix は、ターミナルのペインの scope。wsScopePrefix は、前の版の serve が
// ワークスペースごとに通していた scope（引き継ぎで受け取る。adopt）。
const (
	paneScopePrefix = "pane:"
	wsScopePrefix   = "ws:"
)

var proxyScopeName = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

// ProxyCADir はプロキシの認証局を置くフォルダ（kisui の状態を置くフォルダ）。`kisui proxy` も同じものを使う。
func ProxyCADir() (string, error) { return stateDir() }

type proxyScope struct {
	key    string
	termID string // ターミナルのペインの scope でなければ ""
	wsID   string // 前の版がワークスペースごとに通していた scope でなければ ""
	ln     net.Listener
	px     *proxy.Proxy
	store  *proxy.Store
	ca     *proxy.CA
}

func (sc *proxyScope) port() int {
	if a, ok := sc.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// proxyScopeInfo は proxy.list の 1 行と、proxy.start の結果の頭。
type proxyScopeInfo struct {
	Scope  string `json:"scope"`
	TermID string `json:"termId,omitempty"`
	Port   int    `json:"port"`
	// Layers は、傍受している層（"http"）。空なら、中継だけしている。
	Layers []string `json:"layers"`
	// Holding は、要求を行き先に送る前に止めるのを入れているか（#411）。
	Holding bool `json:"holding"`
	// CACert はプロキシの認証局の証明書（PEM）。内蔵ブラウザのタブは、この認証局に連なる証明書だけを受け入れる。
	CACert string `json:"caCert,omitempty"`
	// Loopback は、ループバック（localhost・127.0.0.1 など）の別名の土台の名前（proxy.start の loopback で頼まれたときだけ）。
	Loopback string `json:"loopback,omitempty"`
}

func (sc *proxyScope) info() proxyScopeInfo {
	info := proxyScopeInfo{
		Scope:   sc.key,
		TermID:  sc.termID,
		Port:    sc.port(),
		Layers:  sc.layers(),
		Holding: sc.px.Holding(),
		CACert:  "",
		// 答えを作るのは proxy.start だけ（別名は、頼んだ Window のページだけが使う）
		Loopback: "",
	}
	if sc.ca != nil {
		info.CACert = string(sc.ca.CertPEM())
	}
	return info
}

// layers は、傍受している層。
func (sc *proxyScope) layers() []string {
	if sc.px.Recording() {
		return []string{layerHTTP}
	}
	return []string{}
}

// setLayers は、傍受する層を layers だけにする（知っている層かは checkLayers で確かめておく）。http をやめている間、ターミナルの
// scope は中身を見ずに中継だけをする。内蔵ブラウザのページの scope は、間に入ったまま記録だけをやめる：ページの webview は、
// このプロキシの認証局の証明書だけを受け入れるので、中継だけにすると HTTPS のページを開けなくなる。
func (sc *proxyScope) setLayers(layers []string) {
	on := slices.Contains(layers, layerHTTP)
	sc.px.SetIntercept(on || sc.browser())
	sc.px.SetRecord(on)
}

// browser は、内蔵ブラウザのページの scope か。
func (sc *proxyScope) browser() bool { return sc.termID == "" && sc.wsID == "" }

// checkLayers は、Window の頼んだ層に、この serve の知らないものがあれば断る。
func checkLayers(layers []string) error {
	for _, l := range layers {
		if l != layerHTTP {
			return rpc.Errorf(rpc.CodeInvalidParams, "unknown layer: %q", l)
		}
	}
	return nil
}

type proxyManager struct {
	srv *Server

	mu     sync.Mutex
	ca     *proxy.CA // 初めて使うときに読む（無ければ作る）
	scopes map[string]*proxyScope
	closed bool
}

func newProxyManager(srv *Server) *proxyManager {
	return &proxyManager{
		srv:    srv,
		scopes: map[string]*proxyScope{},
		mu:     sync.Mutex{},
		ca:     nil,
		closed: false,
	}
}

// loadCA は認証局を読む（mu を持って呼ぶ）。
func (m *proxyManager) loadCA() (*proxy.CA, error) {
	if m.ca != nil {
		return m.ca, nil
	}
	dir := m.srv.opts.ProxyCADir
	if dir == "" {
		return nil, errors.New("no folder for the certificate authority of the proxy")
	}
	ca, err := proxy.LoadOrCreateCA(dir)
	if err != nil {
		return nil, err
	}
	m.ca = ca
	return ca, nil
}

// newScope は ln で待ち受ける scope を作る（mu を持って呼ぶ）。動かすのは serve。
func (m *proxyManager) newScope(key, termID, wsID string, ln net.Listener, ca *proxy.CA) *proxyScope {
	sc := &proxyScope{
		key:    key,
		termID: termID,
		wsID:   wsID,
		ln:     ln,
		ca:     ca,
		px:     nil,
		store:  nil,
	}
	sc.store = proxy.NewStore(func(sum proxy.Summary) {
		m.srv.notifyOwner("proxy.flow", map[string]any{"scope": key, "flow": sum})
	})
	sc.px = proxy.New(proxy.Options{CA: ca, Store: sc.store, RootCAs: m.srv.opts.ProxyRootCAs, Log: m.srv.log.With("scope", key)})
	m.scopes[key] = sc
	return sc
}

func (m *proxyManager) serve(sc *proxyScope) {
	go func() {
		if err := sc.px.Serve(sc.ln); err != nil {
			m.srv.log.Warn("proxy", "scope", sc.key, "err", err)
		}
	}()
}

// start は key の scope を通し始める。もうあれば、記録をやめていたものを記録し直す。termID はターミナルのペインの scope のとき。
func (m *proxyManager) start(key, termID string) (*proxyScope, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if sc := m.scopes[key]; sc != nil {
		sc.setLayers([]string{layerHTTP})
		return sc, nil
	}
	if len(m.scopes) >= maxProxyScopes {
		return nil, rpc.Errorf(rpc.CodeBusy, "too many proxies are running (%d)", maxProxyScopes)
	}
	ca, err := m.loadCA()
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "proxy: %v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "proxy: %v", err)
	}
	sc := m.newScope(key, termID, "", ln, ca)
	m.serve(sc)
	m.srv.log.Info("proxy started", "scope", key, "addr", ln.Addr().String())
	return sc, nil
}

// stop は key の scope を通すのをやめる。ターミナルのペインの scope は、待ち受け口を残して中継だけにする。
func (m *proxyManager) stop(key string) bool {
	m.mu.Lock()
	sc := m.scopes[key]
	keep := sc != nil && (sc.termID != "" || sc.wsID != "")
	if sc != nil && !keep {
		delete(m.scopes, key)
	}
	m.mu.Unlock()
	if sc == nil {
		return false
	}
	if keep {
		sc.setLayers(nil)
	} else {
		sc.px.Close()
	}
	m.srv.log.Info("proxy stopped", "scope", key)
	return true
}

// closeWorkspace は、閉じたワークスペースの、前の版から引き継いだ scope を待ち受け口ごと閉じる。
func (m *proxyManager) closeWorkspace(wsID string) { m.closeScope(wsScopePrefix + wsID) }

// closeTerm は、閉じたペインの scope を待ち受け口ごと閉じる。
func (m *proxyManager) closeTerm(termID string) { m.closeScope(paneScopePrefix + termID) }

func (m *proxyManager) closeScope(key string) {
	m.mu.Lock()
	sc := m.scopes[key]
	delete(m.scopes, key)
	m.mu.Unlock()
	if sc != nil {
		sc.px.Close()
	}
}

// shutdown は全部の待ち受け口を閉じる。
func (m *proxyManager) shutdown() {
	m.mu.Lock()
	m.closed = true
	all := m.scopes
	m.scopes = map[string]*proxyScope{}
	m.mu.Unlock()
	for _, sc := range all {
		sc.px.Close()
	}
}

// releaseHolds は、全部の scope で、要求を止めるのをやめる（止めている要求は、そのまま流れる）。Window がいなくなったときに呼ぶ：
// 流す・捨てるを決める相手がいないまま、ページやコマンドを待たせ続けないように。
func (m *proxyManager) releaseHolds() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, sc := range m.scopes {
		sc.px.SetHold(false)
	}
}

func (m *proxyManager) get(key string) *proxyScope {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.scopes[key]
}

func (m *proxyManager) list() []proxyScopeInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]proxyScopeInfo, 0, len(m.scopes))
	for _, sc := range m.scopes {
		out = append(out, sc.info())
	}
	slices.SortFunc(out, func(a, b proxyScopeInfo) int { return strings.Compare(a.Scope, b.Scope) })
	return out
}

// envFor は、ターミナル termID のシェルに渡す環境変数。通すものとして作ったターミナルでなければ nil。傍受をやめている間に始め直した
// シェルにも渡す（また傍受し始めたときに、記録に出るように）。
func (m *proxyManager) envFor(termID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	sc := m.scopes[paneScopePrefix+termID]
	if sc == nil || m.ca == nil {
		return nil
	}
	return proxy.Env(fmt.Sprintf("127.0.0.1:%d", sc.port()), m.ca)
}

// proxyRequest は proxy.* のうち返事のあるもの。扱わないメソッドは handled == false。
func (ss *session) proxyRequest(req *rpc.Message) (res any, err error, handled bool) {
	if !strings.HasPrefix(req.Method, "proxy.") {
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	m := ss.srv.proxy
	var p struct {
		Scope  string `json:"scope"`
		TermID string `json:"termId"`
		ID     int64  `json:"id"`
		// proxy.start の、内蔵ブラウザのページの scope だけ："local" か "remote"
		Loopback string `json:"loopback"`
		// proxy.layers
		Layers []string `json:"layers"`
		// proxy.relay
		Port  int `json:"port"`
		Local int `json:"local"`
		// proxy.resend（#410）
		From      int64       `json:"from"`
		Method    string      `json:"method"`
		URL       string      `json:"url"`
		Headers   [][2]string `json:"headers"`
		Body      *string     `json:"body"`
		ConnectTo string      `json:"connectTo"`
		// proxy.hold・proxy.release（#411）
		On     bool   `json:"on"`
		Action string `json:"action"`
	}
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
		}
	}
	noScope := func() error { return rpc.Errorf(rpc.CodeNotFound, "no such proxy: %s", p.Scope) }
	switch req.Method {
	case "proxy.list":
		return map[string]any{"scopes": m.list()}, nil, true
	case "proxy.start":
		var sc *proxyScope
		loopback := ""
		if p.TermID != "" {
			// 通せるのは、通すものとして作ったペインだけ（ほかのペインのシェルは、待ち受け口を知らない）。やめていたら、また記録する
			if sc = m.get(paneScopePrefix + p.TermID); sc == nil {
				return nil, rpc.Errorf(rpc.CodeNotFound, "the terminal was not created with a proxy: %s", p.TermID), true
			}
			sc.setLayers([]string{layerHTTP})
		} else {
			key := p.Scope
			if !proxyScopeName.MatchString(key) || strings.HasPrefix(key, wsScopePrefix) || strings.HasPrefix(key, paneScopePrefix) {
				return nil, rpc.Errorf(rpc.CodeInvalidParams, "scope or termId is required"), true
			}
			if !slices.Contains([]string{"", loopbackLocal, loopbackRemote}, p.Loopback) {
				return nil, rpc.Errorf(rpc.CodeInvalidParams, "loopback must be %s or %s", loopbackLocal, loopbackRemote), true
			}
			var err error
			if sc, err = m.start(key, ""); err != nil {
				return nil, err, true
			}
			if p.Loopback != "" {
				loopback = sc.px.EnableLoopback(p.Loopback == loopbackRemote)
			}
		}
		info := sc.info()
		info.Loopback = loopback
		return struct {
			proxyScopeInfo
			Flows []proxy.Summary `json:"flows"`
		}{info, sc.store.Summaries()}, nil, true
	case "proxy.relay":
		if p.Port < 1 || p.Port > 65535 || p.Local < 1 || p.Local > 65535 {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "port and local must be port numbers"), true
		}
		sc := m.get(p.Scope)
		if sc == nil || !sc.px.RelayLoopback(p.Port, p.Local) {
			return nil, noScope(), true
		}
		return struct{}{}, nil, true
	case "proxy.stop":
		if !m.stop(p.Scope) {
			return nil, noScope(), true
		}
		return struct{}{}, nil, true
	case "proxy.layers":
		sc := m.get(p.Scope)
		if sc == nil {
			return nil, noScope(), true
		}
		if err := checkLayers(p.Layers); err != nil {
			return nil, err, true
		}
		sc.setLayers(p.Layers)
		ss.srv.log.Info("proxy layers", "scope", p.Scope, "layers", p.Layers)
		return map[string]any{"layers": sc.layers(), "holding": sc.px.Holding()}, nil, true
	case "proxy.flows":
		sc := m.get(p.Scope)
		if sc == nil {
			return nil, noScope(), true
		}
		return map[string]any{"flows": sc.store.Summaries()}, nil, true
	case "proxy.detail":
		sc := m.get(p.Scope)
		if sc == nil {
			return nil, noScope(), true
		}
		d, ok := sc.store.Detail(p.ID)
		if !ok {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no such flow: %d", p.ID), true
		}
		return d, nil, true
	case "proxy.resend":
		sc := m.get(p.Scope)
		if sc == nil {
			return nil, noScope(), true
		}
		r := proxy.Resend{
			From:      p.From,
			Method:    p.Method,
			URL:       p.URL,
			Header:    p.Headers,
			ConnectTo: p.ConnectTo,
			Body:      nil,
		}
		if p.Body != nil {
			b := []byte(*p.Body)
			r.Body = &b
		}
		sum, err := sc.px.Resend(r)
		if err != nil {
			return nil, resendError(err, p.From), true
		}
		return map[string]any{"flow": sum}, nil, true
	case "proxy.hold":
		sc := m.get(p.Scope)
		// 中継だけしている scope は、通していないのと同じに扱う
		if sc == nil || !sc.px.Recording() {
			return nil, noScope(), true
		}
		sc.px.SetHold(p.On)
		ss.srv.log.Info("proxy hold", "scope", p.Scope, "on", p.On)
		return map[string]any{"holding": sc.px.Holding()}, nil, true
	case "proxy.release":
		sc := m.get(p.Scope)
		if sc == nil {
			return nil, noScope(), true
		}
		r := proxy.Release{ID: p.ID, Drop: false, Edit: nil}
		switch p.Action {
		case "forward":
		case "drop":
			r.Drop = true
		case "edit":
			e := proxy.Resend{
				Method:    p.Method,
				URL:       p.URL,
				Header:    p.Headers,
				ConnectTo: p.ConnectTo,
				From:      0,
				Body:      nil,
			}
			if p.Body != nil {
				b := []byte(*p.Body)
				e.Body = &b
			}
			r.Edit = &e
		default:
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "action must be forward, edit or drop"), true
		}
		if err := sc.px.Release(r); err != nil {
			return nil, releaseError(err, p.ID), true
		}
		return struct{}{}, nil, true
	}
	return nil, rpc.Errorf(rpc.CodeMethodNotFound, "method not found: %s", req.Method), true
}

// ---- 引き継ぎ（handover.go）----
// 待ち受け口は fd ごと次の serve に渡す（環境変数にポートを持つペインが、引き継いだあとも通信できるように）。
// 記録と、通している最中の接続は渡さない（古い serve が終わると切れる）。要求を止めるのを入れていたこと（#411）も渡さない
// （止めていた要求は接続ごと切れる。次の serve は、止めない所から始まる）。

// handoverProxy は引き継ぐ scope 1 つ。
type handoverProxy struct {
	Scope string `json:"scope"`
	Term  string `json:"term,omitempty"`
	// Workspace は、ワークスペースごとに通していた版の serve が渡すもの。待ち受け口を知っているペインが残っているので、
	// ワークスペースを閉じるまで、中継だけを続ける
	Workspace string `json:"workspace,omitempty"`
	Recording bool   `json:"recording"`
	FD        int    `json:"fd"`
}

// pause は何もしない。通している最中の接続は渡さないので、止めずに古い serve の側で切れる。
func (m *proxyManager) pause(*undoList) error { return nil }

func (m *proxyManager) collect(st *handoverState, fds *fdList, _ []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, sc := range m.scopes {
		tl, ok := sc.ln.(*net.TCPListener)
		if !ok {
			continue
		}
		fd, err := fds.add(tl)
		if err != nil {
			return fmt.Errorf("proxy %s: %w", sc.key, err)
		}
		st.Proxy = append(st.Proxy, handoverProxy{Scope: sc.key, Term: sc.termID, Workspace: sc.wsID, Recording: sc.px.Recording(), FD: fd})
	}
	slices.SortFunc(st.Proxy, func(a, b handoverProxy) int { return strings.Compare(a.Scope, b.Scope) })
	return nil
}

// adopt は受け取った待ち受け口で scope を作り直す。動かし始めるのは resume。
// 認証局が読めないときは、プロキシだけをあきらめる（ターミナルの引き継ぎは止めない）。
func (m *proxyManager) adopt(st *handoverState, ft *fdTable) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, hp := range st.Proxy {
		f, err := ft.take(hp.FD, "proxy")
		if err != nil {
			m.srv.log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			continue
		}
		ln, err := net.FileListener(f)
		f.Close()
		if err != nil {
			m.srv.log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			continue
		}
		ca, err := m.loadCA()
		if err != nil {
			m.srv.log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			ln.Close()
			continue
		}
		sc := m.newScope(hp.Scope, hp.Term, hp.Workspace, ln, ca)
		if hp.Recording && hp.Workspace == "" {
			sc.setLayers([]string{layerHTTP})
		} else {
			sc.setLayers(nil)
		}
	}
	return nil
}

// resume は引き継いだ scope の待ち受けを始める。
func (m *proxyManager) resume() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, sc := range m.scopes {
		m.serve(sc)
	}
}

// release は、待ち受け口のこちらの分を閉じる。次の serve に渡したものは、あちらの fd で動き続ける。
func (m *proxyManager) release() { m.shutdown() }

// releaseError は proxy.release の断り方。
func releaseError(err error, id int64) error {
	var bad *proxy.InvalidRequestError
	switch {
	case errors.Is(err, proxy.ErrNotHeld):
		return rpc.Errorf(rpc.CodeNotFound, "the request is not held: %d", id)
	case errors.As(err, &bad):
		return rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	return rpc.Errorf(rpc.CodeInternalError, "%v", err)
}

// resendError は proxy.resend の断り方。
func resendError(err error, from int64) error {
	var bad *proxy.InvalidRequestError
	switch {
	case errors.Is(err, proxy.ErrNoFlow):
		return rpc.Errorf(rpc.CodeNotFound, "no such flow: %d", from)
	case errors.Is(err, proxy.ErrBusy):
		return rpc.Errorf(rpc.CodeBusy, "%v", err)
	case errors.Is(err, proxy.ErrBodyCut), errors.As(err, &bad):
		return rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	return rpc.Errorf(rpc.CodeInternalError, "%v", err)
}
