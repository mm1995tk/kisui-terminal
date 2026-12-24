package server

// ワークスペース。設計は docs/design/gui-protocol.md の「ワークスペース」。
//
// ワークスペースは作業の単位で、フォルダとは 1 対 1 ではない。workspace.create で作り、workspace.close か、
// 最後のターミナルのペインが閉じたとき（シェルが終わった・閉じた。termExited・closeTerminal）に消える。
// ワークスペースのターミナルは、どれも閉じられ、終われば閉じる。
//
// フォルダ（File tree の根・git の印・帯の名前の元）は、ワークスペースの値としては持たない（#550）。フォーカスしているペイン
// （Window が pane.focus で知らせる。focus.go）のシェルの cwd から、一覧を作り直すたび（recompute）に求める。
// シェルの cwd は 1 秒に 1 回読む（poll）。フォーカスを移すか、そのペインが別のプロジェクトへ cd すると、フォルダが切り替わる。

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// wsInfo は workspace.list などで GUI に渡すワークスペース。
// folder・kind・name は、フォルダ未定のあいだ null。
type wsInfo struct {
	ID     string  `json:"id"`
	Folder *string `json:"folder"`
	Kind   *string `json:"kind"` // "git" | "shijimi" | "cwd"
	Name   *string `json:"name"`
	// Label はユーザーがつけた名前（workspace.rename）。つけていなければ省く。GUI は、あれば Name の代わりに出す
	Label string `json:"label,omitempty"`
	// Display は Folder をこのマシンのホームディレクトリ基準で書いた見せる用のパス（~/x）。ホームの外は Folder と同じ。
	// 見せ方だけで、Folder は絶対パスのまま。未定のあいだは省く
	Display string `json:"display,omitempty"`
	Branch  string `json:"branch,omitempty"`
	// Sha は HEAD のコミットの先頭 7 文字（帯に「main (9e11274)」と出す）。detached HEAD では Branch が無く、これだけになる。読めなければ省く
	Sha string `json:"sha,omitempty"`
	// Focused は Window が最後に知らせた、フォーカスしているペインの id（pane.focus。ターミナルでも、ターミナルでないペインでも）。
	// 知らされていない・そのペインがもう無いときは省く
	Focused string   `json:"focused,omitempty"`
	Terms   []string `json:"terms"` // ターミナルのペインの全部（作った順）
	// Shj は、サイドバー（File tree・CHANGES）が相手にする shj（ツリーの shj。treeShj）。フォーカスしているペインの shj
	// （そのペインの中で動いている TUI の shj。無ければ、そのペインを開いた shj。#551）。それが無ければ、最後に相手にした shj
	// （終わっていれば、このワークスペースのほかの shj。#578）。どれも無ければ null。
	// 項目の名前は、shj との約束（docs/protocol.md）の名前に合わせたもの
	Shj *paneShj `json:"primaryShj"`
	// focusShj は、フォーカスしているペインの shj（Shj の 1 つ目）。無ければ nil。キーの行き先を変える頼みを通すかを決める（faces）
	focusShj *paneShj
	// Extras はターミナルでない欄（連携している shj か、欄の中の kisui open が開かせた動画など。docs/design/gui-protocol.md）。
	Extras []extraPane `json:"extras"`
	// Titles は欄の名前（kisui pane title。欄の id -> 名前）。名前のある欄だけ入る
	Titles map[string]string `json:"titles,omitempty"`
	// Places は、足した欄を Window がどこに置くか（欄の id -> 場所。place.go）。場所の決まっている欄だけ入る
	Places map[string]panePlace `json:"places,omitempty"`
	// Layout は、欄の並びを serve が持っていた版が残した分割の木（place.go の oldLayout）。無ければ省く
	Layout json.RawMessage `json:"layout,omitempty"`

	root string // Folder の値。未定なら ""
	seq  int    // 作った順
	// cwds は、ターミナルの id -> そのシェルの最後の cwd（ワークスペースの保存に使う。workspace_store.go）
	cwds map[string]string
}

