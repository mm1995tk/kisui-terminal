package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// 名乗り・知らない op・読めない行は、理由を付けて断る。版の違いとは言わない（code を付けない）ので、名乗った shj は、
// kisui の外と同じに動く。
func TestPrimaryRefusesUnknownRequests(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	_, sock := startFast(t)
	path := filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName)
	waitFor(t, "the socket for the commands in the panes", func() bool { _, err := os.Stat(path); return err == nil })
	for _, line := range []string{
		`{"termId":"t1","socket":"/run/a.sock","pid":11,"protocol":1,"root":"/x"}`,
		`{"termId":"t1","socket":"/run/a.sock","pid":11,"protocol":99}`,
		`{"op":"split","termId":"t1","pid":11}`,
		`not json`,
		strings.Repeat("x", maxPrimaryLine+1),
	} {
		c, err := net.Dial("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = c.Write([]byte(line + "\n"))
		r := bufio.NewReader(c)
		var got map[string]any
		b, err := r.ReadBytes('\n')
		if err != nil {
			t.Fatalf("no reply to %.60s: %v", line, err)
		}
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		if got["ok"] != false || got["error"] == "" || got["code"] != nil {
			t.Errorf("the reply to %.60s: %v", line, got)
		}
		if _, err := r.ReadByte(); err == nil {
			t.Errorf("the connection stays open after %.60s", line)
		}
		c.Close()
	}
}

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
