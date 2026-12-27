package backend

import "os/exec"

// CmdForTest は、この serve が始めた、今のシェル（引き継いだものなら nil）。core/server のテストが、どのプログラムを、どの環境変数で
// 始めたかを確かめるためのもの。
func (t *terminal) CmdForTest() *exec.Cmd {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cmd
}
