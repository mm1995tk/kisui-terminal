package server

// ターミナルが 1 つも無く、画像や App のペインだけのワークスペース。設計は docs/design/gui-protocol.md の「ターミナルの無いタブ」。
//
// ワークスペースは、ペインが 1 つも無くなったときに閉じる。最後のターミナルを閉じても、ほかのペインがあれば残る。
// フォルダは、ターミナルがある間はシェルの cwd から、無い間は、フォーカスしているペインのファイルのフォルダから求める。それも
// 分からなければ、最後に分かっていたもの（wsState.folder）。

import (
	"os"
	"slices"
)

// CapBareWorkspace は、Window が session.hello の capabilities に入れる、ターミナルの無いワークスペース（Workspace.terms が空）を
// 扱える印。印の無い（古い）Window には、そのようなワークスペースを見せない（addMissingTerminals・closeTerminalLocked）。
const CapBareWorkspace = "workspace.noTerminal"

// windowTakesBare は、ターミナルの無いワークスペースを残してよいか。Window がつながっていなければ残す（つなぐときに確かめる）。
func (s *Server) windowTakesBare() bool {
	caps, ok := s.ownerCapabilities()
	return !ok || slices.Contains(caps, CapBareWorkspace)
}

// hasExtraBeside は、ワークスペース wsID に、ターミナル term の場所に出しているものを除いて、ターミナルでないペインがあるか。
func (w *wsManager) hasExtraBeside(wsID, term string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	return st != nil && slices.ContainsFunc(st.extras, func(e extraPane) bool { return e.Over != term })
}

// rememberFolder は、ワークスペース wsID のフォルダを求める元のパスを覚える。空なら、前のまま。
func (w *wsManager) rememberFolder(wsID, dir string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if st := w.reg[wsID]; st != nil && dir != "" {
		st.folder = dir
	}
}

// extraFolder は、extras のうち id のペインの、中のものが言うフォルダ。無ければ ""。
func (s *Server) extraFolder(extras []extraPane, id string) string {
	for _, e := range extras {
		if e.ID == id {
			return s.programOf(e).State().Folder
		}
	}
	return ""
}

// bareFolder は、ターミナルの無いワークスペース wsID の、ペイン id のフォルダ。id のペインが無ければ、ワークスペースのフォルダを
// 求めた元のパス。もう無いフォルダは使わない。どれも使えなければ ""。
func (w *wsManager) bareFolder(wsID, id string) string {
	w.mu.Lock()
	var extras []extraPane
	var from string
	if st := w.reg[wsID]; st != nil {
		extras, from = slices.Clone(st.extras), st.folder
	}
	w.mu.Unlock()
	for _, d := range []string{w.srv.extraFolder(extras, id), from} {
		if fi, err := os.Stat(d); d != "" && err == nil && fi.IsDir() {
			return d
		}
	}
	return ""
}

// addMissingTerminals は、want が真を返す、ターミナルの無いワークスペースに、シェルを 1 つずつ足す。始められなければ、ログに書いて、
// そのままにする。
func (w *wsManager) addMissingTerminals(want func(extras []extraPane) bool) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	extras := map[string][]extraPane{}
	for id, st := range w.reg {
		extras[id] = st.extras
	}
	w.mu.Unlock()
	added := false
	for id, x := range extras {
		if len(w.srv.panes.in(id)) > 0 || !want(x) {
			continue
		}
		dir, _ := w.paneDir(id, "")
		if _, err := w.srv.startPane(paneStart{
			id: "", cols: startCols, rows: startRows, dir: dir, shell: "", env: nil, wsID: id, argv: nil, keepOnExit: false, name: "", ancestors: nil, proxy: false,
		}); err != nil {
			w.srv.log.Warn("start a shell in a workspace without terminals", "workspace", id, "err", err)
			continue
		}
		added = true
	}
	if added {
		w.recomputeLocked()
	}
}

// noPanes は、ペインが 1 つも無いワークスペースを選ぶ（addMissingTerminals の want）。
func noPanes(extras []extraPane) bool { return len(extras) == 0 }

// anyBare は、ターミナルの無いワークスペースを全部選ぶ（addMissingTerminals の want）。
func anyBare([]extraPane) bool { return true }
