// Package workspace は、`kisui serve` が持つワークスペースとペインの表。serve（app/core/server）は知らず、使うものは Deps が全部。
package workspace

// ワークスペース。設計は docs/design/gui-protocol.md の「ワークスペース」。
//
// ワークスペースは作業の単位で、フォルダとは 1 対 1 ではない。workspace.create で作り、workspace.close か、
// 最後のターミナルのペインが閉じたとき（シェルが終わった・閉じた。ProgramExited・CloseTerminal）に消える。
// ワークスペースのターミナルは、どれも閉じられ、終われば閉じる。
//
// フォルダ（帯の名前・ブランチの元）は、ワークスペースの値としては持たない（#550）。フォーカスしているペイン
// （Window が pane.focus で知らせる。focus.go）のシェルの cwd から、一覧を作り直すたび（Recompute）に求める。
// シェルの cwd は 1 秒に 1 回読む（poll）。フォーカスを移すか、そのペインが別のプロジェクトへ cd すると、フォルダが切り替わる。

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
)

// Info は workspace.list などで GUI に渡すワークスペース。
// folder・kind・name は、フォルダ未定のあいだ null。
type Info struct {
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
	// Extras はターミナルでない欄（欄の中の kisui open が開かせた動画など。docs/design/gui-protocol.md）。
	Extras []Extra `json:"extras"`
	// Titles は欄の名前（kisui pane title。欄の id -> 名前）。名前のある欄だけ入る
	Titles map[string]string `json:"titles,omitempty"`
	// Places は、足した欄を Window がどこに置くか（欄の id -> 場所。place.go）。場所の決まっている欄だけ入る
	Places map[string]Place `json:"places,omitempty"`
	// Layout は、欄の並びを serve が持っていた版が残した分割の木（place.go の oldLayout）。無ければ省く
	Layout json.RawMessage `json:"layout,omitempty"`

	root string // Folder の値。未定なら ""
	seq  int    // 作った順
	// cwds は、ターミナルの id -> そのシェルの最後の cwd（ワークスペースの保存に使う。store.go）
	cwds map[string]string
	// from は、フォルダ（Folder）を求めた元のパス。分からなければ ""
	from string
}

// wsState はワークスペースの、ターミナルから導けない部分。
type wsState struct {
	id    string
	seq   int
	label string // ユーザーがつけた名前（workspace.rename）。無ければ ""。w.mu で守る
	shell string // Window が最後に渡したシェル（書いた形のまま。shell.go）。無ければ ""。w.mu で守る
	gws   GwsRef // このタブが入っている、Window のワークスペース（Window が最後に知らせたもの。gws.go）。知らされていなければ空。w.mu で守る
	// focus は Window が最後に知らせた、フォーカスしているペインの id（pane.focus。focus.go）。知らされていなければ ""。w.mu で守る
	focus string
	// focusTerm は、最後にフォーカスしていたターミナルのペインの id。フォルダはこのペインの cwd から求める
	// （ターミナルでないペインにフォーカスしている間も、その前のターミナルのまま）。無ければ ""。w.mu で守る
	focusTerm string
	// folder は、フォルダを求める元の、最後に分かっていたパス。ターミナルが 1 つも無い間に使う（bare.go）。分からなければ ""。w.mu で守る
	folder string
	extras []Extra          // 欄の中から（kisui open で）開いた、ターミナルでない欄。w.mu で守る。閉じるまで残る
	places map[string]Place // 足した欄を Window がどこに置くか（Info.Places）。w.mu で守る。無くなった欄の分は Recompute が忘れる
	layout json.RawMessage  // 並びを serve が持っていた版が残した分割の木（Info.Layout）。作ったあとは変えない
}

// newWSState は、ペインの無いワークスペース。
func newWSState(id string, seq int, label, shell string) *wsState {
	return &wsState{
		id:        id,
		seq:       seq,
		label:     label,
		shell:     shell,
		gws:       GwsRef{ID: "", Name: ""},
		focus:     "",
		focusTerm: "",
		folder:    "",
		extras:    nil,
		places:    nil,
		layout:    nil,
	}
}

