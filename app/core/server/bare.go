package server

// ターミナルが 1 つも無く、画像や App のペインだけのワークスペース。設計は docs/design/gui-protocol.md の「ターミナルの無いタブ」。
// 残す・閉じる・フォルダの決め方は app/core/server/internal/workspace/bare.go。

import (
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
