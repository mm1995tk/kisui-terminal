package server

// ペインの中で動く TUI の shj を知る。設計は docs/design/gui-protocol.md の「ペインの shj」。
//
// kisui serve は、どのターミナルのシェルにも環境変数 SHIJIMI_GUI_PRIMARY（値はそのターミナルの id）を渡す。
// TUI の shj はそれを見つけたら、serve-primary.rpc（serve.rpc と同じ場所・同じ権限）に 1 行の JSON
// （ctl.PrimaryHello）を送って名乗り、つなぎっぱなしにする。つながっている間がその shj の生きている間で、
// 切れたら（shj が終わったら）その連携が消える。
//
// 連携はペインごとに持つ（#551）。どのペインの shj でも
// 名乗れ、1 つのワークスペースで 2 つ以上の shj が同時に連携してよい。1 つのペインで名乗れるのは最初の 1 つだけ。
// Window のサイドバー（File tree・CHANGES）と、ツリーから開くファイル（shj.open）・CHANGES の操作（shj.diff・shj.changesKey）は、
// サイドバーが相手にする shj（facing。Workspace の primaryShj で届く。ふだんはフォーカスしているペインの shj。#578）を相手にする。

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// paneShj はペイン（ターミナル）の中で動いていて、名乗りが通った shj。サイドバーが相手にする shj（wsInfo.Shj）が、
// GUI へ workspace の primaryShj で届く（項目の名前は、shj との約束 docs/protocol.md の名前に合わせたもの）。
type paneShj struct {
	// Pane はその shj が動いているペイン（ターミナルの id）。
	Pane string `json:"pane"`
	// Socket はその shj の制御用ソケット（core/ctl）の場所。
	Socket string `json:"socket"`
	PID    int    `json:"pid"`
	// File はその shj が今出しているファイル（絶対パス）。テキストか画像を出していなければ空。
	File string `json:"file,omitempty"`
	// Diff は shj が差分モードのときの変更の一覧（CHANGES）。差分モードでなければ nil。
	// 入れ替えるだけで中身は書き換えない（recompute が写しを渡すため）。
	Diff *ctl.PrimaryDiff `json:"diff,omitempty"`
	// Git は shj が知らせた git status（ファイルツリーの印。gitFromShj）。Window には送らない。入れ替えるだけで中身は書き換えない
	Git *ctl.PrimaryGit `json:"-"`
	// Root は shj が開いたフォルダ（ctl.PrimaryHello.Root。絶対パス）。サイドバーのフォルダはシェルの cwd でなくこれから求める
	// （ペインで `shj coneko-term` と打てば、File tree の根も coneko-term になる）。古い shj は送らないので空
	Root    string      `json:"-"`
	wsID    string      // 名乗ったときのワークスペース（ワークスペースが先に消えても分かる）
	askedAt time.Time   // サイドバーから最後に頼んだ（shj.open・shj.diff・shj.changesKey）時刻。w.mu で守る（faces）
	panes   []string    // この shj が作った欄（ターミナルの id）。w.mu で守る。shj が終わると閉じる
	extras  []extraPane // この shj が開かせた、ターミナルでない欄（動画）。w.mu で守る。shj が終わると消える
}

type primaryServer struct {
	ln   *net.UnixListener
	path string

	mu    sync.Mutex
	links map[net.Conn]*primaryLink
	wg    sync.WaitGroup
}

// primaryLink は serve-primary.rpc の 1 本の接続。名乗った shj の接続は、引き継ぎ（handover.go）で
// 次の serve に渡すため、行の途中で読みを止められるようにしてある。
type primaryLink struct {
	conn     net.Conn
	r        *bufio.Reader
	partial  []byte // 読みかけの行
	skipping bool   // 上限を超えた行の残りを読み捨てている

	mu    sync.Mutex
	claim *paneShj // 名乗りが通った shj。名乗る前は nil
	ended bool     // 読みが終わった（shj が切った）。mu の中で pause.end を呼ぶ
	pause pauser   // 引き継ぎで読みを止める
}

// maxPrimaryLine は serve-primary.rpc の 1 行の上限。
const maxPrimaryLine = 4 << 20

// maxDiffFiles は差分モードの一覧で受けるファイルの数の上限。これより先は捨てる。
const maxDiffFiles = 5000

var errPrimaryLineTooLong = errors.New("line too long")

