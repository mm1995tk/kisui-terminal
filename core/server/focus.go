package server

// フォーカスしているペイン（#550）。設計は docs/design/gui-protocol.md の「フォーカスしているペイン」。
//
// Window は、ターミナルのタブ（serve のワークスペース）ごとに、キーを向けているペインを pane.focus で知らせる。serve は
// ワークスペースごとに覚え（wsState.focus・focusTerm）、次の 2 つに使う。
//
//   - フォルダ（File tree の根・git の印・CHANGES・帯のブランチ名・名前の元）：フォーカスしているペインのシェルの cwd から
//     求める（buildWorkspaces）。ワークスペースの値としては持たない。
//   - 新しいシェルを始めるフォルダ：頼んだペインのシェルの cwd（paneDir）。頼んだペインが分からないときに、
//     フォーカスしているペインの cwd を使う。
//
// ターミナルでないペイン（動画など）は cwd を持たないので、そこにフォーカスしている間は、その前にフォーカスしていた
// ターミナルのペイン（focusTerm）の cwd を使う。shj が開かせたペイン（動画・画像・PDF）なら、その shj が動いているペインの
// cwd を使う（開いた shj の連携に属する。#551）。
//
// サイドバーが相手にする shj（Workspace の primaryShj。primary.go）も、同じペイン（focusSource）から求める。そのペインに shj が
// いなければ、最後に相手にした shj（treeShj）のペインから、フォルダも shj も求める（#578）。

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// CapPaneFocus は session.hello の capabilities に入れる、pane.focus を受けられる印。Window はこれを見てから送る（古い serve には送らない）。
const CapPaneFocus = "pane.focus"

// CapPaneCwd は session.hello の capabilities に入れる、pane.cwd（ペインのシェルの今の cwd を答える。#610）を受けられる印。
// Window はこれを見てから送る（古い serve には送らない）。
const CapPaneCwd = "pane.cwd"

// focusSource は、ワークスペースのフォルダを求める元のターミナルの id。最後にフォーカスしていたターミナル focusTerm が
// あればそれ。無ければ（Window がまだ知らせていない・そのペインが閉じた）、terms（ターミナルのペイン。作った順）の最初のもの。
// どれもターミナルでなければ ""。isTerm は、id がこのワークスペースのターミナルか。
func focusSource(focusTerm string, terms []string, isTerm func(id string) bool) string {
	if isTerm(focusTerm) {
		return focusTerm
	}
	for _, id := range terms {
		if isTerm(id) {
			return id
		}
	}
	return ""
}

// readCwd はシェルの cwd を OS から読み、覚える（シェルが動いていて、読めたときだけ）。覚えている cwd を返す。
func (t *terminal) readCwd() string {
	cwd, _ := t.readCwdNow()
	return cwd
}

