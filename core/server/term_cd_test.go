package server

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

func TestCdInput(t *testing.T) {
	for path, want := range map[string]string{
		"/a b/it's": `'/a b/it'"'"'s'`,
		`/a\`:       `'/a'"\\"''`,
		`/a\'b`:     `'/a'"\\"''"'"'b'`,
	} {
		if got := string(cdInput(path)); got != "\x05\x15cd -- "+want+"\r" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

// 引用した語は、どのシェルでも元の文字に戻る。
func TestQuoteWord(t *testing.T) {
	for _, shell := range []string{"sh", "bash", "zsh", "fish"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}
		for _, s := range []string{"it's a", `a\`, `a\\b`, `a\'; echo b; '`, `'\''`, "$HOME `id` \"x\" !! *", "日本語"} {
			out, err := exec.CommandContext(t.Context(), shell, "-c", "printf %s "+quoteWord(s)).Output()
			if err != nil || string(out) != s {
				t.Errorf("%s: %q became %q (%v)", shell, s, out, err)
			}
		}
	}
}

// term.cd はシェルに cd を打つ。空白や ' を含むパスでも 1 語になり、打ちかけの行には続かない。
func TestTermCdMovesShell(t *testing.T) {
	root := normalizePath(t.TempDir())
	ctx := context.Background()
	_, sock := startFastWith(t, func(o *Options) { o.StartDir = root })
	c, nt := termClient(t, sock)
	_, first := createWS(t, c)
	dir := filepath.Join(root, "it's a dir")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("echo not-")}, nil)
	if err := c.Call(ctx, "term.cd", map[string]any{"termId": first, "path": dir}, nil); err != nil {
		t.Fatal(err)
	}
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("echo \"in $(pwd)\"\n")}, nil)
	waitFor(t, "shell is in the folder", func() bool {
		out, _ := nt.output(t, first)
		return strings.Contains(string(out), "in "+dir+"\r\n")
	})
}

// シェルでないプログラムが前面にいるときは、何も打たずに busy（running）で断る。
func TestTermCdBusyWhenProgramRuns(t *testing.T) {
	ctx := context.Background()
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	c.Call(ctx, "term.input", map[string]any{"termId": first, "data": b64("sleep 60\n")}, nil)
	tm, _ := srv.terms.get(first)
	waitFor(t, "program running", tm.busy)
	err := c.Call(ctx, "term.cd", map[string]any{"termId": first, "path": "/"}, nil)
	if !isCode(err, rpc.CodeBusy) {
		t.Fatalf("err = %v", err)
	}
	var d struct{ Reason string }
	json.Unmarshal(err.(*rpc.Error).Data, &d)
	if d.Reason != "running" {
		t.Errorf("data %s", err.(*rpc.Error).Data)
	}
}

// 制御文字は引用の中でも行の編集に効くので、そういうパスは打たずに断る。
func TestTermCdRefusesControlChars(t *testing.T) {
	ctx := context.Background()
	_, sock := startFast(t)
	c, _ := termClient(t, sock)
	_, first := createWS(t, c)
	for _, params := range []map[string]any{{"termId": first, "path": "/a\x15touch pwned\r"}, {"termId": first}} {
		if err := c.Call(ctx, "term.cd", params, nil); !isCode(err, rpc.CodeInvalidParams) {
			t.Errorf("%v: %v", params, err)
		}
	}
}