// Manager は、ワークスペースの表の持ち主。Server は知らない：使うものは Deps（deps.go）が全部。
type Manager struct {
	deps Deps

	// recomputeMu は Recompute 全体と、フォルダの切り替え・閉じる・フォーカスを 1 つずつにする（通知の順序を保つ）。
	recomputeMu sync.Mutex

	mu        sync.Mutex
	home      string
	reg       map[string]*wsState // id -> ワークスペース
	next      int
	nextExtra int              // ターミナルでない欄の id の連番
	list      map[string]*Info // 前回の Recompute の結果
	focus     string           // フォーカスしているワークスペースの id。無ければ ""
	restoring bool             // restore の途中（persist は書かない）
	saved     []byte           // persist が最後に書いた内容
	// savedExtras は、persist が最後に書いた、ターミナルでないペインのファイルの内容（extra_store.go）。ファイルが無ければ nil
	savedExtras []byte
}

func New(deps Deps) *Manager {
	home, _ := os.UserHomeDir()
	return &Manager{
		deps:        deps,
		home:        NormalizePath(home),
		reg:         map[string]*wsState{},
		list:        map[string]*Info{},
		recomputeMu: sync.Mutex{},
		mu:          sync.Mutex{},
		next:        0,
		nextExtra:   0,
		focus:       "",
		restoring:   false,
		saved:       nil,
		savedExtras: nil,
	}
}

// StartDir は新しいワークスペースの最初のターミナルが始まるフォルダ（[server] start_dir、無ければ ~）。
// [server] は、呼ばれるたびに読み直す（app/core/server/shell.go の machineDefaults）。
func (w *Manager) StartDir() string {
	if d := w.deps.DefaultDir(); d != "" {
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

// Snapshot は今のワークスペースの一覧（作った順）と focus。
func (w *Manager) Snapshot() ([]*Info, string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]*Info, 0, len(w.list))
	for _, x := range w.list {
		out = append(out, x)
	}
	sortWS(out)
	return out, w.focus
}

func (w *Manager) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.reg)
}

// Has は id のワークスペースがあるか。
func (w *Manager) Has(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.reg[id] != nil
}

// FocusOn は workspace.focus。Recompute と同じロックの中で、まだワークスペースがあるのを確かめてから移す。無ければ false。
func (w *Manager) FocusOn(id string) bool {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.reg[id] == nil {
		return false
	}
	w.focus = id
	return true
}

// Tab は、kisui pane list に出す、ワークスペース 1 つのこと。
type wsTab struct {
	Seq  int
	Name string
	Gws  GwsRef
}

// Tabs は、ワークスペースの id ごとの Tab。
func (w *Manager) Tabs() map[string]wsTab {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make(map[string]wsTab, len(w.reg))
	for id, st := range w.reg {
		name := st.label
		// 名前をつけていないタブは、フォルダの名前（フォーカスしているペインの cwd から求めたもの。Window の帯と同じ）
		if x := w.list[id]; name == "" && x != nil && x.Name != nil {
			name = *x.Name
		}
		out[id] = wsTab{Seq: st.seq, Name: name, Gws: st.gws}
	}
	return out
}

// PlacedExtra は、ワークスペース wsID の、自分の場所を持つ、ターミナルでない欄。
type placedExtra struct {
	Extra

	WorkspaceID string
}

// PlacedExtras は、自分の場所を持つ、ターミナルでない欄の全部（ターミナルの場所に出しているもの（Over）を除く）。
func (w *Manager) PlacedExtras() []placedExtra {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []placedExtra
	for id, st := range w.reg {
		for _, e := range st.extras {
			if e.Over == "" {
				out = append(out, placedExtra{Extra: e, WorkspaceID: id})
			}
		}
	}
	return out
}