// wsState はワークスペースの、ターミナルから導けない部分。
type wsState struct {
	id    string
	seq   int
	label string // ユーザーがつけた名前（workspace.rename）。無ければ ""。w.mu で守る
	shell string // Window が最後に渡したシェル（書いた形のまま。shell.go）。無ければ ""。w.mu で守る
	gws   gwsRef // このタブが入っている、Window のワークスペース（Window が最後に知らせたもの。gws.go）。知らされていなければ空。w.mu で守る
	// focus は Window が最後に知らせた、フォーカスしているペインの id（pane.focus。focus.go）。知らされていなければ ""。w.mu で守る
	focus string
	// focusTerm は、最後にフォーカスしていたターミナルのペインの id。フォルダはこのペインの cwd から求める
	// （ターミナルでないペインにフォーカスしている間も、その前のターミナルのまま）。無ければ ""。w.mu で守る
	focusTerm string
	// shjs は、このワークスペースのペインで連携している shj（名乗った順。ペインごとに 1 つまで。primary.go）。w.mu で守る
	shjs []*paneShj
	// linked は、リンク（ctl.GUILinkPath）を向けている shj（wsState.relink）。無ければ nil。w.mu で守る
	linked *paneShj
	extras []extraPane          // 欄の中から（kisui open で）開いた、ターミナルでない欄。w.mu で守る。閉じるまで残る（shj が終わっても消えない）
	places map[string]panePlace // 足した欄を Window がどこに置くか（wsInfo.Places）。w.mu で守る。無くなった欄の分は recompute が忘れる
	layout json.RawMessage      // 並びを serve が持っていた版が残した分割の木（wsInfo.Layout）。作ったあとは変えない
}

type wsManager struct {
	srv *Server
	// recomputeMu は recompute 全体と、フォルダの切り替え・閉じる・フォーカスを 1 つずつにする（通知の順序を保つ）。
	recomputeMu sync.Mutex
	// linkMu は GUI のリンク（ctl.GUILinkPath）の置き換えと消去を 1 つずつにする。
	linkMu sync.Mutex

	mu        sync.Mutex
	home      string
	reg       map[string]*wsState // id -> ワークスペース
	next      int
	nextExtra int                // ターミナルでない欄の id の連番
	list      map[string]*wsInfo // 前回の recompute の結果
	focus     string             // フォーカスしているワークスペースの id。無ければ ""
	restoring bool               // restore の途中（persist は書かない）
	saved     []byte             // persist が最後に書いた内容
}

func newWSManager(s *Server) *wsManager {
	home, _ := os.UserHomeDir()
	return &wsManager{
		srv:         s,
		home:        normalizePath(home),
		reg:         map[string]*wsState{},
		list:        map[string]*wsInfo{},
		recomputeMu: sync.Mutex{},
		linkMu:      sync.Mutex{},
		mu:          sync.Mutex{},
		next:        0,
		nextExtra:   0,
		focus:       "",
		restoring:   false,
		saved:       nil,
	}
}

// startDir は新しいワークスペースの最初のターミナルが始まるフォルダ（[server] start_dir、無ければ ~）。
// [server] は、呼ばれるたびに読み直す（shell.go の machineDefaults）。
func (w *wsManager) startDir() string {
	if d, _ := w.srv.machineDefaults(); d != "" {
		return d
	}
	if w.home != "" {
		return w.home
	}
	return "/"
}

// newWorkspaceID は不透明なワークスペースの id。フォルダのパスからは作らない。
func newWorkspaceID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return "w" + hex.EncodeToString(b[:])
}

// snapshot は今のワークスペースの一覧（作った順）と focus。
func (w *wsManager) snapshot() ([]*wsInfo, string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]*wsInfo, 0, len(w.list))
	for _, x := range w.list {
		out = append(out, x)
	}
	sortWS(out)
	return out, w.focus
}

func (w *wsManager) count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.reg)
}

// rootOf は id のワークスペースのフォルダ（正規化済み）。無いか、フォルダ未定なら ok == false。
// 返すのは、最後に作り直した一覧（recompute。Window に workspace.changed で知らせたもの）のフォルダ。
// Window がツリーや git の印を頼むときのパスは、知らされたフォルダからの相対パスなので、同じものを基準にする。
func (w *wsManager) rootOf(id string) (string, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	x := w.list[id]
	if w.reg[id] == nil || x == nil || x.root == "" {
		return "", false
	}
	return x.root, true
}

// has は id のワークスペースがあるか。
func (w *wsManager) has(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.reg[id] != nil
}

// tracksGit は id のワークスペースが git の印を取る対象かどうか。kind が "cwd"（目印が無い、または ~ と / そのもの）
// のものは取らない。"shijimi" は git の中にあることがある（.git のあるフォルダの下の .shijimi-editor/）ので取る。
func (w *wsManager) tracksGit(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	x := w.list[id]
	return w.reg[id] != nil && x != nil && x.root != "" && x.Kind != nil && *x.Kind != "cwd"
}

