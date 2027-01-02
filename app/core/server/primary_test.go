package server_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// どのターミナルのシェルにも、そのターミナルの id と、ワークスペースの id が環境変数で渡る。
func TestTerminalEnv(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFast(t)
	c, nt := termClient(t, sock)
	id, first := createWS(t, c)
	split := createTerm(t, c, map[string]any{"workspaceId": id})
	for _, term := range []string{first, split} {
		c.Call(context.Background(), "term.input", map[string]any{"termId": term, "data": b64("echo E=$" + ctl.EnvGUIPrimary + ",$" + ctl.EnvGUIWorkspace + ".\n")}, nil)
		want := "E=" + term + "," + id + "."
		waitFor(t, "env of "+term, func() bool { d, _ := nt.output(t, term); return strings.Contains(string(d), want) })
	}
}
