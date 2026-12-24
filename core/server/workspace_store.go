package server

// ワークスペースの一覧の保存と復元（#450。設計は docs/design/gui-protocol.md の「ワークスペース」9）。
//
// 保存するのは、ワークスペースの id・ターミナルのペインそれぞれの最後の cwd・ペインの配置・フォーカスしていたペイン・
// つけた名前（あれば）・Window が渡したシェル（あれば）・Window が知らせた Window のワークスペース（あれば。gws.go）・並び順。
// ワークスペースのフォルダは保存しない（フォルダは、フォーカスしているペインの cwd から求める。#550）。
// ターミナルでないペイン（動画など）と、shj が開いたペインは保存しない（シェルが終わったペインは、serve が閉じるので一覧に無い。
// kisui pane open のコマンドが終わって残したペインは保存し、作り直すとシェルになる）。
// ワークスペースが変わるたび（recompute のたび）に、前に書いた内容と違えば書く。起動のときに読み、同じ id でワークスペースを
// 作り直し、ペインそれぞれで、最後の cwd からシェルを始める（ペインの中で動いていたプログラムは戻らない）。

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// stateVersion は書く形の版。版 2（#550）は、ワークスペースの folder の代わりに、ペインごとの cwd（panes）を持つ。
// 版 1 のファイルも読む（folder で、ペイン 1 つを始める）。
const stateVersion = 2

// StatePath は workspaces.json の場所（serve.log と同じフォルダ）。
func StatePath() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "workspaces.json"), nil
}

// savedPane は保存するターミナルのペイン 1 つ。
type savedPane struct {
	// ID は保存したときのペインの id。Layout と Focus が指す。起動し直しても、同じ id で作り直す（Window が覚えている
	// ペインの並びが、そのまま使えるように）
	ID string `json:"id"`
	// Cwd はそのシェルの最後の cwd（絶対パス）。分からなければ省く（start_dir で始める）
	Cwd string `json:"cwd,omitempty"`
}

type savedWS struct {
	ID string `json:"id"`
	// Folder は版 1 のワークスペースのフォルダ。版 2 は書かない（読むだけ。Panes が無ければ、ここでペイン 1 つを始める）
	Folder string `json:"folder,omitempty"`
	// Panes はターミナルのペイン（作った順）。Layout はその配置（葉は Panes の ID）、
	// Focus は最後にフォーカスしていたターミナルのペイン（Panes の ID。無ければ省く）
	Panes  []savedPane `json:"panes,omitempty"`
	Layout *layoutNode `json:"layout,omitempty"`
	Focus  string      `json:"focus,omitempty"`
	// Label はユーザーがつけた名前（workspace.rename）。つけていなければ省く。
	// 足した項目で、版は上げない（名前をつけていない保存は、前の形と同じ内容）
	Label string `json:"label,omitempty"`
	// Shell は Window が最後に渡したシェル（wsState.shell。shell.go）。渡していなければ省く。これも足した項目で、版は上げない
	Shell string `json:"shell,omitempty"`
	// Gws・GwsName は、このタブが入っている Window のワークスペースの id と名前（Window が最後に知らせたもの。gws.go）。
	// 知らされていなければ省く。これも足した項目で、版は上げない
	Gws     string `json:"gws,omitempty"`
	GwsName string `json:"gwsName,omitempty"`
}

type savedState struct {
	Version    int       `json:"version"`
	Workspaces []savedWS `json:"workspaces"` // 作った順
}

