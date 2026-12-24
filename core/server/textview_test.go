package server

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// fakeTextShj は shj --text-view の代わり。色が変わった知らせを 1 回出し、要求には同じ id と、ファイルの中身の 1 行で答える。
const fakeTextShj = `
if [ "$(cat "$1")" = bad ]; then echo '{"event":"failed","error":"too large"}'; exit 0; fi
echo '{"event":"opened","total":3,"cols":9,"colors":{}}'
echo '{"event":"changed","rev":1}'
while read -r l; do id=${l#*:}; id=${id%%,*}; echo "{\"id\":$id,\"rev\":1,\"from\":0,\"lines\":[{\"t\":[[\"\",\"$(cat "$1")\"]]}]}"; done
echo ended >"$1.ended"
`

func openText(t *testing.T, sock, pane, token, target string) panecmd.Reply {
	t.Helper()
	return paneCmdDo(t, sock, panecmd.Request{
		Cmd: "open-text", Pane: pane, Token: token, Target: target,
		Dir: "", Argv: nil, Cwd: "", Env: nil, Title: "", Name: "", To: "", Text: "", Keys: nil, Lines: 0, Workspace: "", New: false,
		Connection: "", Variant: "", SQL: "", MaxRows: 0, Machine: "", Command: "", Args: nil, Long: false, Probe: false, Program: "",
	})
}

// 文字のペイン：要求は、そのペインのファイルの shj に届き、答えがそのまま返る。ペインかタブを閉じると、その shj は終わる。
func TestTextPane(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	srv.texts.command = func(path string) *exec.Cmd { return exec.Command("sh", "-c", fakeTextShj, "sh", path) }
	ctx := context.Background()
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	token := termToken(t, srv, first)
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	type lines struct {
		Lines []struct {
			T [][2]string `json:"t"`
		} `json:"lines"`
	}
	read := func(pane string) (string, error) {
		var r lines
		err := c.Call(ctx, "text.lines", map[string]any{"workspaceId": id, "id": pane, "from": 0, "to": 3}, &r)
		if err != nil {
			return "", err
		}
		return r.Lines[0].T[0][1], nil
	}
	ended := func(p string) func() bool {
		return func() bool { _, err := os.Stat(p + ".ended"); return err == nil }
	}

	if r := openText(t, sock, first, token, dir); r.OK {
		t.Error("a folder opened as text")
	}
	a := write("a.txt", "one")
	r := openText(t, sock, first, token, a)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	var opened struct {
		Total int `json:"total"`
	}
	if err := c.Call(ctx, "text.open", map[string]any{"workspaceId": id, "id": r.ID}, &opened); err != nil || opened.Total != 3 {
		t.Fatalf("text.open: %+v, %v", opened, err)
	}
	for range 3 {
		if got, err := read(r.ID); err != nil || got != "one" {
			t.Fatalf("text.lines: %q, %v", got, err)
		}
	}

	// 次のファイルは、同じ場所に入れ替わる
	b := write("b.txt", "two")
	r2 := openText(t, sock, first, token, b)
	if !r2.OK {
		t.Fatalf("open: %+v", r2)
	}
	waitFor(t, "the end of the first shj", ended(a))
	if _, err := read(r.ID); !isCode(err, rpc.CodeNotFound) {
		t.Errorf("the pane that was replaced: %v", err)
	}
	if got, err := read(r2.ID); err != nil || got != "two" {
		t.Fatalf("text.lines: %q, %v", got, err)
	}

	// shj が断った理由は、GUI に届く
	r3 := openText(t, sock, first, token, write("c.txt", "bad"))
	waitFor(t, "the end of the second shj", ended(b))
	if _, err := read(r3.ID); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("a file shj refuses: %v", err)
	}

	d := write("d.txt", "four")
	r4 := openText(t, sock, first, token, d)
	if _, err := read(r4.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "workspace.close", map[string]any{"id": id, "force": true}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the end of the shj of a closed tab", ended(d))
}

// shj が答えない間も、ほかの要求（と serve の引き継ぎが待つ書きロック）は止まらない。
func TestTextPaneDoesNotHoldTheLock(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	dir := t.TempDir()
	started := filepath.Join(dir, "started")
	// 標準入力が閉じるまで（ペインが閉じるまで）、何も答えない
	srv.texts.command = func(string) *exec.Cmd {
		return exec.Command("sh", "-c", `echo >"$1"; while read -r _; do :; done`, "sh", started)
	}
	ctx := context.Background()
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := openText(t, sock, first, termToken(t, srv, first), file)
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	done := make(chan error, 1)
	go func() {
		done <- c.Call(ctx, "text.open", map[string]any{"workspaceId": id, "id": r.ID}, nil)
	}()
	waitFor(t, "the start of shj", func() bool { _, err := os.Stat(started); return err == nil })
	locked := make(chan struct{})
	go func() {
		srv.opMu.Lock()
		srv.opMu.Unlock() //nolint:staticcheck // 取れることだけを確かめる
		close(locked)
	}()
	select {
	case <-locked:
	case <-time.After(5 * time.Second):
		t.Error("the write lock waits for shj")
	}
	if err := c.Call(ctx, "workspace.close", map[string]any{"id": id, "force": true}, nil); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Error("text.open answered although shj did not")
	}
}