// create はワークスペースを作り、最初のターミナルを、ワークスペース from のフォーカスしているペインのシェルの cwd
// （Window が、今のタブから新しいタブを作るときに渡す。focus.go の paneCwd）で始める。from が無い・その cwd が使えないときは
// dir（絶対パスのフォルダ）、dir が無い・フォルダでないときは、Window が渡したマシンの始めのフォルダ startDir（shell.go）、
// それも使えなければ start_dir。
// フォルダは、そのシェルの cwd から求まる（プロジェクトの中ならそのルート、~ なら ~）。
// cmd は、最初のターミナルでシェルの代わりに動かすコマンドと、そのペインの名前（kisui pane open。#343）、Window が渡したシェル。
// コマンドを動かすペインは、終わっても閉じない（terminal.keepOnExit）。cmd.closeOnExit なら、シェルと同じに終われば閉じる。
// 名前はほかのペインと重なれば、ワークスペースを作らずに断る（kisui pane split --name と同じ決まり）。
// シェルが使えなければ、ワークスペースを作らずに断る。
//
// requireDir（Workspace context のパスを開くとき。#607）なら、dir のフォルダでだけ始める：dir の ~ と ~/x をこのマシンのホームに直し、
// 絶対パスのフォルダでなければ、ワークスペースを作らずに断る（ほかのフォルダでは始めない。from と startDir は使わない。shell.go の requiredDir）。
func (w *wsManager) create(from, dir, startDir string, requireDir bool, cmd tabCommand) (id, termID string, err error) {
	env, err := validCommand(cmd.argv, cmd.env)
	if err != nil {
		return "", "", rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	if requireDir {
		d, derr := requiredDir(dir)
		if derr != nil {
			return "", "", derr
		}
		dir = d
	}
	if cmd.shell != "" {
		if _, err := w.checkShell(cmd.shell); err != nil {
			return "", "", err
		}
	}
	name, err := cleanPaneName(cmd.name)
	if err != nil {
		return "", "", rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	// 名前が重ならないことを確かめてから、その名前で作るまでの間、ほかのペインに名前を取らせない（nameMu は recomputeMu より先に取る）
	terms := w.srv.terms
	terms.nameMu.Lock()
	defer terms.nameMu.Unlock()
	if err := terms.checkNameLocked(name, ""); err != nil {
		return "", "", rpc.Errorf(rpc.CodeBusy, "%v", err)
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	if !requireDir {
		dir = w.firstDir(from, dir, startDir)
	}
	return w.createLocked(newWorkspaceID(), dir, "", tabCommand{paneID: "", argv: cmd.argv, env: env, name: name, shell: cmd.shell, closeOnExit: cmd.closeOnExit, ancestors: cmd.ancestors})
}

// firstDir は、requireDir でないときに、最初のターミナルを始めるフォルダを決める（recomputeMu を持って呼ぶ）。
// 順は、from のフォーカスしているペインのシェルの cwd → dir（絶対パスのフォルダのとき）→ startDir → start_dir。
// requireDir のときは通さない（requiredDir が確かめたフォルダのほかでは始めないため）。
func (w *wsManager) firstDir(from, dir, startDir string) string {
	if d := w.paneCwd(from, ""); d != "" {
		return d
	}
	if filepath.IsAbs(dir) {
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			return dir
		}
	}
	if d := usableDir(startDir); d != "" {
		return d
	}
	return w.startDir()
}

// tabCommand は、新しいワークスペースの最初のターミナルで動かすコマンド（空ならシェル）と、その環境変数（"NAME=value"）・名前、
// ワークスペースが覚えるシェル（Window が渡したもの。書いた形のまま。空なら無し）。
type tabCommand struct {
	// paneID は、最初のターミナルの id（止まった serve のワークスペースを作り直すとき。termStart.id）。空なら新しい番号を振る
	paneID    string
	argv, env []string
	name      string
	shell     string
	// closeOnExit なら、argv のコマンドが終わったらペインを閉じる（keepOnExit を付けない。Workspace context のメモを書くエディタ）
	closeOnExit bool
	// ancestors は、このタブを作らせたペインの系譜（kisui pane open。panereach.go）。Window の操作で作ったタブは空
	ancestors []paneOrigin
}

// createLocked は recomputeMu を持って呼ぶ（cmd.name があれば nameMu も。名前は確かめておく）。wsID のワークスペースを作り、
// 最初のターミナルを dir で始める。cmd.argv（kisui pane open のコマンド）があれば、そのペインは終わっても閉じない（keepOnExit）。
// cmd.closeOnExit なら印を付けず、シェルと同じに、終われば閉じる。
func (w *wsManager) createLocked(wsID, dir, label string, cmd tabCommand) (id, termID string, err error) {
	w.mu.Lock()
	w.next++
	st := &wsState{
		id:        wsID,
		seq:       w.next,
		label:     label,
		shell:     cmd.shell,
		gws:       gwsRef{ID: "", Name: ""},
		focus:     "",
		focusTerm: "",
		shjs:      nil,
		linked:    nil,
		extras:    nil,
		places:    nil,
		layout:    nil,
	}
	w.mu.Unlock()
	t, err := w.srv.terms.start(termStart{id: cmd.paneID, cols: 80, rows: 24, dir: dir, shell: w.usableShell(cmd.shell), env: cmd.env, wsID: st.id, keepOnExit: len(cmd.argv) > 0 && !cmd.closeOnExit, argv: cmd.argv, name: cmd.name, ancestors: cmd.ancestors, proxy: false})
	if err != nil {
		return "", "", err
	}
	w.mu.Lock()
	w.reg[st.id] = st
	w.mu.Unlock()
	w.recomputeLocked()
	return st.id, t.id, nil
}

// termExited は、ターミナル old のプロセスが終わったときに呼ぶ。どのペインも同じ扱いで、次のどれかをする（#552）。
//
//   - kisui pane open のコマンドのペイン（terminal.keepOnExit）は閉じない。ペインは出力と一緒に残り、
//     term.restart でシェルを始められる（エージェントが kisui pane read で結果を読めるように）。
//   - 同じワークスペースにほかのターミナルがあれば、終わったペインだけを閉じる（term.close と同じ）。
//   - ワークスペースの最後のターミナルだったら、ワークスペースを閉じる（workspace.close と同じ。画面ではターミナルのタブが
//     閉じる。#453）。保存していないもののある App がいれば、閉じない（closeTerminalLocked）。
//
// GUI がつながっていない間に終わっても serve が閉じるので、つなぎ直した GUI にも、起動し直した serve
// （workspaces.json）にも、終わったペインは戻らない。
func (w *wsManager) termExited(old *terminal) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	old.mu.Lock()
	alive, keep := old.alive, old.keepOnExit
	old.mu.Unlock()
	// alive: 終わったあと、ここに来る前に term.restart で新しいシェルが始まっていた
	if alive || keep {
		return
	}
	// serve を止めている途中（shutdown がシェルを終わらせた）なら何もしない。ここで閉じると、次の起動で作り直す
	// ワークスペースの一覧（workspaces.json）から消えてしまう
	if w.srv.terms.stopping() {
		return
	}
	// ワークスペースを閉じている途中などで、すでに外されたターミナルのときは何もしない
	if t, err := w.srv.terms.get(old.id); err != nil || t != old {
		return
	}
	if wsID, closed := w.closeTerminalLocked(old); closed {
		w.srv.log.Info("workspace closed: its last shell exited", "workspace", wsID, "termId", old.id)
	}
}

// closeTerminal はターミナル id のペインを閉じる（term.close・kisui pane close・shj が開いたペインの片付け）。
// どのペインも閉じられる。ワークスペースの最後のターミナルを閉じたら、ワークスペースも閉じる。もう無ければ何もしない。
func (w *wsManager) closeTerminal(id string) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	t, err := w.srv.terms.get(id)
	if err != nil {
		return // もう無い
	}
	w.closeTerminalLocked(t)
}

