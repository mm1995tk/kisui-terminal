package backend

// Window のターミナルに落とされたファイルを、このマシンの一時フォルダに置く（term.putFile）。Window は、返したパスをターミナルに貼る。
// 設計は docs/design/gui-protocol.md の「ターミナル」。
//
// 置き場は <一時フォルダ>/kisui-drop-<uid>/<落とすたびに変わる名前>/<元のファイル名>。貼ったパスは、kisui serve を入れ替えたあとも
// プログラム（Claude Code など）が読むことがあるので、serve が終わるときには消さず、次に落とされたときに古いものから消す。

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/internal/input"
)

// maxDropSize は、落とせるファイル 1 つの大きさ（バイト）。Window の側（pane-apps/terminal/ui/features/file_drop.ts の MAX_DROP_MB）と同じ。
const maxDropSize = 100 << 20

// dropKeep は、置いたファイルを残す時間。
const dropKeep = 7 * 24 * time.Hour

// maxDropName は、置くファイルの名前の長さ（バイト）。多くのファイルシステムの上限（255）より短くする。
const maxDropName = 200

// putFileParams は term.putFile のパラメータ。
type putFileParams struct {
	TermID string `json:"termId"`
	Name   string `json:"name"` // 始めの要求だけ。元のファイル名
	Path   string `json:"path"` // 続きの要求だけ。始めの要求に返したパス
	Data   string `json:"data"` // base64
	More   bool   `json:"more"` // 続きがある
}

// upload は、続きを待っているファイル。
type upload struct {
	termID string
	size   int64
}

// putFile は、ファイルのひとかたまりを書き、置いたパスを返す。Window は、返事を待ってから次を送る。
func (m *manager) putFile(p putFileParams) (any, error) {
	data, err := base64.StdEncoding.DecodeString(p.Data)
	if err != nil {
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "data is not base64: %v", err)
	}
	m.dropMu.Lock()
	defer m.dropMu.Unlock()
	file, flag := p.Path, os.O_APPEND
	up := upload{termID: p.TermID, size: 0}
	if file != "" {
		// 続きを書けるのは、このターミナルの要求で作ったファイルだけ（Window の言うパスには書かない）
		had, ok := m.uploads[file]
		if !ok || had.termID != p.TermID {
			return nil, apphost.Errorf(apphost.CodeNotFound, "no such upload: %s", file)
		}
		up = had
		delete(m.uploads, file)
	} else {
		flag = os.O_CREATE | os.O_EXCL
		if file, err = newDropPath(p.Name, time.Now()); err != nil {
			return nil, apphost.Errorf(apphost.CodeInternalError, "%v", err)
		}
	}
	up.size += int64(len(data))
	if up.size > maxDropSize {
		_ = os.RemoveAll(filepath.Dir(file))
		return nil, apphost.Errorf(apphost.CodeInvalidParams, "the file is too large (at most %d bytes)", maxDropSize)
	}
	if err := writeDrop(file, flag, data); err != nil {
		_ = os.RemoveAll(filepath.Dir(file))
		return nil, apphost.Errorf(apphost.CodeInternalError, "%v", err)
	}
	if p.More {
		m.uploads[file] = up
	}
	return map[string]any{"path": file}, nil
}

func writeDrop(file string, flag int, data []byte) error {
	f, err := os.OpenFile(file, flag|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// newDropPath は、name のファイルを置くパスを決め、そのフォルダを作る。ついでに古いものを消す。
func newDropPath(name string, now time.Time) (string, error) {
	base := filepath.Join(os.TempDir(), fmt.Sprintf("kisui-drop-%d", os.Getuid()))
	if err := os.Mkdir(base, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	// 一時フォルダには、ほかの利用者も書けることがある。先に作られていたものは使わない
	if err := checkDropDir(base); err != nil {
		return "", err
	}
	removeOldDrops(base, now)
	dir, err := os.MkdirTemp(base, "")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, dropName(name)), nil
}

// checkDropDir は、dir がこの利用者だけのフォルダ（リンクでない・持ち主が自分・0700）かを確かめる。
func checkDropDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.IsDir() || !ok || int(st.Uid) != os.Getuid() || fi.Mode().Perm() != 0o700 {
		return fmt.Errorf("%s is not a private folder of this user", dir)
	}
	return nil
}

// removeOldDrops は、base の中の、dropKeep より前に置いたものを消す。消せないものは残す。
func removeOldDrops(base string, now time.Time) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, e := range entries {
		if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > dropKeep {
			_ = os.RemoveAll(filepath.Join(base, e.Name()))
		}
	}
}

// dropName は、Window の言う名前 name を、フォルダの中の 1 つのファイルの名前にする。拡張子は残す（画像かどうかを、拡張子で
// 見分けるプログラムがある）。制御文字は、貼ったときに端末が解釈するので _ にする。
func dropName(name string) string {
	name = strings.ToValidUTF8(name[strings.LastIndexByte(name, '/')+1:], "_")
	name = strings.Map(func(r rune) rune {
		if input.HasControlChar(string(r)) {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	if len(name) <= maxDropName {
		return name
	}
	ext := path.Ext(name)
	if len(ext) > 20 {
		ext = ""
	}
	cut := maxDropName - len(ext)
	for !utf8.RuneStart(name[cut]) {
		cut--
	}
	return name[:cut] + ext
}