// Create はワークスペースを作り、最初のターミナルを、ワークスペース from のフォーカスしているペインのシェルの cwd
// （Window が、今のタブから新しいタブを作るときに渡す。focus.go の paneCwd）で始める。from が無い・その cwd が使えないときは
// dir（絶対パスのフォルダ）、dir が無い・フォルダでないときは、Window が渡したマシンの始めのフォルダ startDir（shell.go）、
// それも使えなければ start_dir。
// フォルダは、そのシェルの cwd から求まる（プロジェクトの中ならそのルート、~ なら ~）。
// cmd は、最初のターミナルでシェルの代わりに動かすコマンドと、そのペインの名前（kisui pane open。#343）、Window が渡したシェル。
// コマンドを動かすペインは、終わっても閉じない（Pane.keepOnExit）。cmd.closeOnExit なら、シェルと同じに終われば閉じる。
// 名前はほかのペインと重なれば、ワークスペースを作らずに断る（kisui pane split --name と同じ決まり）。
// シェルが使えなければ、ワークスペースを作らずに断る。
//
// requireDir（Workspace context のパスを開くとき。#607）なら、dir のフォルダでだけ始める：dir の ~ と ~/x をこのマシンのホームに直し、
// 絶対パスのフォルダでなければ、ワークスペースを作らずに断る（ほかのフォルダでは始めない。from と startDir は使わない。shell.go の RequiredDir）。
func (w *Manager) Create(from, dir, startDir string, requireDir bool, cmd TabCommand) (id, termID string, err error) {
	env, err := ValidCommand(cmd.Argv, cmd.Env)
	if err != nil {
		return "", "", rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	if requireDir {
		d, derr := RequiredDir(dir)
		if derr != nil {
			return "", "", derr
		}
		dir = d
	}
	if _, err := w.deps.Shells.AskedShell(cmd.Shell); err != nil {
		return "", "", err
	}
	name, err := CleanPaneName(cmd.Name)
	if err != nil {
		return "", "", rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	// 名前が重ならないことを確かめてから、その名前で作るまでの間、ほかのペインに名前を取らせない（nameMu は recomputeMu より先に取る）
	panes := w.deps.Panes
	panes.nameMu.Lock()
	defer panes.nameMu.Unlock()
	if err := panes.checkNameLocked(name, ""); err != nil {
		return "", "", rpc.Errorf(rpc.CodeBusy, "%v", err)
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	if !requireDir {
		dir = w.firstDir(from, dir, startDir)
	}
	return w.createLocked(newWorkspaceID(), dir, "", TabCommand{PaneID: "", Argv: cmd.Argv, Env: env, Name: name, Shell: cmd.Shell, CloseOnExit: cmd.CloseOnExit, Ancestors: cmd.Ancestors})
}

// firstDir は、requireDir でないときに、最初のターミナルを始めるフォルダを決める（recomputeMu を持って呼ぶ）。
// 順は、from のフォーカスしているペインのシェルの cwd → dir（絶対パスのフォルダのとき）→ startDir → start_dir。
// requireDir のときは通さない（RequiredDir が確かめたフォルダのほかでは始めないため）。
func (w *Manager) firstDir(from, dir, startDir string) string {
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
	return w.StartDir()
}

// TabCommand は、新しいワークスペースの最初のターミナルで動かすコマンド（空ならシェル）と、その環境変数（"NAME=value"）・名前、
// ワークスペースが覚えるシェル（Window が渡したもの。書いた形のまま。空なら無し）。
type TabCommand struct {
	// PaneID は、最初のターミナルの id（止まった serve のワークスペースを作り直すとき。PaneStart.id）。空なら新しい番号を振る
	PaneID    string
	Argv, Env []string
	Name      string
	Shell     string
	// CloseOnExit なら、argv のコマンドが終わったらペインを閉じる（keepOnExit を付けない。Workspace context のメモを書くエディタ）
	CloseOnExit bool
	// Ancestors は、このタブを作らせたペインの系譜（kisui pane open。app/core/server/internal/commands/reach.go）。Window の操作で作ったタブは空
	Ancestors []Origin
}

// createLocked は recomputeMu を持って呼ぶ（cmd.name があれば nameMu も。名前は確かめておく）。wsID のワークスペースを作り、
// 最初のターミナルを dir で始める。cmd.argv（kisui pane open のコマンド）があれば、そのペインは終わっても閉じない（keepOnExit）。
// cmd.closeOnExit なら印を付けず、シェルと同じに、終われば閉じる。
func (w *Manager) createLocked(wsID, dir, label string, cmd TabCommand) (id, termID string, err error) {
	w.mu.Lock()
	w.next++
	st := newWSState(wsID, w.next, label, cmd.Shell)
	w.mu.Unlock()
	p, err := w.StartPane(PaneStart{ID: cmd.PaneID, Cols: startCols, Rows: startRows, Dir: dir, Shell: w.deps.Shells.RememberedShell(cmd.Shell), Env: cmd.Env, WorkspaceID: st.id, KeepOnExit: len(cmd.Argv) > 0 && !cmd.CloseOnExit, Argv: cmd.Argv, Name: cmd.Name, Ancestors: cmd.Ancestors, Proxy: false})
	if err != nil {
		return "", "", err
	}
	w.mu.Lock()
	w.reg[st.id] = st
	w.mu.Unlock()
	w.recomputeLocked()
	return st.id, p.ID, nil
}

// ProgramExited は、ペイン id の中の old のプロセスが終わったときに呼ぶ。どのペインも同じ扱いで、次のどれかをする（#552）。
//
//   - kisui pane open のコマンドのペイン（Pane.keepOnExit）は閉じない。ペインは出力と一緒に残り、
//     term.restart でシェルを始められる（エージェントが kisui pane read で結果を読めるように）。
//   - 同じワークスペースにほかのペイン（ターミナルでも、画像や App でも）があれば、終わったペインだけを閉じる（term.close と同じ）。
//   - ワークスペースの最後のペインだったら、ワークスペースを閉じる（workspace.close と同じ。画面ではターミナルのタブが
//     閉じる。#453）。
//
// GUI がつながっていない間に終わっても serve が閉じるので、つなぎ直した GUI にも、起動し直した serve
// （workspaces.json）にも、終わったペインは戻らない。
func (w *Manager) ProgramExited(id string, old *apphost.Program) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	// ワークスペースを閉じている途中などで、すでに外されたペインのときは何もしない
	p, err := w.deps.Panes.Get(id)
	if err != nil || p.Prog != old {
		return
	}
	// alive: 終わったあと、ここに来る前に term.restart で新しいシェルが始まっていた（restart は alive にしてから印を外すので、
	// 印を先に見る）
	if p.Keeps() || old.State().Alive {
		return
	}
	// serve を止めている途中（shutdown がシェルを終わらせた）なら何もしない。ここで閉じると、次の起動で作り直す
	// ワークスペースの一覧（workspaces.json）から消えてしまう
	if w.deps.Panes.stopping() {
		return
	}
	if wsID, closed := w.closeTerminalLocked(p); closed {
		w.deps.Log.Info("workspace closed: its last pane exited", "workspace", wsID, "termId", id)
	}
}

// CloseTerminal はターミナル id のペインを閉じる（term.close・kisui pane close）。
// どのペインも閉じられる。ワークスペースの最後のペインを閉じたら、ワークスペースも閉じる。もう無ければ何もしない。
func (w *Manager) CloseTerminal(id string) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	p, err := w.deps.Panes.Get(id)
	if err != nil {
		return // もう無い
	}
	w.closeTerminalLocked(p)
}

// closeTerminalLocked は recomputeMu を持って呼ぶ。ペイン p のターミナルを終わらせて忘れ、一覧を作り直す。p がワークスペースの
// 最後のペインだったら、ワークスペースごと閉じて wsClosed == true。
//
// ターミナルの無いタブを扱えない（古い）Window がつながっている間は、最後のターミナルを閉じると、ほかのペインがあっても
// ワークスペースごと閉じる。ただし、保存していないもののある App がいれば、閉じずに、同じ場所で新しいシェルを始める（replaceShell）。
// 始められないときと、そうして始めたシェルがまた終わったときは、p を残す（keepEnded。すぐに終わるシェルを、始め直し続けないため）。
func (w *Manager) closeTerminalLocked(p *Pane) (wsID string, wsClosed bool) {
	wsID = p.WorkspaceID
	p.mu.Lock()
	again := p.standIn && !p.keepOnExit
	p.mu.Unlock()
	again = again && !p.Prog.State().Alive
	last := w.Has(wsID) && !slices.ContainsFunc(w.deps.Panes.in(wsID), func(o *Pane) bool { return o != p })
	switch {
	case !last:
	case w.deps.Window.WindowTakesBare():
		if !w.hasExtraBeside(wsID, p.ID) {
			w.closeLocked(wsID)
			return wsID, true
		}
		w.rememberFolder(wsID, p.Prog.State().Folder)
	case !w.loses(wsID, apphost.LosesUnsaved):
		w.closeLocked(wsID)
		return wsID, true
	default:
		if again || !w.replaceShell(p) {
			w.keepEnded(p)
			return wsID, false
		}
	}
	w.deps.Contents.DropPane(p.ID)
	w.closeOver(p.ID)
	w.recomputeLocked()
	return wsID, false
}

// keepEnded は recomputeMu を持って呼ぶ。ペイン p のプロセスを終わらせ（もう終わっていればそのまま）、ペインを出力と一緒に
// 残す。シェルは term.restart で始められる。
func (w *Manager) keepEnded(p *Pane) {
	p.SetKeep(true)
	if p.Prog.State().Alive {
		p.Prog.End()
	}
}

// replaceShell は recomputeMu を持って呼ぶ。ペイン p の代わりのシェルを、p の最後の cwd で、p と同じ場所に始める。
// 始められなければ false。
func (w *Manager) replaceShell(p *Pane) bool {
	wsID, st := p.WorkspaceID, p.Prog.State()
	dir := st.Folder
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		dir = w.StartDir()
	}
	cols, rows := p.Size()
	n, err := w.StartPane(PaneStart{
		ID: "", Cols: cols, Rows: rows, Dir: dir, Shell: "", Env: nil, WorkspaceID: wsID, Argv: nil, KeepOnExit: false, Name: "", Ancestors: nil, Proxy: false,
	})
	if err != nil {
		w.deps.Log.Warn("start a shell beside an app with unsaved changes", "workspace", wsID, "err", err)
		return false
	}
	n.mu.Lock() // もう終わっていても、ProgramExited は recomputeMu を待つので、この印を見る
	n.standIn = true
	n.mu.Unlock()
	w.placePane(wsID, n.ID, Place{Target: "", Dir: "", Replaces: p.ID})
	return true
}

