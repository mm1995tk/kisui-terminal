package server

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/commands"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// micDial は kisui arecord が録り始めるところ。返事の 1 行と、そのあとを読む口を返す。
func micDial(t *testing.T, sock string, rq panecmd.Request) (net.Conn, *bufio.Reader) {
	t.Helper()
	c, err := net.Dial("unix", filepath.Join(filepath.Dir(sock), ctl.ServePrimaryName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	b, _ := json.Marshal(rq)
	c.Write(append(b, '\n'))
	return c, bufio.NewReader(c)
}

func readReply(t *testing.T, r *bufio.Reader) panecmd.Reply {
	t.Helper()
	line, err := r.ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var rp panecmd.Reply
	if err := json.Unmarshal(line, &rp); err != nil {
		t.Fatal(err)
	}
	return rp
}

// 許されたら返事のあと Window の音をそのまま流し、切れたら Window に mic.stop を送る。断られたら理由を返す。
func TestMicStream(t *testing.T) {
	t.Setenv("HOME", workspace.NormalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, nt := windowClient(t, sock, commands.CapMic)
	_, first := createWS(t, c)
	token := termToken(t, srv, first)

	// probe は Window がつながっていれば OK
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "mic",
		Probe:      true,
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Program:    "",
	}); !r.OK {
		t.Fatalf("probe: %+v", r)
	}

	startID := func(n int) string {
		var id string
		waitFor(t, "mic.start", func() bool {
			ms := nt.all("mic.start")
			if len(ms) < n {
				return false
			}
			var p struct{ ID, Pane, Program string }
			_ = json.Unmarshal(*ms[n-1], &p)
			if p.Pane != first || p.Program != "claude" {
				t.Fatalf("mic.start: %+v", p)
			}
			id = p.ID
			return true
		})
		return id
	}

	// 許す
	conn, r := micDial(t, sock, panecmd.Request{
		Cmd:        "mic",
		Program:    "claude",
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
	})
	id := startID(1)
	c.Notify("mic.started", map[string]any{"id": id})
	if rp := readReply(t, r); !rp.OK {
		t.Fatalf("started: %+v", rp)
	}
	sound := []byte{1, 0, 2, 0, 3, 0, 4, 0}
	c.Notify("mic.data", map[string]any{"id": id, "data": base64.StdEncoding.EncodeToString(sound)})
	got := make([]byte, len(sound))
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(r, got); err != nil || string(got) != string(sound) {
		t.Fatalf("sound: %v %v", got, err)
	}
	conn.Close() // kisui arecord が止められた
	waitFor(t, "mic.stop", func() bool {
		for _, m := range nt.all("mic.stop") {
			var p struct{ ID string }
			_ = json.Unmarshal(*m, &p)
			if p.ID == id {
				return true
			}
		}
		return false
	})

	// 断る
	_, r = micDial(t, sock, panecmd.Request{
		Cmd:        "mic",
		Program:    "claude",
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
	})
	id = startID(2)
	c.Notify("mic.started", map[string]any{"id": id, "error": "declined"})
	if rp := readReply(t, r); rp.OK || rp.Code != panecmd.CodeDeclined || rp.Error != "declined" {
		t.Fatalf("declined: %+v", rp)
	}

	// Window が止めたら、接続を閉じる
	conn, r = micDial(t, sock, panecmd.Request{
		Cmd:        "mic",
		Program:    "claude",
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
	})
	id = startID(3)
	c.Notify("mic.started", map[string]any{"id": id})
	if rp := readReply(t, r); !rp.OK {
		t.Fatalf("started: %+v", rp)
	}
	c.Notify("mic.stopped", map[string]any{"id": id})
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := r.ReadByte(); err != io.EOF {
		t.Fatalf("closed after mic.stopped: %v", err)
	}

	// 古い Window（mic を知らせない）には頼まない
	old, _ := termClient(t, sock) // 新しくつないだ方が Window（owner）になる
	_ = old
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "mic",
		Probe:      true,
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Program:    "",
	}); r.OK || !strings.Contains(r.Error, "too old") {
		t.Fatalf("an old window: %+v", r)
	}
	c, _ = windowClient(t, sock, commands.CapMic)

	// 秘密が違えば断る
	_, r = micDial(t, sock, panecmd.Request{
		Cmd:        "mic",
		Pane:       first,
		Token:      "wrong",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if rp := readReply(t, r); rp.OK || rp.Code != panecmd.CodeNotInPane {
		t.Fatalf("a wrong secret: %+v", rp)
	}

	// Window がつながっていなければ断る（probe も）
	c.Close()
	waitFor(t, "owner gone", func() bool {
		srv.mu.Lock()
		defer srv.mu.Unlock()
		return srv.owner == nil
	})
	if r := paneCmdDo(t, sock, panecmd.Request{
		Cmd:        "mic",
		Probe:      true,
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Program:    "",
	}); r.OK || r.Code != panecmd.CodeNoWindow {
		t.Fatalf("probe without a window: %+v", r)
	}
	_, r = micDial(t, sock, panecmd.Request{
		Cmd:        "mic",
		Pane:       first,
		Token:      token,
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if rp := readReply(t, r); rp.OK || rp.Code != panecmd.CodeNoWindow || !strings.Contains(rp.Error, "not connected") {
		t.Fatalf("no window: %+v", rp)
	}
}