func newPrimaryLink(c net.Conn, pending []byte) *primaryLink {
	var r io.Reader = c
	if len(pending) > 0 {
		r = io.MultiReader(bytes.NewReader(pending), c)
	}
	return &primaryLink{
		conn:     c,
		r:        bufio.NewReaderSize(r, 4<<10),
		partial:  nil,
		skipping: false,
		mu:       sync.Mutex{},
		claim:    nil,
		ended:    false,
		pause: pauser{
			mu:      sync.Mutex{},
			pausing: false,
			parked:  nil,
			resume:  nil,
		},
	}
}

// readLine は次の 1 行（改行を除く）を返す。読みが止められても、読みかけの分は失わない。
// 上限（maxPrimaryLine）を超える行は、改行まで読み捨てて errPrimaryLineTooLong を返す（接続は読み続けられる）。
func (l *primaryLink) readLine() ([]byte, error) {
	for {
		chunk, err := l.r.ReadSlice('\n')
		if l.skipping {
			switch {
			case err == nil:
				l.skipping = false
				return nil, errPrimaryLineTooLong
			case errors.Is(err, bufio.ErrBufferFull):
				continue
			}
			return nil, err
		}
		l.partial = append(l.partial, chunk...)
		if len(l.partial) > maxPrimaryLine+1 {
			l.partial = nil
			switch {
			case err == nil:
				return nil, errPrimaryLineTooLong
			case errors.Is(err, bufio.ErrBufferFull):
				l.skipping = true
				continue
			}
			l.skipping = true // 読みが止められても、再開したあと残りを新しい行として読まない
			return nil, err
		}
		switch {
		case err == nil:
			line := bytes.TrimRight(l.partial, "\r\n")
			l.partial = nil
			return line, nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		}
		return nil, err
	}
}

// pending は、読んだがまだ行として扱っていない分（読みかけの行と、bufio に溜まっている分）。止まっているときに呼ぶ。
func (l *primaryLink) pending() []byte {
	b, _ := l.r.Peek(l.r.Buffered())
	return append(slices.Clone(l.partial), b...)
}

// end は読みが終わったことを覚える。止めるよう頼まれていれば、待っている側を起こす。
func (l *primaryLink) end() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ended = true
	l.pause.end()
}

// primarySocketPath は serve-primary.rpc の場所（serve.rpc と同じディレクトリ）。shj の名乗りと欄の中のコマンドが使う。
func (s *Server) primarySocketPath() string {
	return filepath.Join(filepath.Dir(s.opts.SocketPath), ctl.ServePrimaryName)
}

// startPrimary は serve-primary.rpc を開く。開けなくても serve は動く（ペインの shj を知れないだけ）。
func (s *Server) startPrimary() {
	path := s.primarySocketPath()
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err == nil {
		err = os.Chmod(path, 0o600)
		if err != nil {
			ln.Close()
		}
	}
	if err != nil {
		s.log.Warn("primary socket", "err", err)
		return
	}
	s.servePrimary(ln.(*net.UnixListener), path, nil)
}

// servePrimary は ln で名乗りと欄の頼みを受ける。links は引き継いだ、名乗り済みの shj の接続。
func (s *Server) servePrimary(ln *net.UnixListener, path string, links []*primaryLink) {
	p := &primaryServer{
		ln:    ln,
		path:  path,
		links: map[net.Conn]*primaryLink{},
		mu:    sync.Mutex{},
		wg:    sync.WaitGroup{},
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		ln.Close()
		for _, l := range links {
			l.conn.Close()
		}
		return
	}
	s.primary = p
	s.mu.Unlock()
	run := func(l *primaryLink, f func(*primaryLink)) {
		p.mu.Lock()
		p.links[l.conn] = l
		p.mu.Unlock()
		p.wg.Go(func() {
			f(l)
			p.mu.Lock()
			delete(p.links, l.conn)
			p.mu.Unlock()
			if !s.isHandedOver() { // 渡した接続は、次の serve が持っている。こちらの fd はプロセスと一緒に閉じる
				l.conn.Close()
			}
		})
	}
	for _, l := range links {
		run(l, func(l *primaryLink) { s.followShj(l, false) })
	}
	p.wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				if errors.Is(err, os.ErrDeadlineExceeded) && !s.waitHandover() {
					continue // 引き継ぎが失敗した。受け直す
				}
				return
			}
			run(newPrimaryLink(c, nil), s.primaryConn)
		}
	})
}

