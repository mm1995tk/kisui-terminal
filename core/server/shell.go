package server

// Window が決める、ターミナルのシェルと始めるフォルダ（#485）。
//
// Window は、手元の設定（[[gui.machines]] の start_dir と shell、手元のマシンは [server] の start_dir と shell）をマシンごとに持ち、
// ターミナルを始める要求に付けて渡す。リモートのマシンの設定ファイルは、だれも書き換えない。
//
//   - workspace.create の startDir：dir が無い・使えないときに始めるフォルダ（そのマシンでのパス。~ と ~/x は、そのマシンのホーム）。
//     これも使えなければ、今までどおり [server] start_dir（無ければ ~）。
//   - workspace.create・term.create・term.restart の shell：始めるシェル（実行できるファイルのパス。~/x も書ける。引数は書けない）。
//     使えなければ、別のシェルに替えずに invalid_params で断る（data.reason は "shell"）。Window で選んだ値なので、Window に理由を出せる。
//   - serve は、Window が最後に渡した shell をワークスペースごとに覚える（wsState.shell）。Window を通さずに始まるシェル（止まった serve が
//     作り直すワークスペース、kisui pane split が足す欄）にも、同じシェルを使うため。shell を付けない要求は、覚えているものを
//     使う。空の shell（""）は「このマシンの既定に戻す」で、覚えていたものを忘れる。
//   - 覚えていたシェルが使えなくなっていたら（消された、など）、断らずにこのマシンの既定で始める（ワークスペースを失わないため）。
//
// このマシンの既定は、[server] shell（このマシンの設定ファイル）、無ければ・実行できなければ $SHELL、それも無ければ /bin/sh。
// [server] の start_dir と shell は、使うたびに読み直す（machineDefaults）。手元のマシンでは、Window の設定と同じファイルなので、
// Window が空（「このマシンの既定」）を渡したときに、起動のときの値でなく、今の設定で決まるようにするため。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/core/config"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// CapCreateShell は session.hello の capabilities に入れる、workspace.create の startDir・shell と、term.create・term.restart の
// shell（上の決まり）を受けられる印。古い serve は workspace.create と term.restart の shell を知らずに無視するので、
// Window はこれを見てから送る。
const CapCreateShell = "workspace.create.shell"

// CapCreateRequireDir は session.hello の capabilities に入れる、workspace.create の requireDir（dir のフォルダでだけ始め、
// 使えなければ断る。#607）を受けられる印。古い serve は requireDir を知らずに無視し、dir が使えないと黙って start_dir で始めるので、
// Window はこれを見てから送る（印が無ければ、パスを開く操作を出さない）。
const CapCreateRequireDir = "workspace.create.requireDir"

// CapTermCreateDir は session.hello の capabilities に入れる、term.create の dir（そのフォルダでだけ始めるペインを足し、
// 使えなければ断る。#610）を受けられる印。古い serve は dir を知らずに無視し、分けるペインの cwd で始めるので、
// Window はこれを見てから送る（印が無ければ、パスを今のタブのペインで開く操作を出さない）。
const CapTermCreateDir = "term.create.dir"

// maxRequiredDir は、requireDir のときの dir の長さの上限（バイト。Window が覚えるパスの上限と同じ）。
const maxRequiredDir = 4096

// requiredDir は、workspace.create の requireDir のときの dir と、term.create の dir（#610）を確かめて、始めるフォルダ（絶対パス）にする。
// ~ と ~/x はこのマシンのホーム。空・~user の形・相対パス・制御文字入り・長すぎるもの・フォルダでないものは、invalid_params で断る
// （data は {reason: "dir", why}。why は "form"（形が違う）か "missing"（フォルダが無い・フォルダでない）。Window がその理由を出す）。
func requiredDir(v string) (string, *rpc.Error) {
	refuse := func(why, text string) (string, *rpc.Error) {
		e := rpc.Errorf(rpc.CodeInvalidParams, "cannot start a terminal in the folder: %s", text)
		e.Data, _ = json.Marshal(map[string]any{"reason": "dir", "why": why})
		return "", e
	}
	if v == "" || len(v) > maxRequiredDir || strings.ContainsFunc(v, unicode.IsControl) {
		return refuse("form", "the path is empty, too long, or has a control character")
	}
	dir, ok := config.ExpandHome(v)
	if !ok || !filepath.IsAbs(dir) {
		return refuse("form", "the path is not an absolute path (only ~ and ~/… are expanded)")
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return refuse("missing", "there is no such folder, or it is not a folder")
	}
	return dir, nil
}

// defaults は、最後に読めた [server] の start_dir と shell（machineDefaults が持つ）。
type defaults struct {
	mu              sync.Mutex
	read            bool // 1 度でも読めたか（読めるまでは、起動のときの Options.StartDir・Shell）
	startDir, shell string
	warned          string // 実行できないと警告した [server] shell（defaultShell）
}