// Recompute は reg と生きているターミナルからワークスペースの一覧を作り直し、前回との差を workspace.changed で通知する。
func (w *Manager) Recompute() {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.recomputeLocked()
}

// recomputeLocked は recomputeMu を持って呼ぶ。
func (w *Manager) recomputeLocked() {
	panes := w.deps.Panes.All()
	w.mu.Lock()
	states := make([]*wsState, 0, len(w.reg))
	for _, st := range w.reg {
		c := *st
		c.extras = slices.Clone(c.extras)
		c.places = maps.Clone(c.places)
		states = append(states, &c)
	}
	w.mu.Unlock()
	for _, st := range states {
		if d := w.extraFolder(st.extras, st.focus); d != "" {
			st.folder = d // ターミナルがあれば使われない（fillFolder）
		}
	}
	next := buildWorkspaces(states, panes, w.home)
	w.mu.Lock()
	for id, x := range next {
		if st := w.reg[id]; st != nil {
			maps.DeleteFunc(st.places, func(id string, _ Place) bool { return !x.hasPane(id) })
			// 無くなったペインのフォーカスは忘れる（次に知らされるまで、focusSource が代わりのペインを選ぶ）
			st.focus = x.Focused
			if x.from != "" {
				st.folder = x.from
			}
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
	if p := changedParams(added, updated, removed); p != nil {
		w.deps.Window.NotifyOwner("workspace.changed", p)
	}
	w.persist()
}

// buildWorkspaces はワークスペースの一覧を作る。ターミナルは属するワークスペースごとにまとめる（作った順）。
// フォルダ（Folder・Kind・Name・Branch）は、フォーカスしているペインのシェルの cwd から、最後に fillFolder が求める。
func buildWorkspaces(states []*wsState, panes []*Pane, home string) map[string]*Info {
	next := map[string]*Info{}
	for _, st := range states {
		x := &Info{
			ID:      st.id,
			Terms:   []string{},
			Extras:  []Extra{},
			seq:     st.seq,
			Label:   st.label,
			cwds:    map[string]string{},
			Folder:  nil,
			Kind:    nil,
			Name:    nil,
			Display: "",
			Branch:  "",
			Sha:     "",
			Focused: "",
			Titles:  nil,
			Places:  nil,
			Layout:  st.layout,
			root:    "",
			from:    "",
		}
		x.Extras = append(x.Extras, st.extras...)
		// 開いた順（id の番号の順）に並べる
		slices.SortStableFunc(x.Extras, func(a, b Extra) int { return ExtraIDNum(a.ID) - ExtraIDNum(b.ID) })
		next[st.id] = x
	}
	for _, p := range panes {
		tid, name, cwd := p.ID, p.Name(), p.Prog.State().Folder
		x := next[p.WorkspaceID]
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
		slices.SortFunc(x.Terms, func(a, b string) int { return TermIDNum(a) - TermIDNum(b) })
	}
	for _, st := range states {
		x := next[st.id]
		for id, p := range st.places {
			if x.hasPane(id) {
				if x.Places == nil {
					x.Places = map[string]Place{}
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
func (x *Info) hasPane(id string) bool {
	return slices.Contains(x.Terms, id) || slices.ContainsFunc(x.Extras, func(e Extra) bool { return e.ID == id })
}

// fillFolder は、一覧のワークスペース x（ペインは入れてある）に、フォーカスしているペイン（Focused）と、
// そのペイン（focusSource）のシェルの cwd から求めたフォルダ（Folder・Kind・Name・Display・Branch・Sha）を入れる。
// ターミナルが 1 つも無ければ、cwd の代わりに st.folder を使う。どれも分からなければ、フォルダは未定のまま。
func fillFolder(x *Info, st *wsState, home string) {
	if x.hasPane(st.focus) {
		x.Focused = st.focus
	}
	isTerm := func(id string) bool { _, ok := x.cwds[id]; return ok }
	cwd := x.cwds[focusSource(st.focusTerm, x.Terms, isTerm)]
	if len(x.Terms) == 0 {
		cwd = st.folder
	}
	x.from = cwd
	root, kind, ok := findRoot(NormalizePath(cwd), home)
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
func diffWorkspaces(prev, next map[string]*Info) (added, updated []*Info, removed []string) {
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
func changedParams(added, updated []*Info, removed []string) map[string]any {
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

func sortWS(l []*Info) { sort.Slice(l, func(i, j int) bool { return l[i].seq < l[j].seq }) }

func wsEqual(a, b *Info) bool {
	return a.root == b.root && a.Focused == b.Focused && a.Label == b.Label && ptrEq(a.Kind, b.Kind) && a.Branch == b.Branch && a.Sha == b.Sha &&
		slices.Equal(a.Terms, b.Terms) && slices.EqualFunc(a.Extras, b.Extras, sameExtra) && maps.Equal(a.Titles, b.Titles) && maps.Equal(a.Places, b.Places) && bytes.Equal(a.Layout, b.Layout)
}

// sameExtra は、同じ欄か。欄の中身は、足したあとは変わらない（開き直すと、id も替わる）。
func sameExtra(a, b Extra) bool { return a.ID == b.ID }

func ptrEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// Watch は cwd を 1 秒に 1 回（Options.CwdInterval）読む。done が閉じるまで。
func (w *Manager) Watch(done <-chan struct{}) {
	iv := w.deps.CwdInterval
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
			w.deps.Serving.WhileServing(w.poll)
		}
	}
}

// poll は全ターミナルの cwd を読み、一覧を作り直す（Recompute）。フォルダは、フォーカスしているペインの cwd から
// Recompute が求めるので、cwd やブランチが変わっていれば、ここで workspace.changed になる。
func (w *Manager) poll() {
	for _, p := range w.deps.Panes.All() {
		p.Prog.ReadFolder()
	}
	w.Recompute()
}

// CloseWorkspace は workspace.close。force でなければ、プログラムが動いているときに断る。保存していないもののある App がいれば、
// force でも、keepUnsaved なら断る。
func (w *Manager) CloseWorkspace(id string, force, keepUnsaved bool) error {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[id]
	w.mu.Unlock()
	if st == nil {
		return rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", id)
	}
	if (!force || keepUnsaved) && w.loses(id, apphost.LosesUnsaved) {
		return BusyError(ReasonUnsaved)
	}
	if !force && w.loses(id, apphost.LosesRunning) {
		return BusyError(ReasonRunning)
	}
	w.closeLocked(id)
	return nil
}

// CloseCheck は workspace.closeCheck。閉じずに、今 workspace.close（force なし）を送ったら断る理由（ReasonUnsaved・ReasonRunning）を返す。
// 閉じられるなら空。人に 1 回だけ、何が終わるかを見せて確かめるために使う。
func (w *Manager) CloseCheck(id string) (string, error) {
	if !w.Has(id) {
		return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", id)
	}
	switch {
	case w.loses(id, apphost.LosesUnsaved):
		return ReasonUnsaved, nil
	case w.loses(id, apphost.LosesRunning):
		return ReasonRunning, nil
	}
	return "", nil
}

// closeLocked は recomputeMu を持って呼ぶ。id のワークスペースのターミナルを全部終わらせ、ワークスペースを忘れて知らせる。
func (w *Manager) closeLocked(id string) {
	w.deps.Contents.ReleaseWorkspace(id)
	w.mu.Lock()
	var extras []Extra
	if st := w.reg[id]; st != nil {
		extras = st.extras
	}
	delete(w.reg, id)
	w.mu.Unlock()
	for _, e := range extras {
		w.deps.Contents.ProgramOf(e).Discard()
	}
	w.recomputeLocked()
}

// Rename は id のワークスペースにユーザーの名前をつける。空（前後の空白を除いて）なら外して、自動の名前に戻す。
// 名前は保存し（persist）、引き継ぎでも渡す。長さと文字の決まりはペインの名前と同じ（CleanPaneName）。
func (w *Manager) Rename(id, name string) *rpc.Error {
	name, err := CleanPaneName(name)
	if err != nil {
		e := rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
		// 理由は data にも載せる（GUI は文の中身でなく、これで言い換える）
		switch {
		case errors.Is(err, errNameTooLong):
			e.Data, _ = json.Marshal(map[string]any{"reason": "too_long", "max": MaxPaneName})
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

// 閉じなかった busy の理由（GUI の features/sessions/closing.ts の CloseRefusal）。
const (
	// ReasonUnsaved は、保存していないもののある App がいる
	ReasonUnsaved = "unsaved"
	// ReasonRunning は、シェルのほかにプログラムが動いている
	ReasonRunning = apphost.ReasonRunning
)

func BusyError(reason string) *rpc.Error {
	e := rpc.Errorf(rpc.CodeBusy, "not closed: %s", reason)
	e.Data, _ = json.Marshal(map[string]any{"reason": reason})
	return e
}

// ErrPaneUnsaved は、保存していないものがあるので閉じるのを断る理由（errors.Is で見分けられる）。
var ErrPaneUnsaved = errors.New("the app shown in the pane has unsaved changes")

// ClosePane は kisui pane close。どのペインも閉じる（GUI の term.close と同じ。タブの最後のペインなら、タブも閉じる）。ただし、
// 中の App か、その場所に出している App に保存していないものがあれば、断る（App も一緒に終わるため）。
func (w *Manager) ClosePane(wsID, id string, prog *apphost.Program) error {
	if prog.State().Loses == apphost.LosesUnsaved || w.coverUnsaved(id) {
		return fmt.Errorf("%w: %s", ErrPaneUnsaved, id)
	}
	// workspace.changed で GUI に届き、ペインが消える
	if _, err := w.deps.Panes.Get(id); err == nil {
		w.CloseTerminal(id)
	} else {
		w.CloseExtra(wsID, id)
	}
	return nil
}

// programsIn は、ワークスペース wsID の全部のペイン（ターミナルでない欄も）の中で動くもの。
func (w *Manager) programsIn(wsID string) []*apphost.Program {
	var out []*apphost.Program
	for _, p := range w.deps.Panes.in(wsID) {
		out = append(out, p.Prog)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if st := w.reg[wsID]; st != nil {
		for _, e := range st.extras {
			out = append(out, w.deps.Contents.ProgramOf(e))
		}
	}
	return out
}

// loses は、ワークスペース wsID を閉じると what を失うか。
func (w *Manager) loses(wsID string, what apphost.Loss) bool {
	for _, p := range w.programsIn(wsID) {
		if p.State().Loses == what {
			return true
		}
	}
	return false
}
