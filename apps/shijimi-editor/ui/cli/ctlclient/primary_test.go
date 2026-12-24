package ctlclient

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// 環境変数があれば名乗って（つなぎっぱなし）、変数は消す。end で切れる。
func TestAnnouncePrimary(t *testing.T) {
	dir, err := os.MkdirTemp("", "shjp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("XDG_RUNTIME_DIR", dir)
	path, err := core.ServePrimarySocketPath("")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan core.PrimaryHello, 1)
	closed := make(chan struct{})
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		br := bufio.NewReader(c)
		var h core.PrimaryHello
		json.NewDecoder(br).Decode(&h)
		got <- h
		json.NewEncoder(c).Encode(core.PrimaryReply{
			OK:        true,
			Changes:   false,
			ChangesPR: false,
			Error:     "",
			Code:      "",
			Min:       0,
			Max:       0,
		})
		br.ReadByte() // 切れるまで
		close(closed)
	}()

	t.Setenv(core.EnvGUIPrimary, "t7")
	end, primary, _, _, _ := AnnouncePrimary("", filepath.Join(dir, "1.sock"), "/work/coneko-term")
	if !primary {
		t.Error("an accepted announcement is a primary")
	}
	if os.Getenv(core.EnvGUIPrimary) != "" {
		t.Error("the variable must be removed")
	}
	select {
	case h := <-got:
		if h.TermID != "t7" || h.Socket != filepath.Join(dir, "1.sock") || h.PID != os.Getpid() || h.Root != "/work/coneko-term" {
			t.Errorf("hello: %+v", h)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no hello")
	}
	end()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the connection must close at the end")
	}
}

// 環境変数が無ければ何もしない（つなぎにも行かない）。
func TestAnnouncePrimaryWithoutEnv(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv(core.EnvGUIPrimary, "")
	end, primary, report, _, _ := AnnouncePrimary("", "/x.sock", "/work")
	report(core.PrimaryFile{
		File:       "/ignored",
		Diff:       nil,
		Restricted: false,
		Git:        nil,
	})
	end()
	if primary {
		t.Error("without the variable there is no primary")
	}
}

// Pane.Do sends one core.PaneRequest with the shj's termId and pid on a connection of its own.
func TestPaneDo(t *testing.T) {
	dir, err := os.MkdirTemp("", "shjp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, core.ServePrimaryName)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan core.PaneRequest, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		var rq core.PaneRequest
		json.NewDecoder(bufio.NewReader(c)).Decode(&rq)
		got <- rq
		json.NewEncoder(c).Encode(core.PaneReply{
			OK:    rq.Op != "bad",
			Error: "no",
			ID:    "t5",
			Alive: false,
			Lines: nil,
		})
	}()
	pane := Pane{
		path:      path,
		termID:    "t7",
		pid:       42,
		Changes:   false,
		ChangesPR: false,
	}
	p := &pane
	r, err := p.Do(core.PaneRequest{
		Op:     "split",
		Cwd:    "/x",
		TermID: "",
		PID:    0,
		ID:     "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	if rq := <-got; rq.TermID != "t7" || rq.PID != 42 || rq.Op != "split" || rq.Cwd != "/x" {
		t.Errorf("request: %+v", rq)
	}
	if err != nil || r.ID != "t5" {
		t.Errorf("reply: %+v %v", r, err)
	}
}

// kisui が版の範囲を理由に断ったら、VersionError で範囲を返す。名乗りには自分の版を載せる。
func TestAnnouncePrimaryVersionRefused(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	path, err := core.ServePrimarySocketPath("")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan core.PrimaryHello, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		var h core.PrimaryHello
		json.NewDecoder(bufio.NewReader(c)).Decode(&h)
		got <- h
		json.NewEncoder(c).Encode(core.PrimaryReply{
			Error:     "x",
			Code:      core.ReplyCodeVersion,
			Min:       3,
			Max:       4,
			OK:        false,
			Changes:   false,
			ChangesPR: false,
		})
	}()
	t.Setenv(core.EnvGUIPrimary, "t7")
	_, primary, _, _, err := AnnouncePrimary("", filepath.Join(dir, "1.sock"), "/work/coneko-term")
	if primary {
		t.Error("a refused announcement is not a primary")
	}
	var ve *VersionError
	if !errors.As(err, &ve) || ve.Min != 3 || ve.Max != 4 {
		t.Errorf("err = %v", err)
	}
	if h := <-got; h.Protocol != core.PrimaryProtocol {
		t.Errorf("hello: %+v", h)
	}
}