func (s *Server) stopPrimary() {
	s.mu.Lock()
	p := s.primary
	s.primary = nil
	s.mu.Unlock()
	if p == nil {
		return
	}
	p.ln.Close()
	p.mu.Lock()
	for c := range p.links {
		c.Close()
	}
	p.mu.Unlock()
	p.wg.Wait()
}

// MinPrimaryProtocol と MaxPrimaryProtocol は、kisui が受ける shj → kisui の通信の版の範囲
// （docs/protocol.md）。版のない今までの shj は 0。範囲の外の名乗りは断る。
const (
	MinPrimaryProtocol = 0
	MaxPrimaryProtocol = ctl.PrimaryProtocol
)

// primaryConn は 1 本の接続。名乗りを受けて、切れるまで読む（followShj）。
func (s *Server) primaryConn(l *primaryLink) {
	c := l.conn
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	first, err := l.readLine()
	if err != nil {
		reply(c, errors.New("no hello"))
		return
	}
	var op struct {
		Op  string `json:"op"`
		Cmd string `json:"cmd"`
	}
	if json.Unmarshal(first, &op) == nil && op.Op == ctl.OpApp { // ターミナルの場所に App を出す頼み（apprun.go）
		s.appConn(c, first)
		return
	}
	if op.Op != "" {
		s.paneConn(c, first)
		return
	}
	if op.Cmd != "" { // 欄の中のコマンド（kisui open など。panecmd.go）
		s.paneCmdConn(c, first)
		return
	}
	var h ctl.PrimaryHello
	if err := json.Unmarshal(first, &h); err != nil {
		reply(c, err)
		return
	}
	if h.Protocol < MinPrimaryProtocol || h.Protocol > MaxPrimaryProtocol {
		r := ctl.PrimaryReply{
			Error: fmt.Sprintf("unsupported protocol version %d (supported: %d to %d)", h.Protocol, MinPrimaryProtocol, MaxPrimaryProtocol),
			Code:  ctl.ReplyCodeVersion, Min: MinPrimaryProtocol, Max: MaxPrimaryProtocol,
			OK:        false,
			Changes:   false,
			ChangesPR: false,
		}
		b, _ := json.Marshal(r)
		_, _ = c.Write(append(b, '\n'))
		return
	}
	// 名乗りを受けるのと、引き継ぎで渡す接続を決めるのを 1 つずつにする。
	s.opMu.RLock()
	if s.isHandedOver() {
		s.opMu.RUnlock()
		reply(c, errHandedOver)
		return
	}
	claim, err := s.ws.claimShj(h)
	if err != nil {
		s.opMu.RUnlock()
		reply(c, err)
		return
	}
	reply(c, nil)
	_ = c.SetReadDeadline(time.Time{})
	l.mu.Lock()
	l.claim = claim
	l.mu.Unlock()
	s.opMu.RUnlock()
	s.followShj(l, true)
}

// followShj は名乗った shj の接続を、切れるまで読む。名乗りのあとに来る 1 行ずつの ctl.PrimaryFile は、
// その shj が出しているファイル。読めない行は捨てる。切れたら（shj が終わったら）その shj を忘れる。
//
// started は、この shj がいま名乗ったばかりで、kisui serve の入れ替えで引き継いだ接続ではないこと。
// 名乗って最初の行がファイルなし（引数なしの起動）なら、単独の shj と同じく、サイドバーのファイルツリーに
// キーを向けさせる（shj の PaneRequest の "explorer" と同じ通知）。ファイルを開いて起動したときは、
// shj の編集の欄に残す。
func (s *Server) followShj(l *primaryLink, started bool) {
	first := started
	for {
		line, err := l.readLine()
		if errors.Is(err, errPrimaryLineTooLong) {
			continue // 長すぎる行はその行だけ捨てる（接続は切らない。切ると shj を忘れてしまう）
		}
		if err == nil {
			var f ctl.PrimaryFile
			if json.Unmarshal(line, &f) == nil && (f.File == "" || filepath.IsAbs(f.File)) {
				s.ws.setShjState(l.claim, f.File, cleanDiff(f.Diff))
				if s.ws.setShjGit(l.claim, f.Git) && s.tree != nil {
					if root, ok := s.ws.rootOf(l.claim.wsID); ok {
						s.tree.g.refreshAsync(l.claim.wsID, root)
					}
				}
				// フォーカスしていないペインで起動した shj（エージェントが別のペインで始めたものなど）は、キーを奪わない
				if first && f.File == "" && f.Diff == nil && s.ws.faces(l.claim) {
					s.notifyOwner("explorer.focus", map[string]any{"workspaceId": l.claim.wsID, "start": true})
				}
				first = false
			}
			continue
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			if !l.pause.park() {
				_ = l.conn.SetReadDeadline(time.Time{}) // 止めるのをやめたあとに残った期限
			}
			continue
		}
		break
	}
	l.end()
	// 引き継ぎの最中に切れたら、結果を待つ。渡したあとは次の serve が忘れる。
	s.opMu.RLock()
	defer s.opMu.RUnlock()
	if !s.isHandedOver() {
		s.ws.releaseShj(l.claim)
	}
}

