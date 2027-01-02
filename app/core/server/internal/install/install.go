// Package install は、このマシンに置かれた kisui と、一緒に配った shj の場所を決める。ペインには、版を上げても変わらない
// フォルダ（current.go）を渡す。
package install

import (
	"os"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

// executable は os.Executable（テストで差し替える）。
var executable = os.Executable

// Executable は、いま動いている実行ファイルの場所。
func Executable() (string, error) { return executable() }

// Dirs は、ペインに渡す kisui と shj の場所。
type Dirs struct {
	Kisui    string // PATH に足す kisui のフォルダ。空なら足さない
	Shj      string // シェルの PATH に足す shj のフォルダ（apphost.PaneTools）。空なら足さない
	KisuiExe string // シェルの道具（pbcopy など）が呼ぶ kisui（apphost.PaneTools）。空なら渡さない
}

// Tools は、シェルから使えるようにするもの。
func (d Dirs) Tools() apphost.PaneTools {
	return apphost.PaneTools{ShjDir: d.Shj, KisuiExe: d.KisuiExe}
}

// Lookup は、ペインに渡す kisui と shj の場所を決める（版によらないフォルダを向け直す）。
// 版によらないフォルダ（current.go）を使えるなら、どれもそのフォルダ（版を上げたあとも今の版を起動する）。
// 使えないとき（ほかのユーザーが書き換えられる場所にあるなど）は、版ごとのフォルダ。
// 実行ファイルの名前が kisui でないとき（go test など）は、kisui のフォルダと実行ファイルは空。
func Lookup() Dirs {
	if cur, err := PointCurrent(); err == nil && cur != "" {
		return Dirs{Kisui: cur, Shj: cur, KisuiExe: filepath.Join(cur, currentLinkKisui)}
	}
	d := Dirs{Shj: bundledShjDir(), Kisui: "", KisuiExe: ""}
	if exe := kisuiExecutable(); exe != "" {
		d.Kisui, d.KisuiExe = filepath.Dir(exe), exe
	}
	return d
}

// WithPath は、kisui のフォルダ（d.Kisui）を env の PATH の先頭に足す。欄の中で kisui open を打てるように
// （Nix のように kisui が PATH に無い配り方でも）。
func (d Dirs) WithPath(env []string) []string {
	if d.Kisui == "" {
		return env
	}
	return apphost.PrependPath(env, d.Kisui)
}

// kisuiExecutable は、この kisui の実行ファイル（シンボリックリンクはたどる）。名前が kisui でないとき（go test など）は空。
func kisuiExecutable() string {
	exe, err := executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if filepath.Base(exe) != "kisui" {
		return ""
	}
	return exe
}