// machineDefaults は、今の設定ファイルの [server] の start_dir と shell（書いていなければ ""）。
// 使うたびに読み直す（Options.ReadDefaults）。serve は長く動き続け、止めるとターミナルが終わるので、起動のときに読んだ値を
// 持ち続けると、設定から消した値が止めるまで残る。読めない・間違いがある間は、最後に読めた値。
func (s *Server) machineDefaults() (startDir, shell string) {
	d := &s.defaults
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.read {
		d.startDir, d.shell = s.opts.StartDir, s.opts.Shell
	}
	if s.opts.ReadDefaults != nil {
		if dir, sh, ok := s.opts.ReadDefaults(); ok {
			d.startDir, d.shell, d.read = dir, sh, true
		}
	}
	return d.startDir, d.shell
}

// defaultShell は、このマシンの既定のシェル。[server] shell が実行できるファイルでなければ（無い、実行の許可が無い）、
// serve を止めずに、ログに警告を出して $SHELL で始める（設定の間違い 1 つで、ターミナルを 1 つも開けなくしないため）。
// 確かめるのは使うたび（ファイルは、設定を読んだあとにも消える・できる）。
func (s *Server) defaultShell() string {
	_, sh := s.machineDefaults()
	if sh == "" {
		return envShell()
	}
	path, err := config.ShellPath(sh)
	d := &s.defaults
	d.mu.Lock()
	defer d.mu.Unlock()
	if err == nil {
		d.warned = ""
		return path
	}
	if d.warned != path { // 同じ間違いは 1 度だけ書く（ターミナルを始めるたびに書かない）
		d.warned = path
		s.log.Warn("[server] shell cannot be run; starting $SHELL instead", "shell", path, "instead", envShell())
	}
	return envShell()
}

// envShell は $SHELL。無ければ /bin/sh。
func envShell() string {
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	return "/bin/sh"
}

// shellError は、Window が渡したシェルが使えないときの返事。path は確かめたパス。
func shellError(path string) *rpc.Error {
	e := rpc.Errorf(rpc.CodeInvalidParams, "the shell is not a file that can be run: %s", path)
	e.Data, _ = json.Marshal(map[string]any{"reason": "shell", "shell": path})
	return e
}

// checkShell は、Window が渡した shell（空でない）を確かめる。使えなければ shellError。
// ただし、このマシンの [server] shell と同じファイルなら、断らずにこのマシンの既定（defaultShell：警告を出して $SHELL）。
// 手元のマシンでは、Window が [server] shell をそのまま渡すので、ここで断ると「[server] shell が使えなくても始める」にならない。
func (w *wsManager) checkShell(asked string) (string, *rpc.Error) {
	path, err := config.ShellPath(asked)
	if err == nil {
		return path, nil
	}
	if _, sh := w.srv.machineDefaults(); sh != "" {
		if own, _ := config.ShellPath(sh); own == path {
			return w.srv.defaultShell(), nil
		}
	}
	return "", shellError(path)
}

// usableShell は、覚えていた shell（空なら無し）から、始めるシェルを決める。使えなければ、このマシンの既定。
func (w *wsManager) usableShell(remembered string) string {
	if remembered == "" {
		return w.srv.defaultShell()
	}
	path, err := config.ShellPath(remembered)
	if err != nil {
		w.srv.log.Warn("the shell of the workspace cannot be run; starting the default shell", "shell", path)
		return w.srv.defaultShell()
	}
	return path
}

// rememberedShell は、ワークスペース wsID で、Window を通さずに始めるシェル。
func (w *wsManager) rememberedShell(wsID string) string {
	w.mu.Lock()
	var sh string
	if st := w.reg[wsID]; st != nil {
		sh = st.shell
	}
	w.mu.Unlock()
	return w.usableShell(sh)
}

// shellFor は、要求に付いた shell（asked。nil なら付いていない）から、ワークスペース wsID で始めるシェルを決める。
// 覚えるのは、そのシェルを始められたあと（rememberShell）。
func (w *wsManager) shellFor(wsID string, asked *string) (string, *rpc.Error) {
	if asked == nil {
		return w.rememberedShell(wsID), nil
	}
	if *asked == "" {
		return w.srv.defaultShell(), nil
	}
	return w.checkShell(*asked)
}

// rememberShell は、要求に付いた shell（asked。nil なら何もしない）で始められたあとに、ワークスペース wsID のシェルとして
// 覚え直す（workspaces.json にも書く）。始められなかった要求のシェルは覚えない。recomputeMu を持って呼ぶ。
func (w *wsManager) rememberShell(wsID string, asked *string) {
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
	dir, ok := config.ExpandHome(v)
	if !ok || !filepath.IsAbs(dir) {
		return ""
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	return dir
}

// shellEnv は、シェル sh を始めるときの環境変数。このマシンの $SHELL（無ければ /bin/sh）と違うシェルなら、SHELL をそのシェルにする
// （中で動くプログラムが $SHELL で開くシェルを、設定したシェルに揃える）。
func shellEnv(sh string, env []string) []string {
	if sh == envShell() {
		return env
	}
	return append(slices.Clip(env), "SHELL="+sh)
}