// closeTerminalLocked は recomputeMu を持って呼ぶ。ターミナル t を終わらせて忘れ、一覧を作り直す。t がワークスペースの
// 最後のターミナルだったら、ワークスペースごと閉じて wsClosed == true（ターミナルでないペインだけのワークスペースは残さない：
// フォルダも、新しいシェルを始める場所も、ターミナルのペインから求めるため）。ただし、保存していないもののある App がいれば、
// ワークスペースは閉じず、同じ場所で新しいシェルを始める（replaceShell）。始められないときと、そうして始めたシェルがまた
// 終わったときは、t のペインを残す（keepEnded。すぐに終わるシェルを、始め直し続けないため）。
func (w *wsManager) closeTerminalLocked(t *terminal) (wsID string, wsClosed bool) {
	t.mu.Lock()
	wsID = t.wsID
	again := t.standIn && !t.alive && !t.keepOnExit
	t.mu.Unlock()
	last := w.has(wsID)
	for _, o := range w.srv.terms.all() {
		if o == t {
			continue
		}
		o.mu.Lock()
		same := o.wsID == wsID
		o.mu.Unlock()
		if same {
			last = false
			break
		}
	}
	if last {
		if !w.srv.apps.unsavedIn(wsID) {
			w.closeLocked(wsID)
			return wsID, true
		}
		if again || !w.replaceShell(t) {
			w.keepEnded(t)
			return wsID, false
		}
	}
	w.srv.terms.closeTerm(t.id)
	w.closeOver(t.id)
	w.recomputeLocked()
	return wsID, false
}

// keepEnded は recomputeMu を持って呼ぶ。ターミナル t のプロセスを終わらせ（もう終わっていればそのまま）、ペインを出力と一緒に
// 残す。シェルは term.restart で始められる。
func (w *wsManager) keepEnded(t *terminal) {
	t.mu.Lock()
	t.keepOnExit = true
	alive := t.alive
	t.mu.Unlock()
	if alive {
		t.end()
	}
}