func reply(c net.Conn, err error) {
	r := ctl.PrimaryReply{
		OK:        err == nil,
		Changes:   err == nil,
		ChangesPR: err == nil,
		Error:     "",
		Code:      "",
		Min:       0,
		Max:       0,
	}
	if err != nil {
		r.Error = err.Error()
	}
	b, _ := json.Marshal(r)
	_, _ = c.Write(append(b, '\n'))
}

// claimShj は、ターミナル h.TermID（ペイン）の shj を h にする。どのペインでも名乗れる。そのペインにすでに別の shj が
// いれば断る。
func (w *wsManager) claimShj(h ctl.PrimaryHello) (*paneShj, error) {
	if h.Socket == "" || h.PID <= 0 {
		return nil, errors.New("socket and pid are required")
	}
	t, err := w.srv.terms.get(h.TermID)
	if err != nil {
		return nil, err
	}
	t.mu.Lock()
	wsID := t.wsID
	t.mu.Unlock()
	claim := &paneShj{
		Pane:    h.TermID,
		Socket:  h.Socket,
		PID:     h.PID,
		Root:    shjRoot(h.Root),
		wsID:    wsID,
		File:    "",
		Diff:    nil,
		Git:     nil,
		askedAt: time.Time{},
		panes:   nil,
		extras:  nil,
	}
	w.mu.Lock()
	st := w.reg[wsID]
	if st == nil {
		w.mu.Unlock()
		return nil, errors.New("no such workspace")
	}
	if st.shjIn(h.TermID) != nil {
		w.mu.Unlock()
		return nil, errors.New("the pane already has a shj")
	}
	st.shjs = append(st.shjs, claim)
	w.mu.Unlock()
	w.recompute()
	return claim, nil
}

// shjRoot は shj が名乗ったフォルダ（ctl.PrimaryHello.Root）を、シェルの cwd と同じ形（実パス）にする。
// 絶対パスでなければ使わない（空）。
func shjRoot(root string) string {
	if root == "" || !filepath.IsAbs(root) {
		return ""
	}
	return normalizePath(root)
}

// releaseShj は claim の shj が終わったことを覚え、その shj が開いた欄を閉じる。もう忘れていれば、欄を閉じるだけ。
// ワークスペースが先に消えていても、リンクは claim の wsID から消す。
func (w *wsManager) releaseShj(claim *paneShj) {
	w.mu.Lock()
	panes := claim.panes
	claim.panes = nil
	claim.extras = nil
	if st := w.reg[claim.wsID]; st != nil {
		st.shjs = slices.DeleteFunc(slices.Clone(st.shjs), func(c *paneShj) bool { return c == claim })
		if st.linked == claim {
			st.linked = nil
		}
	}
	w.mu.Unlock()
	w.unlinkShj(claim)
	for _, id := range panes { // この shj が開いた欄は、shj と一緒に閉じる
		w.closePane(claim, id)
	}
	w.recompute() // 同じワークスペースにほかの shj が残っていれば、リンクをその 1 つに向け直す（relink）
}

// shjIn は、ペイン pane（ターミナルの id）の中で動いている shj。無ければ nil。w.mu を持って呼ぶ。
func (st *wsState) shjIn(pane string) *paneShj {
	for _, c := range st.shjs {
		if c.Pane == pane {
			return c
		}
	}
	return nil
}

// shjFor は、ペイン pane（ターミナルの id）が属する連携の shj：そのペインの中で動いている shj、無ければ、そのペインを
// 開いた shj（端末のコマンドで足したペインは、開いた shj の連携に属する）。どちらも無ければ nil。w.mu を持って呼ぶ。
func (st *wsState) shjFor(pane string) *paneShj {
	if c := st.shjIn(pane); c != nil {
		return c
	}
	return st.openerOf(pane)
}

