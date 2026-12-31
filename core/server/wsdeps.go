package server

import (
	"log/slog"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// wsDeps は、ワークスペースの表（wsManager）が使うものの全部。wsManager は Server を持たず、ここに書いたことだけを頼む。
// Server は表の操作を呼び、表はここの interface を呼ぶ。表から頼むことを増やすときは、Server を渡さずに、ここに足す
// （wsowner_test.go が確かめる）。
type wsDeps struct {
	log      *slog.Logger
	panes    *paneTable
	shells   wsShells
	contents wsContents
	window   wsWindow
	serving  wsServing
	// defaultDir は、このマシンの始めのフォルダ（[server] start_dir）。決めていなければ ""
	defaultDir func() string
	// statePath は、一覧を保存するファイル。"" なら保存も復元もしない
	statePath string
	// cwdInterval は、シェルの cwd を読む間隔。0 なら 1 秒
	cwdInterval time.Duration
}

// wsShells は、覚えたシェルと頼まれたシェルから、始めるシェルを決めるもの（apphost.Terminals）。
type wsShells interface {
	AskedShell(asked string) (string, error)
	RememberedShell(v string) string
}

// wsContents は、ペインの中で動くものを、始める・終わらせる・見る。どれも recomputeMu を持って呼ばれることがあるので、
// ワークスペースの表を変える操作を呼び返さない。
type wsContents interface {
	// startPane は新しいターミナルを始めて、ペインの表に足す
	startPane(a paneStart) (*pane, error)
	// dropPane はターミナル id を終わらせて忘れる
	dropPane(id string)
	// releaseWorkspace は、閉じるワークスペースの、ターミナルの全部とプロキシを片付ける
	releaseWorkspace(wsID string)
	// programOf は、ターミナルでない欄 e の中で動くもの
	programOf(e extraPane) *apphost.Program
	// closeApp は、欄 id で動いている App を終わらせる。App の欄でなければ何もしない
	closeApp(id string)
	// knownExtras は、extras のうち、この serve が出せるもの
	knownExtras(extras []extraPane) []extraPane
	// reopen は、保存していた欄のファイルを開き直す
	reopen(p savedExtra) (extraPane, error)
}

// wsWindow は、いまつながっている Window。
type wsWindow interface {
	// notifyOwner は通知を送る。送れたら true
	notifyOwner(method string, params any) bool
	// needWindow は、つながっていなければ、その理由のエラー
	needWindow() error
	// windowTakesBare は、ターミナルの無いワークスペースを残してよいか
	windowTakesBare() bool
}

// wsServing は、serve が動いているか・止まりかけているか。
type wsServing interface {
	// isClosed は、止め始めたか
	isClosed() bool
	// whileServing は、次の serve に引き継いでいなければ、引き継ぎを待たせて f を動かす
	whileServing(f func())
}

// wsDeps は、この serve をワークスペースの表に渡す形にする。
func (s *Server) wsDeps() wsDeps {
	return wsDeps{
		log:      s.log,
		panes:    s.panes,
		shells:   s.terms,
		contents: s,
		window:   s,
		serving:  s,
		defaultDir: func() string {
			d, _ := s.machineDefaults()
			return d
		},
		statePath:   s.opts.StatePath,
		cwdInterval: s.opts.CwdInterval,
	}
}

// closeApp は、欄 id で動いている App を終わらせる。
func (s *Server) closeApp(id string) { s.apps.close(id) }

// startPane は、ワークスペース a.wsID のターミナルを始める。a.shell が空なら、そのワークスペースが覚えているシェル。
func (w *wsManager) startPane(a paneStart) (*pane, error) {
	if a.shell == "" {
		a.shell = w.rememberedShell(a.wsID)
	}
	return w.contents.startPane(a)
}