// replaceShell は recomputeMu を持って呼ぶ。ターミナル t の代わりのシェルを、t の最後の cwd で、t と同じ場所に始める。
// 始められなければ false。
func (w *wsManager) replaceShell(t *terminal) bool {
	t.mu.Lock()
	wsID, dir, cols, rows := t.wsID, t.cwd, t.cols, t.rows
	t.mu.Unlock()
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		dir = w.startDir()
	}
	n, err := w.srv.terms.start(termStart{
		id: "", cols: cols, rows: rows, dir: dir, shell: "", env: nil, wsID: wsID, argv: nil, keepOnExit: false, name: "", ancestors: nil, proxy: false,
	})
	if err != nil {
		w.srv.log.Warn("start a shell beside an app with unsaved changes", "workspace", wsID, "err", err)
		return false
	}
	n.mu.Lock() // もう終わっていても、termExited は recomputeMu を待つので、この印を見る
	n.standIn = true
	n.mu.Unlock()
	w.placePane(wsID, n.id, panePlace{Target: "", Dir: "", Replaces: t.id})
	return true
}

// recompute は reg と生きているターミナルからワークスペースの一覧を作り直し、前回との差を workspace.changed で通知する。
func (w *wsManager) recompute() {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.recomputeLocked()
}

// recomputeLocked は recomputeMu を持って呼ぶ。
func (w *wsManager) recomputeLocked() {
	terms := w.srv.terms.all()
	w.mu.Lock()
	states := make([]*wsState, 0, len(w.reg))
	for _, st := range w.reg {
		c := *st
		c.extras = slices.Clone(c.extras)
		c.places = maps.Clone(c.places)
		c.shjs = make([]*paneShj, len(st.shjs))
		for i, shj := range st.shjs {
			cp := *shj // File は後から変わるので、写しを渡す
			cp.panes, cp.extras = slices.Clone(cp.panes), slices.Clone(cp.extras)
			c.shjs[i] = &cp
		}
		states = append(states, &c)
	}
	w.mu.Unlock()
	next := buildWorkspaces(states, terms, w.home)
	var links, unfocused []*paneShj
	w.mu.Lock()
	for id, x := range next {
		if st := w.reg[id]; st != nil {
			if c := st.relink(x.Shj); c != nil {
				links = append(links, c)
			} else if c := st.linked; c != nil && x.Focused == c.Pane {
				links = append(links, c) // ほかのエディタ（App）が、自分に向け替えていることがある
			} else if c != nil {
				unfocused = append(unfocused, c) // 向け替えた App が終わって、リンクが無くなっていることがある
			}
			maps.DeleteFunc(st.places, func(id string, _ panePlace) bool { return !x.hasPane(id) })
			// 無くなったペインのフォーカスは忘れる（次に知らされるまで、focusSource が代わりのペインを選ぶ）
			st.focus = x.Focused
			if _, ok := x.cwds[st.focusTerm]; !ok {
				st.focusTerm = ""
			}
		}
	}
	prev := w.list
	w.list = next
	if _, ok := w.reg[w.focus]; !ok {
		// フォーカスが消えた。GUI は removed から知る。画面（Screen）は次のフォーカスまで送らない。
		w.focus = ""
	}
	added, updated, removed := diffWorkspaces(prev, next)
	w.mu.Unlock()
	for _, c := range links { // 向ける先が無くなったリンクは、releaseShj が消している
		w.linkShj(c.wsID, c)
	}
	for _, c := range unfocused {
		w.restoreLink(c)
	}
	for _, c := range slices.Concat(links, unfocused) {
		// 向ける先を決めてから置くまでの間に、その shj が終わっていたら（releaseShj は、忘れてからリンクを消す）、
		// 置いたばかりのリンクを消す（終わった shj へのリンクを残さない）
		w.mu.Lock()
		gone := !w.reg[c.wsID].has(c)
		w.mu.Unlock()
		if gone {
			w.unlinkShj(c)
		}
	}
	if p := changedParams(added, updated, removed); p != nil {
		w.srv.notifyOwner("workspace.changed", p)
	}
	w.persist()
}

