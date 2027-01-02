package server

import "testing"

// PaneTokenForTest は、ペイン idの中のコマンドが名乗る秘密（panecmd.EnvToken）。このパッケージの外のテストが、
// コマンドの役をするためのもの。
func (s *Server) PaneTokenForTest(t testing.TB, id string) string {
	t.Helper()
	p, err := s.panes.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return p.Token
}
