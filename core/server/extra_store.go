package server

// ターミナルでないペイン（画像・動画・PDF・App）の保存と復元。設計は docs/design/gui-protocol.md の「ワークスペース」9。
//
// workspaces.json（workspace_store.go）と同じフォルダの workspaces-extras.json に書く。workspaces.json に項目を足すと、知らない項目の
// あるファイルを読まない前の版が、ワークスペースを全部失うため。
// 組になる workspaces.json の内容のハッシュを持ち、合わなければ読まない：前の版が workspaces.json だけを書いたあとに、閉じたはずの
// ペインが戻らないように。
//
// 戻すのは、どのファイル（かフォルダ）を開いていたかだけで、App の保存していない編集は戻らない。ターミナルの場所に出していた
// App（extraPane.Over）は、中で待っていたプログラムと一緒に終わるので、保存しない。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// extrasVersion は、書く形の版。
const extrasVersion = 1

// savedExtra は、保存するペイン 1 つ。
type savedExtra struct {
	// ID は保存したときのペインの id。起動し直しても、同じ id で戻す（Window が覚えているペインの並びが、そのまま使えるように）
	ID   string `json:"id"`
	Kind string `json:"kind"`
	App  string `json:"app,omitempty"`
	Path string `json:"path"`
	// EnvPath は、App に渡す PATH（extraPane.EnvPath）
	EnvPath string `json:"envPath,omitempty"`
}

type savedExtraWS struct {
	ID    string       `json:"id"`
	Panes []savedExtra `json:"panes"`
	Focus string       `json:"focus,omitempty"` // フォーカスしているペインが、ここのペインなら、その id
}

type savedExtras struct {
	Version    int            `json:"version"`
	For        string         `json:"for"` // 組になる workspaces.json の内容の SHA-256
	Workspaces []savedExtraWS `json:"workspaces"`
}

// extrasPath は、workspaces.json の path と組になるファイルの場所。
func extrasPath(path string) string { return strings.TrimSuffix(path, ".json") + "-extras.json" }

func hashOf(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// savedExtrasOf は、ワークスペース sts の、保存するペイン。wsManager.mu を持って呼ぶ。
func savedExtrasOf(sts []*wsState) savedExtras {
	out := savedExtras{Version: extrasVersion, For: "", Workspaces: nil}
	for _, st := range sts {
		x := savedExtraWS{ID: st.id, Panes: nil, Focus: ""}
		for _, e := range st.extras {
			if e.Over != "" {
				continue
			}
			x.Panes = append(x.Panes, savedExtra{ID: e.ID, Kind: e.Kind, App: e.App, Path: e.Path, EnvPath: e.EnvPath})
			if e.ID == st.focus {
				x.Focus = e.ID
			}
		}
		if len(x.Panes) > 0 {
			out.Workspaces = append(out.Workspaces, x)
		}
	}
	return out
}

// file は、内容が data の workspaces.json と組になる、ファイルの内容。ペインが 1 つも無ければ nil（ファイルを置かない）。
func (x savedExtras) file(data []byte) []byte {
	if len(x.Workspaces) == 0 {
		return nil
	}
	x.For = hashOf(data)
	b, err := json.MarshalIndent(x, "", "  ")
	if err != nil {
		return nil
	}
	return append(b, '\n')
}

// writeExtras は、workspaces.json の path と組になるファイルを data にする。nil なら消す。
func writeExtras(path string, data []byte) error {
	if data != nil {
		return writeFileAtomic(extrasPath(path), data)
	}
	if err := os.Remove(extrasPath(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// restoredExtras は、1 つのワークスペースに戻すペイン。
type restoredExtras struct {
	panes []extraPane
	focus string
}

// loadExtras は、workspaces.json の path と組になるファイルから、戻すペインをワークスペースの id ごとに返す。もう開けないもの
// （ファイルが無い・その App が無い）は、ログに書いて除く。restore の途中に呼ぶ。
func (w *wsManager) loadExtras(path string) map[string]restoredExtras {
	out := map[string]restoredExtras{}
	data, err := os.ReadFile(extrasPath(path))
	if errors.Is(err, os.ErrNotExist) {
		return out
	}
	w.savedExtras = data // 組になっていなくても、次の persist で書き直すか消す
	var st savedExtras
	if err == nil {
		err = json.Unmarshal(data, &st)
	}
	if err == nil && st.Version != extrasVersion {
		err = errors.New("unsupported version")
	}
	if err != nil {
		w.srv.log.Warn("the panes that are not terminals are not restored", "path", extrasPath(path), "err", err)
		return out
	}
	if pair, err := os.ReadFile(path); err != nil || hashOf(pair) != st.For {
		w.srv.log.Info("the panes that are not terminals are not restored: the workspaces file was written without them", "path", path)
		return out
	}
	used := map[string]bool{}
	for _, x := range st.Workspaces {
		r := restoredExtras{panes: nil, focus: x.Focus}
		for _, p := range x.Panes {
			e, err := w.srv.reopen(p)
			if n := extraIDNum(p.ID); err == nil && (n <= 0 || p.ID != fmt.Sprintf("x%d", n) || used[p.ID]) {
				err = fmt.Errorf("invalid id: %q", p.ID)
			}
			if err != nil {
				w.srv.log.Warn("restore pane", "workspace", x.ID, "pane", p.ID, "path", p.Path, "err", err)
				continue
			}
			used[p.ID] = true
			w.mu.Lock()
			w.nextExtra = max(w.nextExtra, extraIDNum(p.ID))
			w.mu.Unlock()
			r.panes = append(r.panes, e)
		}
		out[x.ID] = r
	}
	return out
}

// reopen は、保存していた p のファイルを開き直すペイン。
func (s *Server) reopen(p savedExtra) (extraPane, error) {
	open := s.paneTarget
	if p.Kind == kindApp {
		open = func(path string) (extraPane, error) { return s.appTarget(p.App, path, p.EnvPath) }
	}
	e, err := open(p.Path)
	if err != nil {
		return e, err
	}
	if e.Kind != p.Kind {
		return e, fmt.Errorf("the file is now another kind: %s", e.Kind)
	}
	e.ID = p.ID
	return e, nil
}
