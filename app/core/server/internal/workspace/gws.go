package workspace

// Window のワークスペース（#502）。設計は docs/design/gui-protocol.md の「ペインの中のコマンド」。
//
// サイドバーのワークスペースは Window（GUI）が持ち、serve は知らない（serve の「ワークスペース」は、Window ではターミナルのタブ 1 つ）。
// kisui pane list に、ペインがどのワークスペースにあるかを出せるように、Window は gws.set {tabs: [{workspaceId, id, name}]} で、
// このマシンのタブそれぞれが入っているワークスペースの id と名前（サイドバーに出ている名前）を知らせる。知らせは、いつも
// このマシンの全部のタブの分で、serve は前に覚えていた対応を丸ごと置き換える（載っていないタブの対応は消す。差分を
// 送らないので、取りこぼしても次の知らせで直る）。覚えた対応は、ワークスペースの保存（workspaces.json）と引き継ぎに
// 載せるので、Window が閉じていても、serve を起動し直しても、kisui pane list は最後に知らされたものを出す。
// タブを閉じれば、その対応も消える。

import (
	"errors"
	"strings"
	"unicode"
)

// GwsRef は Window のワークスペース 1 つ（id と、サイドバーに出ている名前）。知らされていなければ空。
type GwsRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var errNoGwsID = errors.New("the id of the workspace of the window is empty")

// CleanGwsRef は、Window が知らせた（または保存していた）Window のワークスペースを、覚えられる形にする。id が使えない（空・長すぎる・
// 制御文字がある。CleanPaneName）ときだけ断る。名前は断らずに直す：制御文字は空白に替え、長すぎれば MaxPaneName 文字で切る。
// 名前の決まりは Window が持ち、Window の決まりは serve の unicode.IsControl より狭く（C1 の制御文字を通す）、Window は保存してあった記録を
// 読むときに長さを確かめ直さないので、ここで断ると、Window からは直せないまま、そのワークスペースが出なくなる。
func CleanGwsRef(g GwsRef) (GwsRef, error) {
	id, err := CleanPaneName(g.ID)
	if err != nil {
		return GwsRef{}, err
	}
	if id == "" {
		return GwsRef{}, errNoGwsID
	}
	name := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, g.Name))
	if r := []rune(name); len(r) > MaxPaneName {
		name = strings.TrimSpace(string(r[:MaxPaneName]))
	}
	return GwsRef{ID: id, Name: name}, nil
}

// SetGws は、タブ（この serve のワークスペースの id）ごとの Window のワークスペースを tabs に置き換え、変わっていれば保存する。
// tabs に無いタブの対応は消す。もう無いタブの分は捨てる。
func (w *Manager) SetGws(tabs map[string]GwsRef) {
	w.recomputeMu.Lock() // persist は Recompute と同じロックの中で呼ぶ
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	for id, st := range w.reg {
		st.gws = tabs[id]
	}
	w.mu.Unlock()
	w.persist()
}
