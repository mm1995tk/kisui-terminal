package workspace

import (
	"log/slog"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

// Deps は、ワークスペースの表（Manager）が使うものの全部。Manager は Server を持たず、ここに書いたことだけを頼む。
// Server は表の操作を呼び、表はここの interface を呼ぶ。表から頼むことを増やすときは、Server を渡さずに、ここに足す
type Deps struct {
	Log      *slog.Logger
	Panes    *Panes
	Shells   Shells
	Contents Contents
	Window   Window
	Serving  Serving
	// DefaultDir は、このマシンの始めのフォルダ（[server] start_dir）。決めていなければ ""
	DefaultDir func() string
	// StatePath は、一覧を保存するファイル。"" なら保存も復元もしない
	StatePath string
	// CwdInterval は、シェルの cwd を読む間隔。0 なら 1 秒
	CwdInterval time.Duration
}

// Shells は、覚えたシェルと頼まれたシェルから、始めるシェルを決めるもの（apphost.Terminals）。
type Shells interface {
	AskedShell(asked string) (string, error)
	RememberedShell(v string) string
}

// Contents は、ペインの中で動くものを、始める・終わらせる・見る。どれも recomputeMu を持って呼ばれることがあるので、
// ワークスペースの表を変える操作を呼び返さない。
type Contents interface {
	// StartPane は新しいターミナルを始めて、ペインの表に足す
	StartPane(a PaneStart) (*Pane, error)
	// DropPane はターミナル id を終わらせて忘れる
	DropPane(id string)
	// ReleaseWorkspace は、閉じるワークスペースの、ターミナルの全部とプロキシを片付ける
	ReleaseWorkspace(wsID string)
	// ProgramOf は、ターミナルでない欄 e の中で動くもの
	ProgramOf(e Extra) *apphost.Program
	// CloseApp は、欄 id で動いている App を終わらせる。App の欄でなければ何もしない
	CloseApp(id string)
	// KnownExtras は、extras のうち、この serve が出せるもの
	KnownExtras(extras []Extra) []Extra
	// Reopen は、保存していた欄のファイルを開き直す
	Reopen(p SavedExtra) (Extra, error)
}

// Window は、いまつながっている Window。
type Window interface {
	// NotifyOwner は通知を送る。送れたら true
	NotifyOwner(method string, params any) bool
	// NeedWindow は、つながっていなければ、その理由のエラー
	NeedWindow() error
	// WindowTakesBare は、ターミナルの無いワークスペースを残してよいか
	WindowTakesBare() bool
}

// Serving は、serve が動いているか・止まりかけているか。
type Serving interface {
	// IsClosed は、止め始めたか
	IsClosed() bool
	// WhileServing は、次の serve に引き継いでいなければ、引き継ぎを待たせて f を動かす
	WhileServing(f func())
}

// StartPane は、ワークスペース a.wsID のターミナルを始める。a.shell が空なら、そのワークスペースが覚えているシェル。
func (w *Manager) StartPane(a PaneStart) (*Pane, error) {
	if a.Shell == "" {
		a.Shell = w.rememberedShell(a.WorkspaceID)
	}
	return w.deps.Contents.StartPane(a)
}