// persist は今のワークスペースの一覧を StatePath に書く。前に書いたのと同じなら書かない。
// 復元の途中は書かない（途中の一覧で上書きして、残りを失わないため）。
func (w *wsManager) persist() {
	path := w.srv.opts.StatePath
	if path == "" {
		return
	}
	// serve を止めている途中（shutdown がシェルを終わらせている）は書かない。終わったペインを外した一覧で上書きすると、
	// 次の起動でそのペインが戻らない
	if w.srv.terms.stopping() {
		return
	}
	w.mu.Lock()
	if w.restoring {
		w.mu.Unlock()
		return
	}
	sts := make([]*wsState, 0, len(w.reg))
	for _, st := range w.reg {
		sts = append(sts, st)
	}
	out := savedState{Version: stateVersion, Workspaces: []savedWS{}}
	sortStates(sts)
	for _, st := range sts {
		sw := savedWS{
			ID:      st.id,
			Label:   st.label,
			Shell:   st.shell,
			Gws:     st.gws.ID,
			GwsName: st.gws.Name,
			Folder:  "",
			Panes:   nil,
			Layout:  nil,
			Focus:   "",
		}
		if x := w.list[st.id]; x != nil {
			sw.Panes, sw.Layout = savedPanes(st, x)
			if slices.ContainsFunc(sw.Panes, func(p savedPane) bool { return p.ID == st.focusTerm }) {
				sw.Focus = st.focusTerm
			}
		}
		out.Workspaces = append(out.Workspaces, sw)
	}
	w.mu.Unlock()
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	data = append(data, '\n')
	if bytes.Equal(data, w.saved) {
		return
	}
	if err := writeFileAtomic(path, data); err != nil {
		w.srv.log.Warn("save workspaces", "path", path, "err", err)
		return
	}
	w.saved = data
}

// savedPanes は、ワークスペース st（一覧では x）の保存するペインと、その配置。保存するのは、ターミナルのペインの全部
// （shj が開いたものは、shj と一緒に閉じるので除く）。w.mu を持って呼ぶ。
func savedPanes(st *wsState, x *wsInfo) ([]savedPane, *layoutNode) {
	var panes []savedPane
	keep := map[string]bool{}
	for _, id := range x.Terms {
		cwd, ok := x.cwds[id]
		if !ok || st.openerOf(id) != nil {
			continue
		}
		panes = append(panes, savedPane{ID: id, Cwd: cwd})
		keep[id] = true
	}
	return panes, layoutPrune(x.Layout, keep, map[string]bool{})
}

// layoutRemap は木の葉の id を ids（保存したときの id -> 新しい id）で付け替える。ids に無い葉は外す（外し方は
// layoutPrune：隣が場所を埋める）。全部無くなれば nil。
func layoutRemap(n *layoutNode, ids map[string]string) *layoutNode {
	known := make(map[string]bool, len(ids))
	for old, id := range ids {
		known[old] = id != ""
	}
	return layoutRename(layoutPrune(n, known, map[string]bool{}), ids)
}

// layoutRename は木の写しを作り、葉の id を ids で付け替える（ids に無い葉はそのまま）。形と割合は変えない。
func layoutRename(n *layoutNode, ids map[string]string) *layoutNode {
	if n == nil {
		return nil
	}
	if n.isLeaf() {
		if id, ok := ids[n.Pane]; ok {
			return leaf(id)
		}
		return leaf(n.Pane)
	}
	return &layoutNode{
		Dir:   n.Dir,
		Ratio: n.Ratio,
		A:     layoutRename(n.A, ids),
		B:     layoutRename(n.B, ids),
		Pane:  "",
	}
}

func sortStates(l []*wsState) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && l[j].seq < l[j-1].seq; j-- {
			l[j], l[j-1] = l[j-1], l[j]
		}
	}
}

// writeFileAtomic は同じフォルダの一時ファイルに書いてから置き換える（書きかけを残さない）。
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".workspaces-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		os.Remove(name)
	}
	return err
}

// loadState は保存したワークスペースの一覧を読む。ファイルが無ければ空。
// 読めない・形が違うときは err（呼び出し側はログに書いて、戻さずに起動する）。
func loadState(path string) ([]savedWS, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var st savedState
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&st); err != nil {
		return nil, err
	}
	if st.Version != 1 && st.Version != stateVersion {
		return nil, errors.New("unsupported version")
	}
	seen := map[string]bool{}
	for _, x := range st.Workspaces {
		if x.ID == "" || seen[x.ID] || (x.Folder != "" && !filepath.IsAbs(x.Folder)) || (x.Layout != nil && !validLayout(x.Layout)) {
			return nil, errors.New("invalid workspace entry")
		}
		seen[x.ID] = true
		panes := map[string]bool{}
		for _, p := range x.Panes {
			if p.ID == "" || panes[p.ID] || (p.Cwd != "" && !filepath.IsAbs(p.Cwd)) {
				return nil, errors.New("invalid pane entry")
			}
			panes[p.ID] = true
		}
	}
	return st.Workspaces, nil
}

