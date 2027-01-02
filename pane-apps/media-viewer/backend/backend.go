// Package backend は、動画・画像・PDF のペインの、kisui serve の中で動く処理（app/core/apphost に差し込む）。どのファイルをどの種類の
// ペインに出すか（kinds.go）と、中身を Window に渡す media.read。設計は docs/design/gui-protocol.md の「ターミナルでないペイン」。
//
// 中身は Window が media.read で範囲を指して取る（ssh の向こうにある動画も、同じ接続で Window に届く）。取れるのは、いま開いている
// ペインのファイルだけ。
package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// readChunk は media.read が 1 回で返す最大のバイト数。
const readChunk = 4 << 20

// Spec は、kisui serve に差し込むもの。
func Spec() apphost.Spec {
	return apphost.Spec{
		Name:         "media",
		Capabilities: nil,
		Files: &apphost.Files{
			Kinds: slices.Sorted(maps.Keys(fileKinds)),
			What:  "videos, images and PDFs",
			Pane:  filePane,
		},
		New: func(h apphost.Host) apphost.Backend { return reader{host: h} },
	}
}

// filePane は、大きさが size のファイル path のペイン。種類の大きさの上限を超えれば断る。
func filePane(path string, size int64) (p apphost.FilePane, ok bool, err error) {
	kind, mime := detectFileKind(path)
	if kind == "" {
		return apphost.FilePane{Kind: "", Path: "", MIME: "", Size: 0}, false, nil
	}
	if fk := fileKinds[kind]; fk.maxSize > 0 && size > fk.maxSize {
		return apphost.FilePane{}, false, fmt.Errorf("the %s is too large (%d bytes, at most %d): %s", kind, size, fk.maxSize, path)
	}
	return apphost.FilePane{Kind: kind, Path: path, MIME: mime, Size: size}, true, nil
}

// reader は apphost.Backend。覚えておくものは無い。
type reader struct {
	host apphost.Host
}

func (r reader) Request(_ context.Context, _ apphost.Client, method string, params json.RawMessage) (any, error) {
	if method != "media.read" {
		return nil, apphost.Errorf(apphost.CodeMethodNotFound, "method not found: %s", method)
	}
	var p struct {
		WorkspaceID string `json:"workspaceId"`
		ID          string `json:"id"`
		Offset      int64  `json:"offset"`
		Length      int64  `json:"length"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "invalid params: %v", err)
	}
	pane, ok := r.host.Pane(p.WorkspaceID, p.ID)
	if !ok {
		return nil, apphost.Errorf(apphost.CodeNotFound, "no such pane: %s", p.ID)
	}
	if _, ok := fileKinds[pane.Kind]; !ok {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "pane %s has no media", p.ID)
	}
	if p.Offset < 0 || p.Length < 0 {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "negative offset or length")
	}
	res, err := read(pane, p.Offset, p.Length)
	if err != nil {
		return nil, apphost.Errorf(apphost.CodeInternalError, "%s: %v", pane.Path, err)
	}
	return res, nil
}

// Command は、ペインの中のコマンドの頼み。media- で始まるコマンドは無い（kisui open は serve のもの）。
func (reader) Command(_ context.Context, rq panecmd.Request) (panecmd.Reply, error) {
	return panecmd.Reply{}, fmt.Errorf("unknown command: %q", rq.Cmd)
}

func (reader) OwnerGone() {}

// ReadResult は media.read の結果。`{mime, size, data (base64), eof}`。1 回に返すのは 4 MiB まで。
type ReadResult struct {
	Mime string `json:"mime"`
	Size int64  `json:"size"`
	Data string `json:"data"` // base64
	EOF  bool   `json:"eof"`
}

// read は p のファイルの offset から length バイト（0 なら 1 回の上限）を読む。大きさは読むたびに調べる
// （録画の途中で伸びるファイルも、そのとき見えている分は取れる）。
func read(p apphost.FilePane, offset, length int64) (ReadResult, error) {
	f, fi, err := regular.Open(p.Path)
	if err != nil {
		return ReadResult{}, err
	}
	defer f.Close()
	size := fi.Size()
	offset = min(offset, size)
	n := size - offset
	if length > 0 {
		n = min(n, length)
	}
	n = min(n, readChunk)
	buf := make([]byte, n)
	got, err := f.ReadAt(buf, offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return ReadResult{}, err
	}
	buf = buf[:got]
	return ReadResult{Mime: p.MIME, Size: size, Data: base64.StdEncoding.EncodeToString(buf), EOF: offset+int64(got) >= size}, nil
}
