package server

// 欄の中のコマンド（kisui open など）の頼み。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// kisui serve は、始めるどのターミナルにも、serve-primary.rpc の場所・ターミナルの id・そのターミナルだけの秘密を
// 環境変数で渡す（panecmd）。コマンドは serve-primary.rpc に 1 行の panecmd.Request を送り、1 行の panecmd.Reply を受ける。
// ほかの行（primary.go）とは、cmd があるかで分ける。ソケットは 0700 のディレクトリの中なので、ほかのユーザーは
// つなげない。同じユーザーでも、欄の外で始まったプロセスは秘密を知らないので断られる。

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/handover"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// newPaneToken はターミナルの秘密（128 ビットの乱数を 16 進で）。
func newPaneToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// paneDirs は、ペインに渡す kisui と shj の場所。
type paneDirs struct {
	kisuiDir string // PATH に足す kisui のフォルダ。空なら足さない
	shjDir   string // シェルの PATH に足す shj のフォルダ（apphost.PaneTools）。空なら足さない
	kisuiExe string // シェルの道具（pbcopy など）が呼ぶ kisui（apphost.PaneTools）。空なら渡さない
}

func (d paneDirs) tools() apphost.PaneTools {
	return apphost.PaneTools{ShjDir: d.shjDir, KisuiExe: d.kisuiExe}
}

// lookupPaneDirs は、ペインに渡す kisui と shj の場所を決める（版によらないフォルダを向け直す）。
// 版によらないフォルダ（current.go）を使えるなら、どれもそのフォルダ（版を上げたあとも今の版を起動する）。
// 使えないとき（ほかのユーザーが書き換えられる場所にあるなど）は、版ごとのフォルダ。
// 実行ファイルの名前が kisui でないとき（go test など）は、kisui のフォルダと実行ファイルは空。
func lookupPaneDirs() paneDirs {
	if cur, err := pointCurrent(); err == nil && cur != "" {
		return paneDirs{kisuiDir: cur, shjDir: cur, kisuiExe: filepath.Join(cur, currentLinkKisui)}
	}
	d := paneDirs{shjDir: bundledShjDir(), kisuiDir: "", kisuiExe: ""}
	if exe := kisuiExecutable(); exe != "" {
		d.kisuiDir, d.kisuiExe = filepath.Dir(exe), exe
	}
	return d
}

// withKisuiPath は、kisui のフォルダ（d.kisuiDir）を env の PATH の先頭に足す。欄の中で kisui open を打てるように
// （Nix のように kisui が PATH に無い配り方でも）。
func withKisuiPath(env []string, d paneDirs) []string {
	if d.kisuiDir == "" {
		return env
	}
	return apphost.PrependPath(env, d.kisuiDir)
}

// kisuiExecutable は、この kisui の実行ファイル（シンボリックリンクはたどる）。名前が kisui でないとき（go test など）は空。
func kisuiExecutable() string {
	exe, err := executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if filepath.Base(exe) != "kisui" {
		return ""
	}
	return exe
}