// restore は保存していたワークスペースを同じ id で作り直す。Serve が接続を受ける前に 1 回だけ呼ぶ。
// ペインそれぞれで、保存した cwd（もう無ければ start_dir）から、保存したシェル（無ければこのマシンの既定）を始め、
// 保存した配置に並べる。版 1 のファイル（ペインが無く、フォルダだけ）は、そのフォルダでペイン 1 つを始める。
func (w *wsManager) restore() {
	path := w.srv.opts.StatePath
	if path == "" {
		return
	}
	list, err := loadState(path)
	if err != nil {
		w.srv.log.Warn("workspaces file is not read; starting without workspaces", "path", path, "err", err)
		return
	}
	if len(list) == 0 {
		return
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	w.restoring = true
	w.mu.Unlock()
	w.srv.terms.reserveSaved(list)
	for _, x := range list {
		w.restoreWorkspace(x)
	}
	w.mu.Lock()
	w.restoring = false
	w.mu.Unlock()
	w.recomputeLocked() // 足したペインと配置を一覧に入れて、保存する
}

// restoreWorkspace は、保存していたワークスペース x を同じ id で作り直す：ペインそれぞれで、保存したときと同じ id のシェルを始め、
// 配置とフォーカスを入れる。同じ id を使えなかったペイン（id の形が違う・重なっている）は、振った id に付け替える。
// recomputeMu を持って呼ぶ（restore の途中）。
// 作れなければ、ログに書いて、そのワークスペースを戻さない。
func (w *wsManager) restoreWorkspace(x savedWS) {
	panes := x.Panes
	if len(panes) == 0 {
		panes = []savedPane{{Cwd: x.Folder, ID: ""}} // 版 1、またはペインを保存できなかったワークスペース
	}
	dirOf := func(p savedPane) string {
		if p.Cwd != "" {
			if fi, err := os.Stat(p.Cwd); err == nil && fi.IsDir() {
				return p.Cwd
			}
			w.srv.log.Warn("the folder of a pane is gone; restored in start_dir", "workspace", x.ID, "folder", p.Cwd)
		}
		return w.startDir()
	}
	label, err := cleanPaneName(x.Label)
	if err != nil {
		w.srv.log.Warn("workspace name is invalid; restored without a name", "workspace", x.ID, "err", err)
		label = ""
	}
	_, first, err := w.createLocked(x.ID, dirOf(panes[0]), label, tabCommand{
		paneID:      panes[0].ID,
		shell:       x.Shell,
		argv:        nil,
		env:         nil,
		name:        "",
		closeOnExit: false,
		ancestors:   nil,
	})
	if err != nil {
		w.srv.log.Warn("restore workspace", "workspace", x.ID, "err", err)
		return
	}
	// 保存したときの id -> 作り直したペインの id（ふつうは同じ）
	ids := map[string]string{}
	if panes[0].ID != "" {
		ids[panes[0].ID] = first
	}
	for _, p := range panes[1:] {
		t, err := w.srv.terms.start(termStart{
			id:         p.ID,
			cols:       80,
			rows:       24,
			dir:        dirOf(p),
			wsID:       x.ID,
			shell:      "",
			env:        nil,
			argv:       nil,
			keepOnExit: false,
			name:       "",
			ancestors:  nil,
		})
		if err != nil {
			w.srv.log.Warn("restore pane", "workspace", x.ID, "pane", p.ID, "err", err)
			continue
		}
		ids[p.ID] = t.id
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[x.ID]
	if st == nil {
		return
	}
	// 配置に無いペインは、次の recompute が足す（layoutReconcile）
	st.layout = layoutRemap(x.Layout, ids)
	if id := ids[x.Focus]; id != "" {
		st.focus, st.focusTerm = id, id
	}
	// Window のワークスペースは、Window がつなぎ直して知らせ直すまで、保存していたものを出す（形が違えば捨てる）
	if g, err := cleanGwsRef(gwsRef{ID: x.Gws, Name: x.GwsName}); err == nil {
		st.gws = g
	}
}
