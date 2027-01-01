package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/servertest"
)

// kisui open で開いたペインのファイルを、media.read で範囲を指して読める。開いていないペインは読めない。
func TestRead(t *testing.T) {
	srv, sock := servertest.Start(t, Spec(), nil)
	c, _ := servertest.Connect(t, sock)
	p := servertest.OpenPane(t, srv, sock, c)
	mp4 := filepath.Join(t.TempDir(), "a.mp4")
	if err := os.WriteFile(mp4, []byte("0123456789abcdef"), 0o600); err != nil {
		t.Fatal(err)
	}
	open := func(target string) panecmd.Reply {
		var rq panecmd.Request
		rq.Cmd, rq.Target = "open", target
		return p.Do(t, rq)
	}
	r := open(mp4)
	if !r.OK || r.ID == "" {
		t.Fatalf("open: %+v", r)
	}
	ctx := context.Background()
	var l struct {
		Workspaces []struct {
			ID     string `json:"id"`
			Extras []struct {
				ID, Kind, Path, MIME string
				Size                 int64
			} `json:"extras"`
		} `json:"workspaces"`
	}
	if err := c.Call(ctx, "workspace.list", struct{}{}, &l); err != nil || len(l.Workspaces) != 1 {
		t.Fatalf("workspace.list: %v %+v", err, l)
	}
	id := l.Workspaces[0].ID
	if e := l.Workspaces[0].Extras; len(e) != 1 || e[0].ID != r.ID || e[0].Kind != "video" || e[0].Path != mp4 || e[0].MIME != "video/mp4" || e[0].Size != 16 {
		t.Fatalf("extras: %+v", e)
	}
	var m ReadResult
	if err := c.Call(ctx, "media.read", map[string]any{"workspaceId": id, "id": r.ID, "offset": 4, "length": 6}, &m); err != nil {
		t.Fatal(err)
	}
	if got, _ := base64.StdEncoding.DecodeString(m.Data); string(got) != "456789" || m.EOF || m.Size != 16 || m.Mime != "video/mp4" {
		t.Errorf("media.read: %+v %q", m, got)
	}
	if err := c.Call(ctx, "media.read", map[string]any{"workspaceId": id, "id": r.ID, "offset": 10}, &m); err != nil || !m.EOF {
		t.Errorf("media.read to the end: %v %+v", err, m)
	}
	for _, x := range []struct {
		method string
		params map[string]any
		code   int
	}{
		{method: "media.read", params: map[string]any{"workspaceId": id, "id": "x99"}, code: apphost.CodeNotFound},
		{method: "media.read", params: map[string]any{"workspaceId": id, "id": r.ID, "offset": -1}, code: apphost.CodeInvalidParams},
		{method: "media.nosuch", params: map[string]any{}, code: apphost.CodeMethodNotFound},
	} {
		if e, ok := errors.AsType[*apphost.Error](c.Call(ctx, x.method, x.params, nil)); !ok || e.Code != x.code {
			t.Errorf("%s %v: %v", x.method, x.params, e)
		}
	}
	// 出せないファイルは、出せるものを言って断る
	txt := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(txt, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := open(txt); r.OK || r.Error != "kisui cannot show this kind of file (it shows videos, images and PDFs): "+txt {
		t.Errorf("a text: %+v", r)
	}
}

// paneHost は、どの id にも同じペインを返す Host。
type paneHost struct {
	apphost.Host
	pane apphost.FilePane
}

func (h paneHost) Pane(string, string) (apphost.FilePane, bool) { return h.pane, true }

// ほかの App のペインの中身は渡さない。
func TestReadOnlyItsKinds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := reader{host: paneHost{Host: nil, pane: apphost.FilePane{Kind: "app", Path: path, MIME: "", Size: 1}}}
	_, err := b.Request(context.Background(), nil, "media.read", json.RawMessage(`{"id":"x1"}`))
	if e, ok := errors.AsType[*apphost.Error](err); !ok || e.Code != apphost.CodeInvalidParams {
		t.Errorf("the pane of another App: %v", err)
	}
}

// 種類の大きさの上限を超えるファイルは断る。
func TestFileKindLimits(t *testing.T) {
	limit := fileKinds["image"].maxSize
	if _, ok, err := filePane("/x/big.png", limit); !ok || err != nil {
		t.Errorf("the largest image: %v %v", ok, err)
	}
	if _, _, err := filePane("/x/big.png", limit+1); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("a too large image must be refused: %v", err)
	}
}

func TestDetectFileKind(t *testing.T) {
	dir := t.TempDir()
	for name, want := range map[string]string{
		"a.JPG":  "image",
		"a.webm": "video",
		"a.pdf":  "pdf",
		"a.md":   "",
		"png":    "image", // 中身が PNG
	} {
		body := "x"
		if name == "png" {
			body = "\x89PNG\r\n\x1a\n0000"
		}
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, _ := detectFileKind(p); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