// readCwdNow は readCwd と同じに読んで覚え、覚えている cwd と、それが今の値と言えるか（now）を返す。
// now が false なのは、シェルが動いているのに、OS から読めなかったとき（返すのは、前に読めた値か、ペインを作ったときのフォルダ）。
// シェルが動いていないペイン（コマンドが終わっても残したペイン）は、最後の cwd がそのペインの値なので true。
func (t *terminal) readCwdNow() (cwd string, now bool) {
	t.mu.Lock()
	alive, pid, old := t.alive, t.pid, t.cwd
	t.mu.Unlock()
	if !alive {
		return old, true
	}
	cwd, err := shellCwd(pid)
	if err != nil || cwd == "" {
		return old, false
	}
	if cwd == old {
		return old, true
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	// 読んでいる間に term.restart で別のシェルになっていたら、そのシェルの始めのフォルダを上書きしない
	if t.pid == pid {
		t.cwd = cwd
	}
	return t.cwd, true
}

// focusTermOf は、ワークスペース wsID のフォーカスしているターミナルのペイン（focusSource）。ワークスペースが無ければ ok == false。
// ターミナルが 1 つも無ければ nil。
func (w *wsManager) focusTermOf(wsID string) (t *terminal, ok bool) {
	w.mu.Lock()
	st := w.reg[wsID]
	var focusTerm string
	var terms []string
	if st != nil {
		focusTerm = st.focusTerm
	}
	if x := w.list[wsID]; x != nil {
		terms = x.Terms
	}
	w.mu.Unlock()
	if st == nil {
		return nil, false
	}
	t, _ = w.termIn(wsID, focusSource(focusTerm, terms, func(id string) bool {
		_, ok := w.termIn(wsID, id)
		return ok
	}))
	return t, true
}

// termIn は、ワークスペース wsID のターミナル id。無いか、別のワークスペースのものなら ok == false。
func (w *wsManager) termIn(wsID, id string) (*terminal, bool) {
	if id == "" {
		return nil, false
	}
	t, err := w.srv.terms.get(id)
	if err != nil {
		return nil, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.wsID != wsID {
		return nil, false
	}
	return t, true
}

// paneDir は、ワークスペース wsID で新しいシェルを始めるフォルダ：頼んだペイン pane のシェルの今の cwd（paneCwd）。
// それが使えなければ start_dir。ワークスペースが無ければ ok == false。
func (w *wsManager) paneDir(wsID, pane string) (dir string, ok bool) {
	if !w.has(wsID) {
		return "", false
	}
	if d := w.paneCwd(wsID, pane); d != "" {
		return d, true
	}
	return w.startDir(), true
}

// paneCwd は、ワークスペース wsID のペイン pane のシェルの今の cwd（OS から読み直す）。pane がターミナルでない（動画など）・
// 無い（空も）・その cwd のフォルダがもう無いときは、フォーカスしているペイン（focusTermOf）の cwd。
// それも使えない・ワークスペースが無いときは ""。
func (w *wsManager) paneCwd(wsID, pane string) string {
	focused, ok := w.focusTermOf(wsID)
	if !ok {
		return ""
	}
	asked, _ := w.termIn(wsID, pane)
	for _, t := range []*terminal{asked, focused} {
		if t == nil {
			continue
		}
		d := t.readCwd()
		if fi, err := os.Stat(d); d != "" && err == nil && fi.IsDir() {
			return d
		}
	}
	return ""
}

// cwdOf は pane.cwd（#610）。ワークスペース wsID のペイン pane のシェルの今の cwd（OS から読み直す）。pane が空なら、
// フォーカスしているターミナルのペイン（focusTermOf）。paneCwd と違い、頼んだペインのほかのペインの cwd では答えない
// （Window が、答えを Workspace context に登録するため。違うペインのフォルダを登録させない）。
// ワークスペースが無い・pane がそのワークスペースのターミナルでない・cwd が分からなければ not_found。
// シェルが動いているのに今読めなかったときも not_found（前に読めた古い値を、今のフォルダとして登録させない）。
func (w *wsManager) cwdOf(wsID, pane string) (string, *rpc.Error) {
	focused, ok := w.focusTermOf(wsID)
	if !ok {
		return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	t := focused
	if pane != "" {
		if t, ok = w.termIn(wsID, pane); !ok {
			return "", rpc.Errorf(rpc.CodeNotFound, "no such terminal pane: %s", pane)
		}
	}
	if t == nil {
		return "", rpc.Errorf(rpc.CodeNotFound, "no terminal pane in the workspace: %s", wsID)
	}
	d, now := t.readCwdNow()
	if d == "" || !now {
		return "", rpc.Errorf(rpc.CodeNotFound, "the working directory of the pane is unknown: %s", t.id)
	}
	return d, nil
}

// focusPane は pane.focus。ワークスペース wsID のフォーカスしているペインを pane にする。pane がターミナルなら、
// フォルダもそのペインの cwd から求めるようになる（変われば workspace.changed で知らせる）。
func (w *wsManager) focusPane(wsID, pane string) *rpc.Error {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	t, isTerm := w.termIn(wsID, pane)
	if isTerm {
		t.readCwd() // 移った先のフォルダを、次の見回り（poll）を待たずに出す
	}
	w.mu.Lock()
	st := w.reg[wsID]
	if st == nil {
		w.mu.Unlock()
		return rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	if !isTerm && !st.hasExtra(pane) {
		w.mu.Unlock()
		return rpc.Errorf(rpc.CodeNotFound, "no such pane: %s", pane)
	}
	// フォルダと shj を求める元のターミナル：ターミナルならそのペイン。shj が開かせたペインなら、その shj のペイン。
	// それ以外のターミナルでないペインは、前のまま
	src := ""
	if isTerm {
		src = pane
	} else if c := st.extraOpener(pane); c != nil {
		src = c.Pane
	}
	same := st.focus == pane && (src == "" || st.focusTerm == src)
	st.focus = pane
	if src != "" {
		st.focusTerm = src
	}
	w.mu.Unlock()
	if !same {
		w.recomputeLocked()
	}
	return nil
}

// hasExtra は、id がこのワークスペースのターミナルでないペインか。w.mu を持って呼ぶ。
func (st *wsState) hasExtra(id string) bool {
	return slices.ContainsFunc(st.allExtras(), func(e extraPane) bool { return e.ID == id })
}

// paneFocusRequest は Window の pane.focus {workspaceId, pane} → {}。
func (ss *session) paneFocusRequest(req *rpc.Message) (any, error) {
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		Pane        string `json:"pane"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil || p.WorkspaceID == "" || p.Pane == "" {
		return nil, rpc.Errorf(rpc.CodeInvalidParams, "workspaceId and pane are required")
	}
	if err := ss.srv.ws.focusPane(p.WorkspaceID, p.Pane); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
