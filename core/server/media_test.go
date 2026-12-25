package server

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// kisui open で開いた欄のファイルを、media.read で範囲を指して読める。開いていない欄は読めない。
func TestMediaRead(t *testing.T) {
	t.Setenv("HOME", normalizePath(t.TempDir()))
	srv, sock := startFast(t)
	c, _ := termClient(t, sock)
	id, first := createWS(t, c)
	mp4 := filepath.Join(t.TempDir(), "a.mp4")
	if err := os.WriteFile(mp4, []byte("0123456789abcdef"), 0o600); err != nil {
		t.Fatal(err)
	}
	var rq panecmd.Request
	rq.Cmd, rq.Pane, rq.Token, rq.Target = "open", first, termToken(t, srv, first), mp4
	r := paneCmdDo(t, sock, rq)
	if !r.OK || r.ID == "" {
		t.Fatalf("open: %+v", r)
	}
	if e := listWS(t, c).find(id).Extras; len(e) != 1 || e[0].ID != r.ID || e[0].Path != mp4 || e[0].MIME != "video/mp4" || e[0].Size != 16 {
		t.Fatalf("extras: %+v", e)
	}
	var m MediaResult
	if err := c.Call(context.Background(), "media.read", map[string]any{"workspaceId": id, "id": r.ID, "offset": 4, "length": 6}, &m); err != nil {
		t.Fatal(err)
	}
	if got, _ := base64.StdEncoding.DecodeString(m.Data); string(got) != "456789" || m.EOF || m.Size != 16 || m.Mime != "video/mp4" {
		t.Errorf("media.read: %+v %q", m, got)
	}
	if err := c.Call(context.Background(), "media.read", map[string]any{"workspaceId": id, "id": r.ID, "offset": 10}, &m); err != nil || !m.EOF {
		t.Errorf("media.read to the end: %v %+v", err, m)
	}
	if err := c.Call(context.Background(), "media.read", map[string]any{"workspaceId": id, "id": "x99"}, &m); err == nil {
		t.Error("a pane that is not open cannot be read")
	}
}

// 種類の大きさの上限を超えるファイルは断る。
func TestFileKindLimits(t *testing.T) {
	big := filepath.Join(t.TempDir(), "big.png")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(fileKinds["image"].maxSize + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	fi, err := statRegular(big)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fileExtra("image", big, "image/png", fi); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("a too large image must be refused: %v", err)
	}
}
