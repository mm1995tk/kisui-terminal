package install

import (
	"os"
	"path/filepath"
)

// EnvShjDir は、同梱の shj のあるフォルダを手で指す環境変数。GUI が（Nix のパッケージのように
// kisui の隣に shj が無い配り方のときに）渡す。無ければ kisui の実行ファイルと同じフォルダを見る。
const EnvShjDir = "KISUI_SHJ_DIR"

// bundledShjDir は、kisui と一緒に配った shj のあるフォルダ。無ければ空。
//  1. EnvShjDir（shj が実行できるフォルダを指すときだけ）
//  2. kisui の実行ファイル（シンボリックリンクはたどる）と同じフォルダ。AppImage・.app・リモートのキャッシュは
//     kisui の隣に shj を置く。
func bundledShjDir() string {
	if d := os.Getenv(EnvShjDir); d != "" {
		if hasShj(d) {
			return d
		}
		return ""
	}
	exe, err := executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if d := filepath.Dir(exe); hasShj(d) {
		return d
	}
	return ""
}

func hasShj(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "shj"))
	return err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0
}
