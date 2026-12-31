package workspace

// ターミナルが 1 つも無く、画像や App のペインだけのワークスペース。設計は docs/design/gui-protocol.md の「ターミナルの無いタブ」。
//
// ワークスペースは、ペインが 1 つも無くなったときに閉じる。最後のターミナルを閉じても、ほかのペインがあれば残る。
// フォルダは、ターミナルがある間はシェルの cwd から、無い間は、フォーカスしているペインのファイルのフォルダから求める。それも
// 分からなければ、最後に分かっていたもの（wsState.folder）。

import (
	"os"
	"slices"
)

// hasExtraBeside は、ワークスペース wsID に、ターミナル term の場所に出しているものを除いて、ターミナルでないペインがあるか。
func (w *Manager) hasExtraBeside(wsID, term string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	return st != nil && slices.ContainsFunc(st.extras, func(e Extra) bool { return e.Over != term })
}

// rememberFolder は、ワークスペース wsID のフォルダを求める元のパスを覚える。空なら、前のまま。
func (w *Manager) rememberFolder(wsID, dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if st := w.reg[wsID]; st != nil && dir != "" {
		st.folder = dir
	}
}

// extraFolder は、extras のうち id のペインの、中のものが言うフォルダ。無ければ ""。
func (w *Manager) extraFolder(extras []Extra, id string) string {
	for _, e := range extras {
		if e.ID == id {
			return w.deps.Contents.ProgramOf(e).State().Folder
		}
	}
	return ""
}

// bareFolder は、ターミナルの無いワークスペース wsID の、ペイン id のフォルダ。id のペインが無ければ、ワークスペースのフォルダを
// 求めた元のパス。もう無いフォルダは使わない。どれも使えなければ ""。
func (w *Manager) bareFolder(wsID, id string) string {
	w.mu.Lock()
	var extras []Extra
	var from string
	if st := w.reg[wsID]; st != nil {
		extras, from = slices.Clone(st.extras), st.folder
	}
	w.mu.Unlock()
	for _, d := range []string{w.extraFolder(extras, id), from} {
		if fi, err := os.Stat(d); d != "" && err == nil && fi.IsDir() {
			return d
		}
	}
	return ""
}

// AddMissingTerminals は、want が真を返す、ターミナルの無いワークスペースに、シェルを 1 つずつ足す。始められなければ、ログに書いて、
// そのままにする。
func (w *Manager) AddMissingTerminals(want func(extras []Extra) bool) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	extras := map[string][]Extra{}
	for id, st := range w.reg {
		extras[id] = st.extras
	}
	w.mu.Unlock()
	added := false
	for id, x := range extras {
		if len(w.deps.Panes.in(id)) > 0 || !want(x) {
			continue
		}
		dir, _ := w.PaneDir(id, "")
		if _, err := w.StartPane(PaneStart{
			ID: "", Cols: startCols, Rows: startRows, Dir: dir, Shell: "", Env: nil, WorkspaceID: id, Argv: nil, KeepOnExit: false, Name: "", Ancestors: nil, Proxy: false,
		}); err != nil {
			w.deps.Log.Warn("start a shell in a workspace without terminals", "workspace", id, "err", err)
			continue
		}
		added = true
	}
	if added {
		w.recomputeLocked()
	}
}

// NoPanes は、ペインが 1 つも無いワークスペースを選ぶ（AddMissingTerminals の want）。
func NoPanes(extras []Extra) bool { return len(extras) == 0 }

// AnyBare は、ターミナルの無いワークスペースを全部選ぶ（AddMissingTerminals の want）。
func AnyBare([]Extra) bool { return true }
