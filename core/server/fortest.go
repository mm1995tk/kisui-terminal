package server

import "testing"

// PaneTokenForTest は、ターミナル id のペインの中のコマンドが名乗る秘密（panecmd.EnvToken）。このパッケージの外のテストが、
// コマンドの役をするためのもの。
func (s *Server) PaneTokenForTest(t testing.TB, id string) string {
	t.Helper()
	tm, err := s.terms.get(id)
	if err != nil {
		t.Fatal(err)
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.token
}
