// Package shellinit は、ペインで始めるシェルの引数と環境変数を作る。ユーザーの起動ファイルのあとにも kisui の道具が使え、
// プロンプトの印（OSC 133）が出るようにする。
package shellinit

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/pty"
	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// envShjPathDir は、起動ファイルの包みに「同梱の shj のフォルダ」を渡す環境変数。
const envShjPathDir = "KISUI_SHJ_PATH_DIR"

// envBinPathDir は、起動ファイルの包みに「pbcopy・pbpaste を置いたフォルダ」を渡す環境変数。
const envBinPathDir = "KISUI_BIN_PATH_DIR"

// envKisuiExe は、pbcopy・pbpaste が呼ぶ kisui の実行ファイル。無ければ PATH の kisui を呼ぶ。
const envKisuiExe = "KISUI_EXE"

// envOrigZDOTDIR は、zsh の元の ZDOTDIR（未設定なら空）。ZDOTDIR を kisui の包みに向けるので、元の値を預ける。
const envOrigZDOTDIR = "KISUI_ORIG_ZDOTDIR"

//go:embed init
var initFiles embed.FS

// Command は、ターミナルで始めるシェル sh の引数と環境変数を返す。env は、kisui の環境変数に足す分。
//
// このマシンの $SHELL と違うシェルなら、SHELL をそのシェルにする（中で動くプログラムが $SHELL で開くシェルを、始めたシェルに揃える）。
//
// PATH の先頭に 2 つのフォルダを足す。
//   - pbcopy・pbpaste（kisui clipboard copy / paste を呼ぶ小さなスクリプト）を書き出したフォルダ。
//     シェルの alias でなく実行ファイルにするのは、スクリプトの中から呼ばれても動くように。
//   - 同梱の shj のフォルダ（tools.ShjDir。あれば）。
//
// PATH の先頭に足すだけでは、シェルの起動ファイル（.zshrc・.zprofile・path_helper など）が
// そのあと PATH を組み直して、別の shj や macOS の pbcopy が先になることがある。
// そこで zsh・bash・fish は、ユーザーの起動ファイルを全部読んだあとでこれらのフォルダを
// PATH の先頭に入れ直すように包んで起動する（kitty や Ghostty の shell integration と同じやり方）。
// ユーザーの起動ファイルは書き換えず、今まで通り読まれる。
// 対応しないシェル（sh など）や、包みを書き出せないときは、PATH に足すだけ。
func Command(sh string, env []string, tools apphost.PaneTools) (args, outEnv []string) {
	if sh != pty.DefaultShell() {
		env = append(slices.Clone(env), "SHELL="+sh)
	}
	root, werr := writeInit()
	var dirs []string // 包みに渡す、PATH の先頭に入れ直すフォルダ
	if werr == nil {
		bin := filepath.Join(root, "bin")
		env = apphost.PrependPath(env, bin)
		dirs = append(dirs, envBinPathDir+"="+bin)
	}
	if tools.ShjDir != "" {
		env = apphost.PrependPath(env, tools.ShjDir)
		dirs = append(dirs, envShjPathDir+"="+tools.ShjDir)
	}
	if tools.KisuiExe != "" {
		env = append(slices.Clone(env), envKisuiExe+"="+tools.KisuiExe)
	}
	if len(dirs) == 0 {
		return nil, env
	}
	withDirs := append(slices.Clone(env), dirs...) // 包みが使う

	switch filepath.Base(sh) {
	case "zsh":
		if werr != nil {
			return nil, env
		}
		env = withDirs
		// 元の ZDOTDIR を預け、ZDOTDIR を kisui の包みに向ける。包みが元の ZDOTDIR の起動ファイルを読む。
		return nil, append(env, envOrigZDOTDIR+"="+lookupEnv(env, "ZDOTDIR"), "ZDOTDIR="+filepath.Join(root, "zsh"))
	case "bash":
		if werr != nil {
			return nil, env
		}
		return []string{"--rcfile", filepath.Join(root, "bash", "bashrc")}, withDirs
	case "fish":
		// -C は config.fish を読んだあとに実行される。設定されていない変数は何にも展開されない。
		return []string{"-C", `for d in $` + envBinPathDir + ` $` + envShjPathDir + `; set -gx PATH $d (string match -v -- $d $PATH); end`}, withDirs
	}
	return nil, env
}

// lookupEnv は、シェルが受け取る環境変数（kisui の環境に env を重ねたもの）の key の値。無ければ空。
func lookupEnv(env []string, key string) string {
	v := os.Getenv(key)
	for _, e := range env {
		if x, ok := strings.CutPrefix(e, key+"="); ok {
			v = x
		}
	}
	return v
}

// 書き出すファイル（embed 上の名前 -> 書き出し先）。embed はドットで始まるファイルを含められないので、名前を変える。
var initPaths = map[string]string{
	"init/zsh/zshenv":   "zsh/.zshenv",
	"init/zsh/zprofile": "zsh/.zprofile",
	"init/zsh/zshrc":    "zsh/.zshrc",
	"init/zsh/zlogin":   "zsh/.zlogin",
	"init/zsh/zlogout":  "zsh/.zlogout",
	"init/bash/bashrc":  "bash/bashrc",
	"init/bin/pbcopy":   "bin/pbcopy",
	"init/bin/pbpaste":  "bin/pbpaste",
	"init/bin/arecord":  "bin/arecord",
}

// fileMode は、書き出すファイル dst の許可。bin の下は実行ファイル。
func fileMode(dst string) fs.FileMode {
	if strings.HasPrefix(dst, "bin/") {
		return 0o755
	}
	return 0o644
}

// writeInit は、起動ファイルの包みをユーザーのキャッシュのフォルダに書き出して、そのフォルダを返す。
// 中身が同じなら書き直さない。kisui が同時に何個動いても壊れないよう、一時ファイルに書いて置き換える。
func writeInit() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	root := filepath.Join(base, "kisui-terminal", "shell-integration")
	for src, dst := range initPaths {
		data, err := fs.ReadFile(initFiles, src)
		if err != nil {
			return "", err
		}
		path := filepath.Join(root, dst)
		mode := fileMode(dst)
		if cur, err := regular.ReadFile(path); err == nil && string(cur) == string(data) {
			if fi, err := os.Stat(path); err == nil && fi.Mode().Perm() == mode {
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
		if err != nil {
			return "", err
		}
		_, werr := tmp.Write(data)
		merr := tmp.Chmod(mode)
		cerr := tmp.Close()
		if err := errors.Join(werr, merr, cerr); err != nil {
			os.Remove(tmp.Name())
			return "", err
		}
		if err := os.Rename(tmp.Name(), path); err != nil {
			os.Remove(tmp.Name())
			return "", err
		}
	}
	return root, nil
}