// treeShj は、フォーカスしているペインに shj が無い間に、サイドバーが相手にする shj：最後に相手にした shj（リンクを向けている
// shj。linked。relink がいつもサイドバーの shj に向けるので同じもの）。それが終わっていれば、いちばん前に名乗った shj。
// どれも無ければ nil。w.mu を持って呼ぶ（recompute の写しでもよい。写しの linked は元の paneShj を指すので、ペインで引き直す）。
// shj のいないペイン（エージェントのペインなど）にフォーカスを移しても、File tree と CHANGES を出したままにするため（#578）。
func (st *wsState) treeShj() *paneShj {
	if l := st.linked; l != nil {
		if c := st.shjIn(l.Pane); c != nil && c.PID == l.PID {
			return c
		}
	}
	if len(st.shjs) > 0 {
		return st.shjs[0]
	}
	return nil
}

// openerOf は、ターミナル pane を端末のコマンドで開いた shj。無ければ nil。w.mu を持って呼ぶ。
func (st *wsState) openerOf(pane string) *paneShj {
	for _, c := range st.shjs {
		if slices.Contains(c.panes, pane) {
			return c
		}
	}
	return nil
}

// extraOpener は、ターミナルでないペイン id を開かせた shj。無ければ nil。w.mu を持って呼ぶ。
func (st *wsState) extraOpener(id string) *paneShj {
	for _, c := range st.shjs {
		if slices.ContainsFunc(c.extras, func(e extraPane) bool { return e.ID == id }) {
			return c
		}
	}
	return nil
}

// allExtras は、ワークスペースのターミナルでないペインの全部（ペインの中から開いたものと、shj が開かせたもの）。w.mu を持って呼ぶ。
func (st *wsState) allExtras() []extraPane {
	all := slices.Clone(st.extras)
	for _, c := range st.shjs {
		all = append(all, c.extras...)
	}
	return all
}

// has は、claim の shj がまだ連携しているか。w.mu を持って呼ぶ。
func (st *wsState) has(claim *paneShj) bool {
	return st != nil && slices.Contains(st.shjs, claim)
}

// facing は、ワークスペース id のサイドバーが相手にしている shj（ツリーの shj。wsInfo.Shj）の写し。無ければ nil。
// 返すのは、最後に作り直した一覧（recompute。Window に workspace.changed で知らせたもの）のもの（rootOf と同じ理由）。
func (w *wsManager) facing(id string) *paneShj {
	w.mu.Lock()
	defer w.mu.Unlock()
	x := w.list[id]
	if w.reg[id] == nil || x == nil {
		return nil
	}
	return x.Shj
}

// sidebarAskWindow は、サイドバーから頼んだ shj の、キーの行き先を変える頼みを通す間（faces）。shj は頼みに答えてから
// ファイルを開くので、答えを待つだけでは足りない。
const sidebarAskWindow = shjOpenTimeout

// faces は、claim の shj が、キーの行き先を変える頼み（ペインを出す・隠す、ファイルエクスプローラ・CHANGES にキーを向ける）を
// 通してよい shj か：そのワークスペースのフォーカスしているペインの shj（wsInfo.focusShj）。サイドバーが相手にしている shj（facing）
// でも、フォーカスしているペインに無ければ通さない（人が打っているペインのキーを奪わない）。ただし、サイドバーから頼んだ直後
// （sidebarAskWindow の間。markAsked）は、その頼みの続き（ツリーで押した動画のペインを出すなど）として通す（#578）。
func (w *wsManager) faces(claim *paneShj) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	x := w.list[claim.wsID]
	if w.reg[claim.wsID] == nil || x == nil {
		return false
	}
	same := func(f *paneShj) bool { return f != nil && f.Pane == claim.Pane && f.PID == claim.PID }
	return same(x.focusShj) || (same(x.Shj) && time.Since(claim.askedAt) < sidebarAskWindow)
}

// markAsked は、サイドバーからワークスペース wsID の shj（facing の写し）に頼むことを覚える（faces）。
func (w *wsManager) markAsked(wsID string, shj *paneShj) {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	if st == nil {
		return
	}
	if c := st.shjIn(shj.Pane); c != nil && c.PID == shj.PID {
		c.askedAt = time.Now()
	}
}

