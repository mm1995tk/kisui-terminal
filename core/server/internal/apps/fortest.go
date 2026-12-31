package apps

import "testing"

// 本物の serve と App のプロセスをつないで確かめるテスト（core/server）が、外からは見えない途中の様子を待つためのもの。

const (
	// AckWindowForTest は ackWindow。
	AckWindowForTest = ackWindow
	// GraceForTest は appGrace。
	GraceForTest = appGrace
	// StderrTailForTest は appStderrTail。
	StderrTailForTest = appStderrTail
)

// Progress は、App の途中の様子。
type Progress struct {
	Gone     bool // プロセスが終わった
	Done     bool // 後片付けも済んだ
	Frozen   bool // 引き継ぎのために止めている
	ExitCode int  // App が知らせた終了コード。まだなら -1
}

// ProgressForTest は、いまの a の様子。
func (a *App) ProgressForTest(t testing.TB) Progress {
	t.Helper()
	a.mu.Lock()
	defer a.mu.Unlock()
	return Progress{Gone: isClosed(a.gone), Done: isClosed(a.done), Frozen: a.frozen, ExitCode: a.exitCode}
}

// FillWindowForTest は、a が、次の返事を読んだところで app.ack を待つようにする。
func (a *App) FillWindowForTest(t testing.TB) {
	t.Helper()
	a.change(func() { a.acked = a.sent - ackWindow })
}
