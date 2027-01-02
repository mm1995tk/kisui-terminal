package backend_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

// term.cd はシェルに cd を打つ。空白や ' を含むパスでも 1 語になり、打ちかけの行には続かない。
func TestCdMovesShell(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(tmp, "it's a dir")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h.typeIn(t, "t1", "echo not-")
	if _, err := h.request("term.cd", map[string]any{"termId": "t1", "path": dir}); err != nil {
		t.Fatal(err)
	}
	h.typeIn(t, "t1", "echo \"in $(pwd)\"\n")
	waitFor(t, "shell is in the folder", func() bool { return strings.Contains(h.output("t1"), "in "+dir+"\r\n") })
}

// シェルでないプログラムが前面にいるときは、何も打たずに busy（running）で断る。
func TestCdBusyWhenProgramRuns(t *testing.T) {
	h := newHost(t)
	tm := h.start(t, "t1")
	h.typeIn(t, "t1", "sleep 60\n")
	waitFor(t, "program running", func() bool { return busy(tm) })
	_, err := h.request("term.cd", map[string]any{"termId": "t1", "path": "/"})
	if !isCode(err, apphost.CodeBusy) {
		t.Fatalf("err = %v", err)
	}
	var d struct{ Reason string }
	if data := err.(*apphost.Error).Data; json.Unmarshal(data, &d) != nil || d.Reason != apphost.ReasonRunning {
		t.Errorf("data %s", data)
	}
}

// 制御文字は引用の中でも行の編集に効くので、そういうパスは打たずに断る。
func TestCdRefusesControlChars(t *testing.T) {
	h := newHost(t)
	h.start(t, "t1")
	for _, params := range []map[string]any{{"termId": "t1", "path": "/a\x15touch pwned\r"}, {"termId": "t1"}} {
		if _, err := h.request("term.cd", params); !isCode(err, apphost.CodeInvalidParams) {
			t.Errorf("%v: %v", params, err)
		}
	}
}
