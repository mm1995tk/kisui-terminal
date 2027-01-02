// Package proxyscope は、プロキシ（proxy.*。#409）で、通す単位（scope）ごとの待ち受け口と記録を持つ。Window が選んだ Pane の
// HTTP・HTTPS の通信を、このマシンで動かすプロキシ（app/core/proxy）に通して記録する。取り決めは docs/design/gui-protocol.md の
// 「プロキシ」。
//
// 通す単位（scope）ごとに、待ち受け口（127.0.0.1 の空いているポート）と記録を 1 つずつ持つ。
//   - ターミナルのペイン：scope は "pane:<ターミナルの id>"。動いているシェルの環境変数は変えられないので、通すペインは、
//     初めから通すものとして作る（term.create の proxy。app/core/server の launchPane が、プロキシと認証局の環境変数を渡す）。
//   - 内蔵ブラウザのページ：scope は Window が決めた名前。Window が、その待ち受け口をプロキシにした webview を作る。
//
// 傍受は、通信の層（layer）ごとに入れる・やめる。今あるのは HTTP（HTTPS を含む）だけ。どの層もやめた scope は、中身を見ず・
// 記録もせずに中継だけをする。
//
// ターミナルのペインの scope は、通すのをやめても待ち受け口を閉じない（中継だけにする）。環境変数を持ったままのプログラムが、
// やめたあとも通信できるように。閉じるのは、ペインを閉じたとき。
//
// kisui serve の状態（app/core/server）は知らない。要るものは Deps で受け取る。
package proxyscope

import (
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
)

// layerHTTP は、傍受する層のうち、HTTP・HTTPS（WebSocket の始まりを含む）。SQL と TCP はまだ無い。
const layerHTTP = "http"

// proxy.start の loopback：別名の指す先が、このマシンのループバックか、ワークスペースのリモートのマシンのループバックか。
const (
	loopbackLocal  = "local"
	loopbackRemote = "remote"
)

// maxScopes は同時に通せる単位の数。
const maxScopes = 64

// Window が決める scope には使えない頭。paneScopePrefix は、ターミナルのペインの scope。wsScopePrefix は、前の版の serve が
// ワークスペースごとに通していた scope（引き継ぎで受け取る。Adopt）。
const (
	paneScopePrefix = "pane:"
	wsScopePrefix   = "ws:"
)

var scopeName = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

type scope struct {
	key    string
	termID string // ターミナルのペインの scope でなければ ""
	wsID   string // 前の版がワークスペースごとに通していた scope でなければ ""
	ln     net.Listener
	px     *proxy.Proxy
	store  *proxy.Store
	ca     *proxy.CA
}