// FocusExplorer sends op "explorer"; a refusal (a kisui from before it) is an error.
func TestPaneFocusExplorer(t *testing.T) {
	dir, err := os.MkdirTemp("", "shjp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, core.ServePrimaryName)
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan core.PaneRequest, 2)
	go func() {
		for i := range 2 {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			var rq core.PaneRequest
			json.NewDecoder(bufio.NewReader(c)).Decode(&rq)
			got <- rq
			json.NewEncoder(c).Encode(core.PaneReply{
				OK:    i == 0,
				Error: `unknown op: "explorer"`,
				ID:    "",
				Alive: false,
				Lines: nil,
			})
			c.Close()
		}
	}()
	pane := Pane{
		path:      path,
		termID:    "t7",
		pid:       42,
		Changes:   false,
		ChangesPR: false,
	}
	p := &pane
	if err := p.FocusExplorer(); err != nil {
		t.Errorf("accepted: %v", err)
	}
	if rq := <-got; rq.Op != "explorer" || rq.TermID != "t7" || rq.PID != 42 {
		t.Errorf("request: %+v", rq)
	}
	if err := p.FocusExplorer(); err == nil {
		t.Error("a refusal must be an error")
	}
}

// 返事の changes は Pane.Changes に写り、report は diff 付きの行をそのまま書く。
func TestAnnouncePrimaryChangesAndDiff(t *testing.T) {
	dir, err := os.MkdirTemp("", "shjp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("XDG_RUNTIME_DIR", dir)
	path, err := core.ServePrimarySocketPath("")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	lines := make(chan core.PrimaryFile, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		br := bufio.NewReader(c)
		var h core.PrimaryHello
		json.NewDecoder(br).Decode(&h)
		json.NewEncoder(c).Encode(core.PrimaryReply{
			OK:        true,
			Changes:   true,
			ChangesPR: false,
			Error:     "",
			Code:      "",
			Min:       0,
			Max:       0,
		})
		var pf core.PrimaryFile
		json.NewDecoder(br).Decode(&pf)
		lines <- pf
	}()
	t.Setenv(core.EnvGUIPrimary, "t8")
	end, primary, report, pane, _ := AnnouncePrimary("", filepath.Join(dir, "1.sock"), "/work/coneko-term")
	defer end()
	if !primary || pane == nil || !pane.Changes {
		t.Fatalf("primary=%v pane=%+v", primary, pane)
	}
	primaryDiff := core.PrimaryDiff{
		Files: []core.CtlDiffFile{{
			Path:    "/w/a.go",
			Status:  "modified",
			Added:   2,
			Deleted: 1,
			Viewed:  true,
			Marks:   0,
		}},
		Selected: "/w/a.go", Base: core.CtlBasePR,
		Right: "",
	}
	want := core.PrimaryFile{File: "/w/a.go", Diff: &primaryDiff,
		Restricted: false,
		Git:        nil,
	}
	report(want)
	select {
	case got := <-lines:
		if got.File != want.File || got.Diff == nil || got.Diff.Selected != "/w/a.go" || len(got.Diff.Files) != 1 || got.Diff.Files[0] != want.Diff.Files[0] {
			t.Errorf("line: %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no line")
	}
}