// paneCmdConn は panecmd.Request 1 つを受けて、panecmd.Reply を返す。
func (s *Server) paneCmdConn(c net.Conn, line []byte) {
	var rq panecmd.Request
	if err := json.Unmarshal(line, &rq); err != nil {
		replyPaneCmd(c, panecmd.Reply{
			Error:  err.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	if rq.Cmd == "mic" && !rq.Probe && rq.Machine == "" { // 録るあいだ音を書き続ける（mic.go）
		s.micConn(c, rq)
		return
	}
	s.opMu.RLock() // 引き継ぎ（handover.go）の間は待つ
	if s.isHandedOver() {
		s.opMu.RUnlock()
		replyPaneCmd(c, panecmd.Reply{
			Error:  errHandedOver.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	r, err := s.paneCmd(rq)
	if l, ok := errors.AsType[*paneCmdLater](err); ok {
		// kisui update・kisui pane open・kisui tab は GUI の答えを待ち、App のコマンド（kisui db など）は DB につなぐことなどがある。どちらも長くかかることがあるので、
		// その間は読みロックを手放す（引き継ぎの書きロックが待っていても詰まらないように。GUI の答え update.result・
		// pane.opened も読みロックを取る）
		s.opMu.RUnlock()
		ctx, stop := untilClosed(c)
		r, err = l.run(ctx)
		stop()
	} else {
		s.opMu.RUnlock()
	}
	if err != nil {
		r = panecmd.Reply{
			Error:  err.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}
		if errors.Is(err, errNotAPane) {
			r.Code = panecmd.CodeNotInPane
		}
		if e, ok := errors.AsType[*paneCmdError](err); ok {
			r.Code = e.code
		}
		if e, ok := errors.AsType[*apphost.CommandError](err); ok {
			r.Code = e.Code
		}
	}
	replyPaneCmd(c, r)
}

// untilClosed は、頼んだコマンドが接続 c を切ると終わる ctx を返す（コマンドが止められたら、その頼みのために
// 動かしている SQL や、GUI で待たせている問いをやめるため）。コマンドは頼みを 1 行送ったあとは何も送らないので、
// 読めたものは捨て、読めなくなったら切れたとみなす。stop は見張りをやめる（返事を書く前に呼ぶ）。
func untilClosed(c net.Conn) (ctx context.Context, stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	// 名乗りの 1 行を待つための期限（primaryConn）を外す。残すと、5 秒で「切れた」ことになってしまう
	_ = c.SetReadDeadline(time.Time{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 256)
		for {
			if _, err := c.Read(buf); err != nil {
				cancel()
				return
			}
		}
	}()
	return ctx, func() {
		// 読みを起こして見張りを終わらせる。書き（返事）の期限は変えない
		_ = c.SetReadDeadline(handover.PastDeadline)
		<-done
		cancel()
	}
}

// paneCmdError は、コマンドが見分ける断り（panecmd.Reply.Code）の付いた間違い。
type paneCmdError struct {
	code string // panecmd.CodeDenied など
	msg  string
}

func (e *paneCmdError) Error() string { return e.msg }

func replyPaneCmd(c net.Conn, r panecmd.Reply) {
	r.OK = r.Error == ""
	b, _ := json.Marshal(r)
	_, _ = c.Write(append(b, '\n'))
}

// errNotAPane は、頼んだのがこの serve のターミナルの中でない（id か秘密が合わない）とき。
var errNotAPane = errors.New("not in a pane of this kisui-terminal")

// ペインの中のものができない頼み（apphost.Program の Screen・Input が nil）。
var (
	errNoScreen = errors.New("this pane has no text to read")
	errNoInput  = errors.New("this pane does not take text or keys")
)

// callingPane は、頼み rq の id と秘密が合う、生きているこの serve のターミナルのペイン。無ければ errNotAPane。
func (s *Server) callingPane(rq panecmd.Request) (*pane, error) {
	p, err := s.panes.get(rq.Pane)
	if err != nil {
		return nil, errNotAPane
	}
	if p.token == "" || subtle.ConstantTimeCompare([]byte(p.token), []byte(rq.Token)) != 1 || !p.prog.State().Alive || p.wsID == "" {
		return nil, errNotAPane
	}
	return p, nil
}

// paneCmd は rq を行う。rq の id と秘密が、生きているこの serve のターミナルのものでなければ断る。
func (s *Server) paneCmd(rq panecmd.Request) (panecmd.Reply, error) {
	p, err := s.callingPane(rq)
	if err != nil {
		return panecmd.Reply{}, err
	}
	wsID := p.wsID
	if rq.Machine != "" { // 別のマシンのペイン（--machine）は、手元の GUI に中継させる（panerelay.go）
		return s.paneRelayStart(p, rq)
	}
	if b := s.backendOf(rq.Cmd, "-"); b != nil { // kisui db など（backend.go）
		return b.backendCmd(rq)
	}
	if r, err, ok := s.paneOther(rq, paneOrigin{Pane: p.id, Server: ""}, p.id); ok {
		return r, err
	}
	switch rq.Cmd {
	case "open", "open-app":
		if rq.Cmd == "open" && panecmd.HasScheme(rq.Target) { // URL は欄にせず、GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる
			id, err := s.ws.openURL(wsID, rq.Target)
			return panecmd.Reply{
				ID:     id,
				OK:     false,
				Error:  "",
				Code:   "",
				Update: nil,
				Panes:  nil,
				Text:   "",
				DB:     nil,
				Result: nil,
			}, err
		}
		target := s.paneTarget
		if rq.Cmd == "open-app" {
			target = func(path string) (extraPane, error) { return s.appTarget(rq.Name, path, envPath(rq.Env)) }
		}
		e, err := target(rq.Target)
		if err != nil {
			return panecmd.Reply{}, err
		}
		e.Ancestors = s.childAncestors(p)
		id, err := s.ws.addExtra(wsID, e)
		return panecmd.Reply{
			ID:     id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err
	case "open-tab":
		return s.paneOpenStart(p, rq)
	case "split":
		// 作ったペインには、打ったペインの系譜を持たせる（打ったペインから届くように。panereach.go）
		var ancestors []paneOrigin
		if from, err := s.panes.get(rq.Pane); err == nil {
			ancestors = s.childAncestors(from)
		}
		id, err := s.ws.splitFrom(wsID, rq, ancestors)
		return panecmd.Reply{
			ID:     id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err
	case "update":
		return s.updateStart()
	case "mic": // Probe（Probe でないものは paneCmdConn が micConn に渡す）
		return s.micProbe()
	case "window":
		return s.windowRunStart(p, wsID, rq)
	case "title":
		name, err := cleanPaneName(rq.Title)
		if err != nil {
			return panecmd.Reply{}, err
		}
		if err := s.panes.setName(p, name); err != nil {
			return panecmd.Reply{}, err
		}
		s.ws.recompute() // workspace.changed で GUI に届く
		return panecmd.Reply{
			ID:     p.id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil
	}
	return panecmd.Reply{}, fmt.Errorf("unknown command: %q", rq.Cmd)
}

// paneOther は、名前か id で指したこのマシンのペインへの頼み（read・list・send・keys・close）を行う。
// ほかのマシンから GUI が中継した頼み（pane.run）にも使う。caller は頼んだペイン（中継なら、別のマシンのペイン）で、
// 届くのは caller と、caller が作ったペインの先だけ（panereach.go）。self は list の Self に印を付けるペイン（中継なら空）。
// ほかの頼みなら ok は false。
func (s *Server) paneOther(rq panecmd.Request, caller paneOrigin, self string) (r panecmd.Reply, err error, ok bool) {
	switch rq.Cmd {
	case "list":
		return panecmd.Reply{
			Panes:  s.paneList(caller, self),
			OK:     false,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil, true
	case "read", "send", "keys", "close":
	default:
		return panecmd.Reply{
			OK:     false,
			Error:  "",
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, nil, false
	}
	// 相手を先に引いて、届いてよいかを確かめる。あとは、そのペインに頼む
	p, err := s.reachable(caller, rq.To)
	if err != nil {
		return panecmd.Reply{}, err, true
	}
	switch rq.Cmd {
	case "read":
		if p.prog.Screen == nil {
			return panecmd.Reply{}, errNoScreen, true
		}
		text, err := p.prog.Screen.Read(rq.Lines)
		return panecmd.Reply{
			ID:     p.id,
			Text:   text,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			DB:     nil,
			Result: nil,
		}, err, true
	case "send":
		if p.prog.Input == nil {
			return panecmd.Reply{}, errNoInput, true
		}
		err := p.prog.Input.Text(rq.Text)
		return panecmd.Reply{
			ID:     p.id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err, true
	case "keys":
		if p.prog.Input == nil {
			return panecmd.Reply{}, errNoInput, true
		}
		err := p.prog.Input.Keys(rq.Keys)
		return panecmd.Reply{
			ID:     p.id,
			OK:     false,
			Error:  "",
			Code:   "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}, err, true
	}
	err = s.ws.closePane(p)
	return panecmd.Reply{
		ID:     p.id,
		OK:     false,
		Error:  "",
		Code:   "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		DB:     nil,
		Result: nil,
	}, err, true
}

// maxPaneName は欄の名前の長さの上限（文字数）。
const maxPaneName = 100

// 名前を断る理由。cleanPaneName が返す（errors.Is で見分けられる）。
var (
	errNameTooLong = errors.New("the name is too long")
	errNameControl = errors.New("the name has a control character")
)

// cleanPaneName は kisui pane title の名前を確かめる。前後の空白は落とす。空なら名前を外す。
// 改行などの制御文字と、長すぎる名前は断る。
func cleanPaneName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxPaneName {
		return "", fmt.Errorf("%w (at most %d characters)", errNameTooLong, maxPaneName)
	}
	if strings.ContainsFunc(s, unicode.IsControl) {
		return "", errNameControl
	}
	return s, nil
}

// splitFrom は kisui pane split。rq.Pane の欄を rq.Dir に分け、新しい欄でシェルか rq.Argv を動かす。
// 分け方と最小の大きさの決まりは GUI で分けるときと同じ（planSplit）。フォルダは rq.Cwd（フォルダでなければ、打った欄の cwd）。
// rq.Name があれば、新しい欄にその名前を付ける（kisui pane title と同じ決まり。重なれば欄を作らずに断る）。
// ancestors は、新しい欄に持たせる系譜（打った欄から届くように。panereach.go）。
func (w *wsManager) splitFrom(wsID string, rq panecmd.Request, ancestors []paneOrigin) (string, error) {
	if !validSplitDir(rq.Dir) {
		return "", fmt.Errorf("%w: %q", errBadDir, rq.Dir)
	}
	env, err := validCommand(rq.Argv, rq.Env)
	if err != nil {
		return "", err
	}
	dir := ""
	if fi, err := os.Stat(rq.Cwd); rq.Cwd != "" && err == nil && fi.IsDir() {
		dir = rq.Cwd
	} else {
		var ok bool
		if dir, ok = w.paneDir(wsID, rq.Pane); !ok {
			return "", fmt.Errorf("%w: %s", errNoWorkspace, wsID)
		}
	}
	name, err := cleanPaneName(rq.Name)
	if err != nil {
		return "", err
	}
	if err := w.window.needWindow(); err != nil {
		return "", err
	}
	// 名前が重ならないことを確かめてから、その名前で作るまでの間、ほかのペインに名前を取らせない（nameMu は recomputeMu より先に取る）
	panes := w.panes
	panes.nameMu.Lock()
	defer panes.nameMu.Unlock()
	if err := panes.checkNameLocked(name, ""); err != nil {
		return "", err
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	place, err := w.planSplit(wsID, rq.Pane, rq.Dir)
	if err != nil {
		return "", err
	}
	p, err := w.startPane(paneStart{
		id:         "",
		cols:       startCols,
		rows:       startRows,
		dir:        dir,
		env:        env,
		wsID:       wsID,
		argv:       rq.Argv,
		name:       name,
		ancestors:  ancestors,
		shell:      "",
		keepOnExit: false,
		proxy:      false,
	})
	if err != nil {
		return "", err
	}
	w.placePane(wsID, p.id, place)
	w.recomputeLocked() // workspace.changed が先に届くので、GUI は欄を知っている
	w.window.notifyOwner("pane.show", map[string]any{"workspaceId": wsID, "termId": p.id})
	return p.id, nil
}

// validCommand は、新しいペインで動かすコマンド argv（空ならシェル。最初の語は絶対パス）と環境変数 env（"NAME=value"）を
// 確かめ、env を返す（kisui pane split・kisui pane open）。
func validCommand(argv, env []string) ([]string, error) {
	e, err := validEnv(env)
	if err != nil {
		return nil, err
	}
	if len(argv) > 0 && !filepath.IsAbs(argv[0]) {
		return nil, fmt.Errorf("not an absolute path: %s", argv[0])
	}
	for _, a := range argv {
		if strings.ContainsRune(a, 0) {
			return nil, errors.New("the command has a NUL character")
		}
	}
	return e, nil
}

// validEnv は欄に渡す環境変数（"NAME=value"）を確かめる。名前が空・"=" が無い・NUL を含むものがあれば断る。
func validEnv(kvs []string) ([]string, error) {
	var env []string
	for _, kv := range kvs {
		k, _, ok := strings.Cut(kv, "=")
		if !ok || k == "" || strings.ContainsRune(kv, 0) {
			return nil, fmt.Errorf("invalid env: %q", kv)
		}
		env = append(env, kv)
	}
	return env, nil
}