// buildWorkspaces はワークスペースの一覧を作る。ターミナルは属するワークスペースごとにまとめる（作った順）。
// フォルダ（Folder・Kind・Name・Branch）は、フォーカスしているペインのシェルの cwd から、最後に fillFolder が求める。
func buildWorkspaces(states []*wsState, terms []*terminal, home string) map[string]*wsInfo {
	next := map[string]*wsInfo{}
	for _, st := range states {
		x := &wsInfo{
			ID:       st.id,
			Terms:    []string{},
			Extras:   []extraPane{},
			seq:      st.seq,
			Label:    st.label,
			cwds:     map[string]string{},
			Folder:   nil,
			Kind:     nil,
			Name:     nil,
			Display:  "",
			Branch:   "",
			Sha:      "",
			Focused:  "",
			Shj:      nil,
			focusShj: nil,
			Titles:   nil,
			Places:   nil,
			Layout:   st.layout,
			root:     "",
		}
		x.Extras = append(x.Extras, st.allExtras()...)
		// 欄の中から開いたものと shj が開かせたものを、開いた順（id の番号の順）に並べる
		slices.SortStableFunc(x.Extras, func(a, b extraPane) int { return extraIDNum(a.ID) - extraIDNum(b.ID) })
		next[st.id] = x
	}
	for _, t := range terms {
		t.mu.Lock()
		id, tid, name, cwd := t.wsID, t.id, t.name, t.cwd
		t.mu.Unlock()
		x := next[id]
		if x == nil {
			continue
		}
		x.cwds[tid] = cwd
		x.Terms = append(x.Terms, tid)
		if name != "" {
			if x.Titles == nil {
				x.Titles = map[string]string{}
			}
			x.Titles[tid] = name
		}
	}
	for _, x := range next {
		slices.SortFunc(x.Terms, func(a, b string) int { return termIDNum(a) - termIDNum(b) })
	}
	for _, st := range states {
		x := next[st.id]
		for id, p := range st.places {
			if x.hasPane(id) {
				if x.Places == nil {
					x.Places = map[string]panePlace{}
				}
				x.Places[id] = p
			}
		}
	}
	for _, st := range states {
		fillFolder(next[st.id], st, home)
	}
	return next
}

// hasPane は、id がこのワークスペースの欄（ターミナルでも、ターミナルでない欄でも）か。
func (x *wsInfo) hasPane(id string) bool {
	return slices.Contains(x.Terms, id) || slices.ContainsFunc(x.Extras, func(e extraPane) bool { return e.ID == id })
}

// fillFolder は、一覧のワークスペース x（ペインは入れてある）に、フォーカスしているペイン（Focused）と、
// サイドバーが相手にする shj（Shj）、その元のペインのシェルの cwd から求めたフォルダ（Folder・Kind・Name・Display・Branch・Sha）を入れる。
// 元のペインは、フォーカスしているペイン（focusSource）。そこに shj が無ければ、ツリーの shj（treeShj）の動いているペイン（#578）。
// フォルダも shj も、同じ 1 つのターミナルのペインから求める（サイドバーの File tree の根と、開く相手の shj がずれないように）。
// その shj が開いたフォルダを名乗っていれば（paneShj.Root）、シェルの cwd の代わりにそれから求める（`shj coneko-term` のように
// 引数でフォルダを渡したとき、shj が開いたフォルダと File tree の根を合わせる）。cwd が分からなければ、フォルダは未定のまま。
func fillFolder(x *wsInfo, st *wsState, home string) {
	if x.hasPane(st.focus) {
		x.Focused = st.focus
	}
	isTerm := func(id string) bool { _, ok := x.cwds[id]; return ok }
	src := focusSource(st.focusTerm, x.Terms, isTerm)
	x.focusShj = st.shjFor(src)
	x.Shj = x.focusShj
	if x.Shj == nil {
		if c := st.treeShj(); c != nil && isTerm(c.Pane) {
			x.Shj, src = c, c.Pane
		}
	}
	cwd := x.cwds[src]
	if x.Shj != nil && x.Shj.Root != "" {
		cwd = x.Shj.Root
	}
	root, kind, ok := findRoot(normalizePath(cwd), home)
	if cwd == "" || !ok {
		return
	}
	name := filepath.Base(root)
	x.root = root
	x.Folder, x.Kind, x.Name = &root, &kind, &name
	x.Display = tildePath(root, home)
	if kind == "git" {
		x.Branch, x.Sha, _ = gitHead(root)
	}
}

// diffWorkspaces は前回と今回の差。
func diffWorkspaces(prev, next map[string]*wsInfo) (added, updated []*wsInfo, removed []string) {
	for id, x := range next {
		p, ok := prev[id]
		switch {
		case !ok:
			added = append(added, x)
		case !wsEqual(p, x):
			updated = append(updated, x)
		}
	}
	for id := range prev {
		if _, ok := next[id]; !ok {
			removed = append(removed, id)
		}
	}
	sortWS(added)
	sortWS(updated)
	slices.Sort(removed)
	return
}

// changedParams は workspace.changed のパラメータ。差が無ければ nil。
func changedParams(added, updated []*wsInfo, removed []string) map[string]any {
	if len(added)+len(updated)+len(removed) == 0 {
		return nil
	}
	p := map[string]any{}
	if len(added) > 0 {
		p["added"] = added
	}
	if len(removed) > 0 {
		p["removed"] = removed
	}
	if len(updated) > 0 {
		p["updated"] = updated
	}
	return p
}

