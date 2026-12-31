package workspace

import "testing"

// HoldForTest は、一覧を変える操作を、release を呼ぶまで待たせる。引き継ぎなどが、その間に進まないことを確かめるテストのためのもの。
func (w *Manager) HoldForTest(t testing.TB) (release func()) {
	t.Helper()
	w.mu.Lock()
	return w.mu.Unlock
}
