package workspace

// フォーカスしているペイン（#550）。設計は docs/design/gui-protocol.md の「フォーカスしているペイン」。
//
// Window は、ターミナルのタブ（serve のワークスペース）ごとに、キーを向けているペインを pane.focus で知らせる。serve は
// ワークスペースごとに覚え（wsState.focus・focusTerm）、次の 2 つに使う。
//
//   - フォルダ（帯の名前・ブランチの元）：フォーカスしているペインのシェルの cwd から
//     求める（buildWorkspaces）。ワークスペースの値としては持たない。
//   - 新しいシェルを始めるフォルダ：頼んだペインのシェルの cwd（PaneDir）。頼んだペインが分からないときに、
//     フォーカスしているペインの cwd を使う。
//
// ターミナルでないペイン（動画など）は cwd を持たないので、そこにフォーカスしている間は、その前にフォーカスしていた
// ターミナルのペイン（focusTerm）の cwd を使う。ターミナルが 1 つも無いタブのフォルダは bare.go。

import (
	"os"
	"slices"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
)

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

// focusTermOf は、ワークスペース wsID のフォーカスしているターミナルのペイン（focusSource）。ワークスペースが無ければ ok == false。
// ターミナルが 1 つも無ければ nil。
func (w *Manager) focusTermOf(wsID string) (p *Pane, ok bool) {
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
	p, _ = w.termIn(wsID, focusSource(focusTerm, terms, func(id string) bool {
		_, ok := w.termIn(wsID, id)
		return ok
	}))
	return p, true
}

// termIn は、ワークスペース wsID のターミナルのペイン id。無いか、別のワークスペースのものなら ok == false。
func (w *Manager) termIn(wsID, id string) (*Pane, bool) {
	if id == "" {
		return nil, false
	}
	p, err := w.deps.Panes.Get(id)
	if err != nil || p.WorkspaceID != wsID {
		return nil, false
	}
	return p, true
}

// PaneDir は、ワークスペース wsID で新しいシェルを始めるフォルダ：頼んだペイン pane のシェルの今の cwd（paneCwd）。
// それが使えなければ start_dir。ワークスペースが無ければ ok == false。
func (w *Manager) PaneDir(wsID, pane string) (dir string, ok bool) {
	if !w.Has(wsID) {
		return "", false
	}
	if d := w.paneCwd(wsID, pane); d != "" {
		return d, true
	}
	return w.StartDir(), true
}

// paneCwd は、ワークスペース wsID のペイン id のシェルの今の cwd（OS から読み直す）。id のペインがターミナルでない（動画など）・
// 無い（空も）・その cwd のフォルダがもう無いときは、フォーカスしているペイン（focusTermOf）の cwd。
// ターミナルが 1 つも無ければ、bareFolder。どれも使えない・ワークスペースが無いときは ""。
func (w *Manager) paneCwd(wsID, id string) string {
	focused, ok := w.focusTermOf(wsID)
	if !ok {
		return ""
	}
	asked, _ := w.termIn(wsID, id)
	for _, p := range []*Pane{asked, focused} {
		if p == nil {
			continue
		}
		d, _ := p.Prog.ReadFolder()
		if fi, err := os.Stat(d); d != "" && err == nil && fi.IsDir() {
			return d
		}
	}
	if focused == nil {
		return w.bareFolder(wsID, id)
	}
	return ""
}

// CwdOf は pane.cwd（#610）。ワークスペース wsID のペイン pane のシェルの今の cwd（OS から読み直す）。pane が空なら、
// フォーカスしているターミナルのペイン（focusTermOf）。ターミナルが 1 つも無ければ、タブのフォルダ（bareFolder）。paneCwd と違い、頼んだペインのほかのペインの cwd では答えない
// （Window が、答えを Workspace context に登録するため。違うペインのフォルダを登録させない）。
// ワークスペースが無い・pane がそのワークスペースのターミナルでない・cwd が分からなければ not_found。
// シェルが動いているのに今読めなかったときも not_found（前に読めた古い値を、今のフォルダとして登録させない）。
func (w *Manager) CwdOf(wsID, pane string) (string, *rpc.Error) {
	focused, ok := w.focusTermOf(wsID)
	if !ok {
		return "", rpc.Errorf(rpc.CodeNotFound, "no such workspace: %s", wsID)
	}
	p := focused
	if pane != "" {
		if p, ok = w.termIn(wsID, pane); !ok {
			return "", rpc.Errorf(rpc.CodeNotFound, "no such terminal pane: %s", pane)
		}
	}
	if p == nil {
		if d := w.bareFolder(wsID, ""); d != "" {
			return d, nil
		}
		return "", rpc.Errorf(rpc.CodeNotFound, "no terminal pane in the workspace: %s", wsID)
	}
	d, now := p.Prog.ReadFolder()
	if d == "" || !now {
		return "", rpc.Errorf(rpc.CodeNotFound, "the working directory of the pane is unknown: %s", p.ID)
	}
	return d, nil
}

// FocusPane は pane.focus。ワークスペース wsID のフォーカスしているペインを pane にする。pane がターミナルなら、
// フォルダもそのペインの cwd から求めるようになる（変われば workspace.changed で知らせる）。
func (w *Manager) FocusPane(wsID, pane string) *rpc.Error {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	p, isTerm := w.termIn(wsID, pane)
	if isTerm {
		p.Prog.ReadFolder() // 移った先のフォルダを、次の見回り（poll）を待たずに出す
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
	// フォルダを求める元のターミナルは、ターミナルでないペインなら前のまま
	same := st.focus == pane && (!isTerm || st.focusTerm == pane)
	st.focus = pane
	if isTerm {
		st.focusTerm = pane
	}
	w.mu.Unlock()
	if !same {
		w.recomputeLocked()
	}
	return nil
}

// hasExtra は、id がこのワークスペースのターミナルでないペインか。w.mu を持って呼ぶ。
func (st *wsState) hasExtra(id string) bool {
	return slices.ContainsFunc(st.extras, func(e Extra) bool { return e.ID == id })
}
