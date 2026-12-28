package server

// ワークスペースの一覧の保存と復元（#450。設計は docs/design/gui-protocol.md の「ワークスペース」9）。
//
// 保存するのは、ワークスペースの id・ターミナルのペインそれぞれの最後の cwd・フォーカスしていたペイン・
// つけた名前（あれば）・Window が渡したシェル（あれば）・Window が知らせた Window のワークスペース（あれば。gws.go）・並び順。
// ワークスペースのフォルダは保存しない（フォルダは、フォーカスしているペインの cwd から求める。#550）。
// ターミナルでないペイン（動画など）は、別のファイルに保存する（extra_store.go）。シェルが終わったペインは、serve が閉じるので
// 一覧に無い。kisui pane open のコマンドが終わって残したペインは保存し、作り直すとシェルになる。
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
	// Folder は、Panes が無いときに、ペイン 1 つを始めるフォルダ。版 1 のワークスペースのフォルダと、版 2 の、ターミナルの無い
	// ワークスペース（bare.go）のフォルダ。ターミナルでないペインを知らない前の版は、ここでシェルを 1 つ始める
	Folder string `json:"folder,omitempty"`
	// Panes はターミナルのペイン（作った順）。Layout は、ペインの並びを serve が持っていた版（#747 より前）の分割の木
	// （place.go の oldLayout。葉は Panes の ID）、Focus は最後にフォーカスしていたターミナルのペイン（Panes の ID。無ければ省く）
	Panes  []savedPane     `json:"panes,omitempty"`
	Layout json.RawMessage `json:"layout,omitempty"`
	Focus  string          `json:"focus,omitempty"`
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
	if w.srv.isClosed() || w.srv.panes.stopping() {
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
			sw.Panes, sw.Layout = savedPanes(st, x), st.layout
			if slices.ContainsFunc(sw.Panes, func(p savedPane) bool { return p.ID == st.focusTerm }) {
				sw.Focus = st.focusTerm
			}
			if len(sw.Panes) == 0 {
				sw.Folder = st.folder
			}
		}
		out.Workspaces = append(out.Workspaces, sw)
	}
	extras := savedExtrasOf(sts)
	w.mu.Unlock()
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	data = append(data, '\n')
	// 先に、ターミナルでないペインのほうを書く。間で止まったら、組にならないので読まれず、ターミナルだけが戻る
	xdata := extras.file(data)
	if !bytes.Equal(xdata, w.savedExtras) {
		if err := writeExtras(path, xdata); err != nil {
			w.srv.log.Warn("save the panes that are not terminals", "path", extrasPath(path), "err", err)
		} else {
			w.savedExtras = xdata
		}
	}
	if bytes.Equal(data, w.saved) {
		return
	}
	if err := writeFileAtomic(path, data); err != nil {
		w.srv.log.Warn("save workspaces", "path", path, "err", err)
		return
	}
	w.saved = data
}

// savedPanes は、ワークスペース st（一覧では x）の保存するペイン。保存するのは、ターミナルのペインの全部
// 。w.mu を持って呼ぶ。
func savedPanes(_ *wsState, x *wsInfo) []savedPane {
	var panes []savedPane
	for _, id := range x.Terms {
		cwd, ok := x.cwds[id]
		if !ok {
			continue
		}
		panes = append(panes, savedPane{ID: id, Cwd: cwd})
	}
	return panes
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
		if x.ID == "" || seen[x.ID] || (x.Folder != "" && !filepath.IsAbs(x.Folder)) {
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
// ペインそれぞれで、保存した cwd（もう無ければ start_dir）から、保存したシェル（無ければこのマシンの既定）を始める
// （並びは、同じ id で Window が覚えている）。版 1 のファイル（ペインが無く、フォルダだけ）は、そのフォルダでペイン 1 つを始める。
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
	w.srv.panes.reserveSaved(list)
	extras := w.loadExtras(path)
	for _, x := range list {
		w.restoreWorkspace(x, extras[x.ID])
	}
	w.mu.Lock()
	w.restoring = false
	w.mu.Unlock()
	w.recomputeLocked() // 足したペインを一覧に入れて、保存する
}

// restoreWorkspace は、保存していたワークスペース x を同じ id で作り直す：ペインそれぞれで、保存したときと同じ id のシェルを始め、
// フォーカスと、前の版が残した配置を入れる。同じ id を使えなかったペイン（id の形が違う・重なっている）は、振った id に付け替える。
// recomputeMu を持って呼ぶ（restore の途中）。
// 作れなければ、ログに書いて、そのワークスペースを戻さない。extras は、一緒に戻す、ターミナルでないペイン。
func (w *wsManager) restoreWorkspace(x savedWS, extras restoredExtras) {
	panes := x.Panes
	bare := len(panes) == 0 && len(extras.panes) > 0 // ターミナルの無いワークスペース
	if len(panes) == 0 && !bare {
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
	// 保存したときの id -> 作り直したペインの id（ふつうは同じ）
	ids := map[string]string{}
	if bare {
		w.mu.Lock()
		w.next++
		st := newWSState(x.ID, w.next, label, x.Shell)
		st.folder = x.Folder
		w.reg[x.ID] = st
		w.mu.Unlock()
	} else {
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
		if panes[0].ID != "" {
			ids[panes[0].ID] = first
		}
		panes = panes[1:]
	}
	for _, p := range panes {
		n, err := w.srv.startPane(paneStart{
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
			proxy:      false,
		})
		if err != nil {
			w.srv.log.Warn("restore pane", "workspace", x.ID, "pane", p.ID, "err", err)
			continue
		}
		ids[p.ID] = n.id
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[x.ID]
	if st == nil {
		return
	}
	// 前の版の並びは、全部のペインを同じ id で作り直せたときだけ残す（id が替わると、葉がどのペインか分からない）
	if !slices.ContainsFunc(x.Panes, func(p savedPane) bool { return ids[p.ID] != p.ID }) {
		st.layout = oldLayout(x.Layout)
	}
	if id := ids[x.Focus]; id != "" {
		st.focus, st.focusTerm = id, id
	}
	st.extras = extras.panes
	if st.hasExtra(extras.focus) {
		st.focus = extras.focus
	}
	// Window のワークスペースは、Window がつなぎ直して知らせ直すまで、保存していたものを出す（形が違えば捨てる）
	if g, err := cleanGwsRef(gwsRef{ID: x.Gws, Name: x.GwsName}); err == nil {
		st.gws = g
	}
}