// tildePath は p がホームディレクトリの中なら、ホームの部分を ~ にしたパスを返す。外なら p のまま。
func tildePath(p, home string) string {
	if home == "" || home == "/" {
		return p
	}
	if p == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(p, home+"/"); ok {
		return "~/" + rest
	}
	return p
}

func sortWS(l []*wsInfo) { sort.Slice(l, func(i, j int) bool { return l[i].seq < l[j].seq }) }

func wsEqual(a, b *wsInfo) bool {
	return a.root == b.root && a.Focused == b.Focused && a.Label == b.Label && ptrEq(a.Kind, b.Kind) && a.Branch == b.Branch && a.Sha == b.Sha && shjEq(a.Shj, b.Shj) &&
		slices.Equal(a.Terms, b.Terms) && slices.Equal(a.Extras, b.Extras) && maps.Equal(a.Titles, b.Titles) && maps.Equal(a.Places, b.Places) && bytes.Equal(a.Layout, b.Layout)
}

func ptrEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// watch は cwd を 1 秒に 1 回（Options.CwdInterval）読む。done が閉じるまで。
func (w *wsManager) watch(done <-chan struct{}) {
	iv := w.srv.opts.CwdInterval
	if iv <= 0 {
		iv = time.Second
	}
	tk := time.NewTicker(iv)
	defer tk.Stop()
	for {
		select {
		case <-done:
			return
		case <-tk.C:
			w.srv.whileServing(w.poll)
		}
	}
}

// poll は全ターミナルの cwd を読み、一覧を作り直す（recompute）。フォルダは、フォーカスしているペインの cwd から
// recompute が求めるので、cwd やブランチが変わっていれば、ここで workspace.changed になる。
func (w *wsManager) poll() {
	for _, t := range w.srv.terms.all() {
		t.readCwd()
	}
	w.recompute()
}

// running はワークスペースのターミナルのうち、シェルのほかにプログラムが動いているもの。
func (w *wsManager) running(id string) []*terminal {
	var out []*terminal
	for _, t := range w.srv.terms.all() {
		t.mu.Lock()
		mine := t.wsID == id
		t.mu.Unlock()
		if mine && t.busy() {
			out = append(out, t)
		}
	}
	return out
}

// closeWorkspace は workspace.close。force でなければ、プログラムが動いているときに断る。保存していないもののある App がいれば、
// force でも、keepUnsaved なら断る。
func (w *wsManager) closeWorkspace(id string, force, keepUnsaved bool) error {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[id]
	w.mu.Unlock()
	if st == nil {
		return rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", id)
	}
	if (!force || keepUnsaved) && w.srv.apps.unsavedIn(id) {
		return busyError(reasonUnsaved)
	}
	if !force && len(w.running(id)) > 0 {
		return busyError("running")
	}
	w.closeLocked(id)
	return nil
}

// closeLocked は recomputeMu を持って呼ぶ。id のワークスペースのターミナルを全部終わらせ、ワークスペースを忘れて知らせる。
func (w *wsManager) closeLocked(id string) {
	w.srv.terms.closeWorkspace(id)
	w.srv.proxy.closeWorkspace(id)
	w.mu.Lock()
	var extras []extraPane
	if st := w.reg[id]; st != nil {
		extras = st.allExtras()
	}
	delete(w.reg, id)
	w.mu.Unlock()
	for _, e := range extras {
		w.srv.apps.close(e.ID)
	}
	w.recomputeLocked()
}

