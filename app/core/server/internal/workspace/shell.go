package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/settings"
)

// MaxRequiredDir は、requireDir のときの dir の長さの上限（バイト。Window が覚えるパスの上限と同じ）。
const MaxRequiredDir = 4096

// RequiredDir は、workspace.create の requireDir のときの dir と、term.create の dir（#610）を確かめて、始めるフォルダ（絶対パス）にする。
// ~ と ~/x はこのマシンのホーム。空・~user の形・相対パス・制御文字入り・長すぎるもの・フォルダでないものは、invalid_params で断る
// （data は {reason: "dir", why}。why は "form"（形が違う）か "missing"（フォルダが無い・フォルダでない）。Window がその理由を出す）。
func RequiredDir(v string) (string, *rpc.Error) {
	refuse := func(why, text string) (string, *rpc.Error) {
		e := rpc.Errorf(rpc.CodeInvalidParams, "cannot start a terminal in the folder: %s", text)
		e.Data, _ = json.Marshal(map[string]any{"reason": "dir", "why": why})
		return "", e
	}
	if v == "" || len(v) > MaxRequiredDir || strings.ContainsFunc(v, unicode.IsControl) {
		return refuse("form", "the path is empty, too long, or has a control character")
	}
	dir, ok := settings.ExpandHome(v)
	if !ok || !filepath.IsAbs(dir) {
		return refuse("form", "the path is not an absolute path (only ~ and ~/… are expanded)")
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return refuse("missing", "there is no such folder, or it is not a folder")
	}
	return dir, nil
}

// rememberedShell は、ワークスペース wsID で、Window を通さずに始めるシェル。
func (w *Manager) rememberedShell(wsID string) string {
	w.mu.Lock()
	var sh string
	if st := w.reg[wsID]; st != nil {
		sh = st.shell
	}
	w.mu.Unlock()
	return w.deps.Shells.RememberedShell(sh)
}

// ShellFor は、要求に付いた shell（asked。nil なら付いていない）から、ワークスペース wsID で始めるシェルを決める。
// 覚えるのは、そのシェルを始められたあと（RememberShell）。
func (w *Manager) ShellFor(wsID string, asked *string) (string, error) {
	if asked == nil {
		return w.rememberedShell(wsID), nil
	}
	return w.deps.Shells.AskedShell(*asked)
}

// RememberShell は、要求に付いた shell（asked。nil なら何もしない）で始められたあとに、ワークスペース wsID のシェルとして
// 覚え直す（workspaces.json にも書く）。始められなかった要求のシェルは覚えない。
func (w *Manager) RememberShell(wsID string, asked *string) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.rememberShellLocked(wsID, asked)
}

// rememberShellLocked は recomputeMu を持って呼ぶ。
func (w *Manager) rememberShellLocked(wsID string, asked *string) {
	if asked == nil {
		return
	}
	w.mu.Lock()
	st := w.reg[wsID]
	changed := st != nil && st.shell != *asked
	if changed {
		st.shell = *asked
	}
	w.mu.Unlock()
	if changed {
		w.persist()
	}
}

// usableDir は、Window が渡した startDir（~ と ~/x は、このマシンのホーム）のフォルダ。絶対パスのフォルダでなければ ""。
func usableDir(v string) string {
	if v == "" {
		return ""
	}
	dir, ok := settings.ExpandHome(v)
	if !ok || !filepath.IsAbs(dir) {
		return ""
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	return dir
}
