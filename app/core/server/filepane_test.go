package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

// filesApps は、ファイルをペインに出す App（名前は "files"）の役。種類は拡張子（.png・.pdf・.mp4）か、頭の "%PDF" で決める。
// 名前に big の入ったファイルは開けないと断る。
func filesApps() []apphost.Spec {
	kinds := map[string][2]string{".png": {"image", "image/png"}, ".pdf": {"pdf", "application/pdf"}, ".mp4": {"video", "video/mp4"}}
	return []apphost.Spec{{
		Name:         "files",
		Capabilities: nil,
		Files: &apphost.Files{
			Kinds: []string{"image", "pdf", "video"},
			What:  "test files",
			Pane: func(path string, size int64) (apphost.FilePane, bool, error) {
				k, ok := kinds[filepath.Ext(path)]
				if b, err := os.ReadFile(path); !ok && err == nil && strings.HasPrefix(string(b), "%PDF") {
					k, ok = kinds[".pdf"], true
				}
				if ok && strings.Contains(filepath.Base(path), "big") {
					return apphost.FilePane{}, false, errors.New("too big")
				}
				return apphost.FilePane{Kind: k[0], Path: path, MIME: k[1], Size: size}, ok, nil
			},
		},
		New: func(h apphost.Host) apphost.Backend { return filesBackend{host: h} },
	}}
}

type filesBackend struct{ host apphost.Host }

// Request の files.pane は、Host.Pane の答えを返す。
func (b filesBackend) Request(_ context.Context, _ apphost.Client, _ string, params json.RawMessage) (any, error) {
	var p struct{ Workspace, ID string }
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	if pane, ok := b.host.Pane(p.Workspace, p.ID); ok {
		return pane, nil
	}
	return nil, apphost.Errorf(apphost.CodeNotFound, "no pane")
}

func (filesBackend) Command(context.Context, panecmd.Request) (panecmd.Reply, error) {
	return panecmd.Reply{}, errors.New("no command")
}

func (filesBackend) OwnerGone() {}

// App は、開いているファイルのペインを Host.Pane で引ける。App が断った理由は、kisui open に届く。
func TestFilePane(t *testing.T) {
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	dir := t.TempDir()
	open := func(name string) panecmd.Reply {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
		var rq panecmd.Request
		rq.Cmd, rq.Pane, rq.Token, rq.Target = "open", first, termToken(t, srv, first), path
		return paneCmdDo(t, sock, rq)
	}
	r := open("a.png")
	if !r.OK {
		t.Fatalf("open: %+v", r)
	}
	ctx := context.Background()
	var p apphost.FilePane
	want := apphost.FilePane{Kind: "image", Path: filepath.Join(dir, "a.png"), MIME: "image/png", Size: 5}
	if err := c.Call(ctx, "files.pane", map[string]string{"workspace": id, "id": r.ID}, &p); err != nil || p != want {
		t.Errorf("the pane: %v %+v", err, p)
	}
	for _, x := range []map[string]string{{"workspace": id, "id": "x99"}, {"workspace": "w99", "id": r.ID}, {"workspace": id, "id": first}} {
		if err := c.Call(ctx, "files.pane", x, &p); err == nil {
			t.Errorf("%v: %+v", x, p)
		}
	}
	if err := c.Call(ctx, "extra.close", map[string]any{"workspaceId": id, "id": r.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Call(ctx, "files.pane", map[string]string{"workspace": id, "id": r.ID}, &p); err == nil {
		t.Errorf("a closed pane: %+v", p)
	}
	if r := open("big.png"); r.OK || r.Error != "too big" {
		t.Errorf("a file the App refuses: %+v", r)
	}
	if r := open("a.txt"); r.OK || !strings.Contains(r.Error, "it shows test files") {
		t.Errorf("a file of no App: %+v", r)
	}
}