// rename は id のワークスペースにユーザーの名前をつける。空（前後の空白を除いて）なら外して、自動の名前に戻す。
// 名前は保存し（persist）、引き継ぎでも渡す。長さと文字の決まりはペインの名前と同じ（cleanPaneName）。
func (w *wsManager) rename(id, name string) *rpc.Error {
	name, err := cleanPaneName(name)
	if err != nil {
		e := rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
		// 理由は data にも載せる（GUI は文の中身でなく、これで言い換える）
		switch {
		case errors.Is(err, errNameTooLong):
			e.Data, _ = json.Marshal(map[string]any{"reason": "too_long", "max": maxPaneName})
		case errors.Is(err, errNameControl):
			e.Data, _ = json.Marshal(map[string]any{"reason": "control_character"})
		}
		return e
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[id]
	if st != nil {
		st.label = name
	}
	w.mu.Unlock()
	if st == nil {
		return rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", id)
	}
	w.recomputeLocked()
	return nil
}

// reasonUnsaved は、保存していないもののある App がいるので閉じなかった、busy の理由。
const reasonUnsaved = "unsaved"

func busyError(reason string) *rpc.Error {
	e := rpc.Errorf(rpc.CodeBusy, "not closed: %s", reason)
	e.Data, _ = json.Marshal(map[string]any{"reason": reason})
	return e
}

// workspaceRequest は workspace.* のうち返事のあるもの。
func (ss *session) workspaceRequest(req *rpc.Message) (res any, err error, handled bool) {
	switch req.Method {
	case "workspace.list", "workspace.create", "workspace.close", "workspace.focus", "workspace.rename", "pane.focus", "pane.cwd":
	default:
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	w := ss.srv.ws
	switch req.Method {
	case "workspace.list":
		l, f := w.snapshot()
		var focus any
		if f != "" {
			focus = f
		}
		return map[string]any{"workspaces": l, "focus": focus}, nil, true
	case "workspace.create":
		var cp struct {
			Dir string `json:"dir"`
			// From は、今のタブ（ワークスペースの id）。そのフォーカスしているペインの cwd で始める（#550。dir より先に使う）
			From string `json:"from"`
			// StartDir・Shell は、Window が手元の設定から渡す、マシンの始めのフォルダとシェル（shell.go。#485）
			StartDir string `json:"startDir"`
			Shell    string `json:"shell"`
			// RequireDir は、dir のフォルダでだけ始める指定（#607。使えなければ断る。CapCreateRequireDir）
			RequireDir bool `json:"requireDir"`
			// Argv・Env・Name は kisui pane open（#343）：最初のターミナルで動かすコマンドと、そのペインの名前
			Argv []string `json:"argv"`
			Env  []string `json:"env"`
			Name string   `json:"name"`
			// CloseOnExit は、argv のコマンドが終わったらペインを閉じる指定（Workspace context のメモを書くエディタ。CapCreateCloseOnExit）。
			// 無ければ kisui pane open と同じに、終わってもペインを残す
			CloseOnExit bool `json:"closeOnExit"`
			// Ancestry は、kisui pane open を打ったペインの系譜（pane.open・pane.relay で serve が Window に渡したものを、Window がそのまま返す）
			Ancestry []paneOrigin `json:"ancestry"`
		}
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &cp) // 形が違えば dir 無し（start_dir）
		}
		id, termID, err := w.create(cp.From, cp.Dir, cp.StartDir, cp.RequireDir, tabCommand{paneID: "", argv: cp.Argv, env: cp.Env, name: cp.Name, shell: cp.Shell, closeOnExit: cp.CloseOnExit, ancestors: w.srv.adoptLineage(cp.Ancestry)})
		if err != nil {
			return nil, err, true
		}
		return map[string]any{"id": id, "termId": termID}, nil, true
	}
	switch req.Method {
	case "pane.focus":
		res, err := ss.paneFocusRequest(req)
		return res, err, true
	case "pane.cwd":
		// ペインのシェルの今の cwd（#610。focus.go の cwdOf）
		var cp struct {
			WorkspaceID string `json:"workspaceId"`
			Pane        string `json:"pane"`
		}
		if err := json.Unmarshal(req.Params, &cp); err != nil || cp.WorkspaceID == "" {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "workspaceId is required"), true
		}
		d, cerr := w.cwdOf(cp.WorkspaceID, cp.Pane)
		if cerr != nil {
			return nil, cerr, true
		}
		return map[string]any{"cwd": d}, nil, true
	}
	if req.Method == "workspace.rename" {
		var rp struct {
			ID   string  `json:"id"`
			Name *string `json:"name"`
		}
		if err := json.Unmarshal(req.Params, &rp); err != nil || rp.ID == "" || rp.Name == nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "id and name are required"), true
		}
		if err := w.rename(rp.ID, *rp.Name); err != nil {
			return nil, err, true
		}
		return struct{}{}, nil, true
	}
	var p struct {
		ID    string `json:"id"`
		Force bool   `json:"force"`
		// KeepUnsaved は、Force でも、保存していないもののある App がいれば断る印
		KeepUnsaved bool `json:"keepUnsaved"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err), true
	}
	if req.Method == "workspace.close" {
		if err := w.closeWorkspace(p.ID, p.Force, p.KeepUnsaved); err != nil {
			return nil, err, true
		}
		return struct{}{}, nil, true
	}
	// workspace.focus。recompute と同じロックの中で、まだワークスペースがあるのを確かめてから移す。
	w.recomputeMu.Lock()
	w.mu.Lock()
	st := w.reg[p.ID]
	w.mu.Unlock()
	if st == nil {
		w.recomputeMu.Unlock()
		return nil, rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", p.ID), true
	}
	w.mu.Lock()
	w.focus = p.ID
	w.mu.Unlock()
	w.recomputeMu.Unlock()
	rev := ss.srv.bumpRev()
	return map[string]any{"rev": rev}, nil, true
}

func shjEq(a, b *paneShj) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Pane == b.Pane && a.Socket == b.Socket && a.PID == b.PID && a.File == b.File && diffEq(a.Diff, b.Diff) && a.wsID == b.wsID
}