// cleanDiff は shj が送った一覧から、絶対パスでないファイルを捨てて上限に収める。nil（差分モードでない）はそのまま。
func cleanDiff(d *ctl.PrimaryDiff) *ctl.PrimaryDiff {
	if d == nil {
		return nil
	}
	out := &ctl.PrimaryDiff{
		Files:    make([]ctl.DiffFile, 0, len(d.Files)),
		Selected: "",
		Base:     "",
		Right:    "",
	}
	if d.Base == ctl.BasePR {
		out.Base = ctl.BasePR // 知らない値は HEAD（空）にする
		if d.Right == ctl.RightHead {
			out.Right = ctl.RightHead // 右側が HEAD。知らない値は作業ツリー（空）にする。HEAD ← HEAD は無い
		}
	}
	for _, f := range d.Files {
		if !filepath.IsAbs(f.Path) {
			continue
		}
		if len(out.Files) == maxDiffFiles {
			break
		}
		f.Viewed = f.Viewed && out.Base == ctl.BasePR // viewed は PR モードのときだけ
		f.Marks = max(f.Marks, 0)                     // Mark の数。負の数は無いものとする
		out.Files = append(out.Files, f)
	}
	if filepath.IsAbs(d.Selected) {
		out.Selected = d.Selected
	}
	return out
}

func diffEq(a, b *ctl.PrimaryDiff) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Selected == b.Selected && a.Base == b.Base && a.Right == b.Right && slices.Equal(a.Files, b.Files)
}

// setShjState は claim の shj が出しているファイルと、差分モードの一覧（diff。差分モードでなければ nil）を覚え、
// 変わっていれば GUI に知らせる（知らせるのは、サイドバーが相手にする shj のものだけ。recompute が比べる）。
// もう忘れた shj なら何もしない。
func (w *wsManager) setShjState(claim *paneShj, file string, diff *ctl.PrimaryDiff) {
	w.mu.Lock()
	changed := false
	if w.reg[claim.wsID].has(claim) && (claim.File != file || !diffEq(claim.Diff, diff)) {
		claim.File, claim.Diff = file, diff
		changed = true
	}
	w.mu.Unlock()
	if changed {
		w.recompute()
	}
}

// setShjGit は claim の shj が知らせた git status を覚える。変わったら true（ファイルツリーの印を作り直す）。
func (w *wsManager) setShjGit(claim *paneShj, g *ctl.PrimaryGit) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.reg[claim.wsID].has(claim) || reflect.DeepEqual(claim.Git, g) {
		return false
	}
	claim.Git = g
	return true
}

// facingGit は、ワークスペース id のサイドバーが相手にしている shj（facing）が知らせた git status。無ければ nil。
func (w *wsManager) facingGit(id string) *ctl.PrimaryGit {
	w.mu.Lock()
	defer w.mu.Unlock()
	x, st := w.list[id], w.reg[id]
	if x == nil || x.Shj == nil || st == nil {
		return nil
	}
	if c := st.shjIn(x.Shj.Pane); c != nil {
		return c.Git
	}
	return nil
}

// shjOpenTimeout は shj の制御用ソケットに頼むときの待ち時間。
const shjOpenTimeout = 5 * time.Second

// primaryRequest は shj.open。ツリーで押したファイルを、ワークスペースのサイドバーが相手にする shj（facing）で開かせる。
// path はワークスペースのルートからの相対パス（checkFile の検査：ルートの中にあるファイルか）。その shj がいなければ not_found。
func (ss *session) primaryRequest(req *rpc.Message) (res any, err error, handled bool) {
	if req.Method == "shj.diff" {
		res, err := ss.shjDiff(req)
		return res, err, true
	}
	if req.Method == "shj.changesKey" {
		res, err := ss.shjChangesKey(req)
		return res, err, true
	}
	if req.Method != "shj.open" {
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		Path        string `json:"path"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err), true
	}
	rel, err := cleanRel(p.Path)
	if err != nil {
		return nil, err, true
	}
	if rel == "" {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "the workspace root is not a file"), true
	}
	w := ss.srv.ws
	root, ok := w.rootOf(p.WorkspaceID)
	if !ok {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.WorkspaceID), true
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := checkFile(root, full, rel); err != nil {
		return nil, err, true
	}
	shj := w.facing(p.WorkspaceID)
	if shj == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no shj for the sidebar of %s", p.WorkspaceID), true
	}
	w.markAsked(p.WorkspaceID, shj)
	if err := askShj(shj.Socket, ctl.Request{
		Cmd:   "open",
		Path:  full,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "%v", err), true
	}
	return struct{}{}, nil, true
}

// shjDiff は shj.diff。サイドバーの CHANGES で選んだファイルの差分を、サイドバーが相手にする shj（facing）に出させる。
// path は primaryShj.diff.files の path（絶対パス）で、その shj が今の一覧に載せているものだけを通す。
// 削除されたファイルもあるので、ファイルの有無は調べない。差分モードでなければ not_found。
func (ss *session) shjDiff(req *rpc.Message) (any, error) {
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		Path        string `json:"path"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err)
	}
	shj := ss.srv.ws.facing(p.WorkspaceID)
	if shj == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no shj for the sidebar of %s", p.WorkspaceID)
	}
	if shj.Diff == nil || !slices.ContainsFunc(shj.Diff.Files, func(f ctl.DiffFile) bool { return f.Path == p.Path }) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "not in the list of changes: %s", p.Path)
	}
	ss.srv.ws.markAsked(p.WorkspaceID, shj)
	if err := askShj(shj.Socket, ctl.Request{
		Cmd:   "diff",
		Path:  p.Path,
		Op:    "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "%v", err)
	}
	return struct{}{}, nil
}