func (sc *scope) port() int {
	if a, ok := sc.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// Info は proxy.list の 1 行と、proxy.start の結果の頭。
type Info struct {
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

func (sc *scope) info() Info {
	info := Info{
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
func (sc *scope) layers() []string {
	if sc.px.Recording() {
		return []string{layerHTTP}
	}
	return []string{}
}

// setLayers は、傍受する層を layers だけにする（知っている層かは checkLayers で確かめておく）。http をやめている間、ターミナルの
// scope は中身を見ずに中継だけをする。内蔵ブラウザのページの scope は、間に入ったまま記録だけをやめる：ページの webview は、
// このプロキシの認証局の証明書だけを受け入れるので、中継だけにすると HTTPS のページを開けなくなる。
func (sc *scope) setLayers(layers []string) {
	on := slices.Contains(layers, layerHTTP)
	sc.px.SetIntercept(on || sc.browser())
	sc.px.SetRecord(on)
}

// browser は、内蔵ブラウザのページの scope か。
func (sc *scope) browser() bool { return sc.termID == "" && sc.wsID == "" }

// checkLayers は、Window の頼んだ層に、この serve の知らないものがあれば断る。
func checkLayers(layers []string) error {
	for _, l := range layers {
		if l != layerHTTP {
			return rpc.Errorf(rpc.CodeInvalidParams, "unknown layer: %q", l)
		}
	}
	return nil
}

// Deps は Table が使うもの。
type Deps struct {
	Log *slog.Logger
	// CADir は認証局を置くフォルダ。"" ならプロキシを動かせない
	CADir string
	// RootCAs は、行き先の証明書を確かめる認証局。nil なら OS のもの
	RootCAs *x509.CertPool
	// Notify は、いまつながっている Window に通知を送る
	Notify func(method string, params any)
}

// Table は scope の表。
type Table struct {
	deps Deps

	mu     sync.Mutex
	ca     *proxy.CA // 初めて使うときに読む（無ければ作る）
	scopes map[string]*scope
	closed bool
}

// New は空の表を作る。
func New(deps Deps) *Table {
	return &Table{
		deps:   deps,
		scopes: map[string]*scope{},
		mu:     sync.Mutex{},
		ca:     nil,
		closed: false,
	}
}

// loadCA は認証局を読む（mu を持って呼ぶ）。
func (t *Table) loadCA() (*proxy.CA, error) {
	if t.ca != nil {
		return t.ca, nil
	}
	dir := t.deps.CADir
	if dir == "" {
		return nil, errors.New("no folder for the certificate authority of the proxy")
	}
	ca, err := proxy.LoadOrCreateCA(dir)
	if err != nil {
		return nil, err
	}
	t.ca = ca
	return ca, nil
}

// newScope は ln で待ち受ける scope を作る（mu を持って呼ぶ）。動かすのは serve。
func (t *Table) newScope(key, termID, wsID string, ln net.Listener, ca *proxy.CA) *scope {
	sc := &scope{
		key:    key,
		termID: termID,
		wsID:   wsID,
		ln:     ln,
		ca:     ca,
		px:     nil,
		store:  nil,
	}
	sc.store = proxy.NewStore(func(sum proxy.Summary) {
		t.deps.Notify("proxy.flow", map[string]any{"scope": key, "flow": sum})
	})
	sc.px = proxy.New(proxy.Options{CA: ca, Store: sc.store, RootCAs: t.deps.RootCAs, Connect: nil, Log: t.deps.Log.With("scope", key)})
	t.scopes[key] = sc
	return sc
}

func (t *Table) serve(sc *scope) {
	go func() {
		if err := sc.px.Serve(sc.ln); err != nil {
			t.deps.Log.Warn("proxy", "scope", sc.key, "err", err)
		}
	}()
}

// start は key の scope を通し始める。もうあれば、記録をやめていたものを記録し直す。termID はターミナルのペインの scope のとき。
func (t *Table) start(key, termID string) (*scope, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, rpc.Errorf(rpc.CodeBusy, "server is shutting down")
	}
	if sc := t.scopes[key]; sc != nil {
		sc.setLayers([]string{layerHTTP})
		return sc, nil
	}
	if len(t.scopes) >= maxScopes {
		return nil, rpc.Errorf(rpc.CodeBusy, "too many proxies are running (%d)", maxScopes)
	}
	ca, err := t.loadCA()
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "proxy: %v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "proxy: %v", err)
	}
	sc := t.newScope(key, termID, "", ln, ca)
	t.serve(sc)
	t.deps.Log.Info("proxy started", "scope", key, "addr", ln.Addr().String())
	return sc, nil
}

// stop は key の scope を通すのをやめる。ターミナルのペインの scope は、待ち受け口を残して中継だけにする。
func (t *Table) stop(key string) bool {
	t.mu.Lock()
	sc := t.scopes[key]
	keep := sc != nil && (sc.termID != "" || sc.wsID != "")
	if sc != nil && !keep {
		delete(t.scopes, key)
	}
	t.mu.Unlock()
	if sc == nil {
		return false
	}
	if keep {
		sc.setLayers(nil)
	} else {
		sc.px.Close()
	}
	t.deps.Log.Info("proxy stopped", "scope", key)
	return true
}

// StartPane は、ターミナルのペイン termID を通し始める。
func (t *Table) StartPane(termID string) error {
	_, err := t.start(paneScopePrefix+termID, termID)
	return err
}

// CloseWorkspace は、閉じたワークスペースの、前の版から引き継いだ scope を待ち受け口ごと閉じる。
func (t *Table) CloseWorkspace(wsID string) { t.closeScope(wsScopePrefix + wsID) }

// ClosePane は、閉じたペインの scope を待ち受け口ごと閉じる。
func (t *Table) ClosePane(termID string) { t.closeScope(paneScopePrefix + termID) }

func (t *Table) closeScope(key string) {
	t.mu.Lock()
	sc := t.scopes[key]
	delete(t.scopes, key)
	t.mu.Unlock()
	if sc != nil {
		sc.px.Close()
	}
}

// Shutdown は全部の待ち受け口を閉じる。
func (t *Table) Shutdown() {
	t.mu.Lock()
	t.closed = true
	all := t.scopes
	t.scopes = map[string]*scope{}
	t.mu.Unlock()
	for _, sc := range all {
		sc.px.Close()
	}
}

// ReleaseHolds は、全部の scope で、要求を止めるのをやめる（止めている要求は、そのまま流れる）。Window がいなくなったときに呼ぶ：
// 流す・捨てるを決める相手がいないまま、ページやコマンドを待たせ続けないように。
func (t *Table) ReleaseHolds() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, sc := range t.scopes {
		sc.px.SetHold(false)
	}
}

func (t *Table) get(key string) *scope {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.scopes[key]
}

// List は、いまある scope の全部を、名前の順に返す。
func (t *Table) List() []Info {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]Info, 0, len(t.scopes))
	for _, sc := range t.scopes {
		out = append(out, sc.info())
	}
	slices.SortFunc(out, func(a, b Info) int { return strings.Compare(a.Scope, b.Scope) })
	return out
}

// PaneEnv は、ターミナル termID のシェルに渡す環境変数。通すものとして作ったターミナルでなければ nil。傍受をやめている間に始め直した
// シェルにも渡す（また傍受し始めたときに、記録に出るように）。
func (t *Table) PaneEnv(termID string) []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	sc := t.scopes[paneScopePrefix+termID]
	if sc == nil || t.ca == nil {
		return nil
	}
	return proxy.Env(fmt.Sprintf("127.0.0.1:%d", sc.port()), t.ca)
}