// validChangesKey は shj.changesKey で shj に渡せるキーか：TUI の CHANGES の s（split / unified）・r・R（読み直す）・x（比べるものを切り替える）・
// space（Space メニュー）・:（コマンド行）。続きのキーは端末から shj に届く。
// 動き・開閉などのキーは GUI が受け持つので、ここには無い。
func validChangesKey(k string) bool {
	switch k {
	case "s", "r", "R", "x", "space", ":":
		return true
	}
	return false
}

// shjChangesKey は shj.changesKey。サイドバーの CHANGES で押した s・r・R・x・Space・: を、サイドバーが相手にする shj（facing）に
// 「CHANGES にフォーカスがあるときに押した」ものとして受けさせる（ctl の changes-key。動きは shj の handleChangesKey が決める）。
// 差分モードでなければ not_found。
func (ss *session) shjChangesKey(req *rpc.Message) (any, error) {
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		Key         string `json:"key"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err)
	}
	if !validChangesKey(p.Key) {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "not a key of the changes list: %q", p.Key)
	}
	shj := ss.srv.ws.facing(p.WorkspaceID)
	if shj == nil || shj.Diff == nil {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no shj in diff mode for the sidebar of %s", p.WorkspaceID)
	}
	ss.srv.ws.markAsked(p.WorkspaceID, shj)
	if err := askShj(shj.Socket, ctl.Request{
		Cmd:   "changes-key",
		Line:  p.Key,
		Op:    "",
		Path:  "",
		Text:  "",
		Stops: nil,
	}); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "%v", err)
	}
	return struct{}{}, nil
}

// askShj は shj の制御用ソケット（core/ctl）に req を頼む。
func askShj(sock string, req ctl.Request) error {
	c, err := net.DialTimeout("unix", sock, shjOpenTimeout)
	if err != nil {
		return err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(shjOpenTimeout))
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return err
	}
	var r ctl.Response
	if err := json.NewDecoder(c).Decode(&r); err != nil {
		return err
	}
	if !r.OK {
		return errors.New(r.Error)
	}
	return nil
}

// relink は、ワークスペース st のリンク（ctl.GUILinkPath。同じワークスペースのターミナルの中の shj diff・shj exec などが引く先）を
// 向ける shj を決め直し、替わっていれば、その shj を返す（呼ぶ側が linkShj で置く）。替わっていなければ nil。
// リンクはワークスペースに 1 つ（場所は shj との約束で決まっている）なので、サイドバーが相手にする shj（facing。wsInfo.Shj）に
// 向ける。サイドバーの shj は、フォーカスしているペインの shj、無ければ、いま向けている shj（treeShj）なので、エージェントの
// ペインから shj diff を打つときも、最後にフォーカスしていた shj に届く。facing が無いのは連携している shj がいないときだけ
// だが、念のため、いま向けている shj、いちばん前に名乗った shj の順に選ぶ。w.mu を持って呼ぶ。
func (st *wsState) relink(facing *paneShj) *paneShj {
	var want *paneShj
	if facing != nil {
		want = st.shjIn(facing.Pane)
	}
	if want == nil && st.has(st.linked) {
		want = st.linked
	}
	if want == nil && len(st.shjs) > 0 {
		want = st.shjs[0]
	}
	if want == st.linked {
		return nil
	}
	st.linked = want
	return want
}

// linkShj は同じワークスペースのほかのターミナルが引く先（ctl.GUILinkPath）に、claim の shj のソケットへのリンクを置く。
// リンクの先は、ソケット自身が ctl.SocketPath の規則どおり kisui serve と同じディレクトリにあるものだけ。
// 置く場所も同じ 0700 のディレクトリの中で、同じユーザーだけ。置けなくても名乗りは通す（届かないだけ）。
// ペインの中の App のエディタも、キーを向けられたときに、このリンクを自分に向ける（serve には名乗らない）。
func (w *wsManager) linkShj(wsID string, claim *paneShj) {
	dir := filepath.Dir(w.srv.opts.SocketPath)
	if !filepath.IsAbs(claim.Socket) || filepath.Dir(claim.Socket) != dir {
		w.srv.log.Warn("primary link: socket outside the socket directory", "socket", claim.Socket)
		return
	}
	link := ctl.GUILinkPath(dir, wsID)
	w.linkMu.Lock()
	defer w.linkMu.Unlock()
	if to, err := os.Readlink(link); err == nil && to == claim.Socket {
		return
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		w.srv.log.Warn("primary link", "err", err)
		return
	}
	tmp := link + ".tmp"
	_ = os.Remove(tmp)
	if err := os.Symlink(claim.Socket, tmp); err != nil {
		w.srv.log.Warn("primary link", "err", err)
		return
	}
	if err := os.Rename(tmp, link); err != nil { // 前のリンク（落ちた shj の残り）は置き換える
		_ = os.Remove(tmp)
		w.srv.log.Warn("primary link", "err", err)
	}
}

// restoreLink は、claim のワークスペースのリンクが無いか、つながらない先を指していれば、claim の shj に向け直す（キーを向けられて
// リンクを自分に向けた App が、終わったとき）。動いているほかのエディタを指していれば、そのままにする。
func (w *wsManager) restoreLink(claim *paneShj) {
	dir := filepath.Dir(w.srv.opts.SocketPath)
	if filepath.Dir(claim.Socket) != dir {
		return // linkShj が、置けないことを記録している
	}
	link := ctl.GUILinkPath(dir, claim.wsID)
	w.linkMu.Lock()
	defer w.linkMu.Unlock()
	if to, err := os.Readlink(link); err == nil {
		if to == claim.Socket || !noListener(to) {
			return
		}
		_ = os.Remove(link)
	}
	// ここまでの間に、ほかのエディタがリンクを置いていれば、置き換えない（Symlink が失敗する）
	if err := errors.Join(os.MkdirAll(filepath.Dir(link), 0o700), os.Symlink(claim.Socket, link)); err != nil && !errors.Is(err, fs.ErrExist) {
		w.srv.log.Warn("primary link", "err", err)
	}
}

// noListener は、制御用ソケット sock で待っているものがいないか（終わったエディタの残り）。確かめられなければ false。
func noListener(sock string) bool {
	c, err := net.DialTimeout("unix", sock, 100*time.Millisecond)
	if err == nil {
		c.Close()
	}
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED)
}

// unlinkShj は linkShj のリンクを消す。別の shj に向け直したあとのリンクは消さない。
func (w *wsManager) unlinkShj(claim *paneShj) {
	link := ctl.GUILinkPath(filepath.Dir(w.srv.opts.SocketPath), claim.wsID)
	w.linkMu.Lock()
	defer w.linkMu.Unlock()
	if to, err := os.Readlink(link); err == nil && to == claim.Socket {
		_ = os.Remove(link)
		_ = os.Remove(filepath.Dir(link)) // 空になったときだけ消える
	}
}

func invalidParams(err error) *rpc.Error {
	return rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
}

// checkFile は full（root の中の rel）が、root の中にあるファイルなのを確かめる。
func checkFile(root, full, rel string) error {
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return rpc.Errorf(rpc.CodeNotFound, "no such file: %s", rel)
		}
		return rpc.Errorf(rpc.CodeInternalError, "%v", err)
	}
	if !within(root, real) {
		return errDenied(rel)
	}
	fi, err := os.Stat(real)
	if err != nil {
		return fsError(err)
	}
	if fi.IsDir() {
		return rpc.Errorf(rpc.CodeInvalidParams, "not a file: %s", rel)
	}
	return nil
}
