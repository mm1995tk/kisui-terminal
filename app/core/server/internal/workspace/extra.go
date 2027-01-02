package workspace

// ターミナルでない欄（動画・画像・PDF・App）と、URL を GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる通知。設計は docs/design/gui-protocol.md の「ターミナルでないペイン」。
//
// 欄は、ペインの中の kisui open（app/core/server/internal/commands/open.go）が足し、GUI の extra.close で閉じる。どのファイルをどの種類の欄に出すかと、中身を GUI に
// 渡すことは、差し込まれた App（apphost.Files）が受け持つ。URL は欄を作らず、
// GUI に browser.open の通知を送るだけで、ページは GUI が手元のブラウザ（内蔵ブラウザを有効にしていればワークスペースのタブ、無効なら外部ブラウザ）で開く。

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
)

const KindApp = "app"

// Extra はターミナルでない欄。GUI へは Workspace.extras で届く。
type Extra struct {
	ID string `json:"id"`
	// Kind は欄の種類：差し込まれた App のファイルの種類（apphost.Files の Kinds。"video" など）と、"app"（apps.go）。
	Kind string `json:"kind"`
	// App は、動かす App の名前（"app" だけ）。
	App string `json:"app,omitempty"`
	// Path は、出すファイルの絶対パス。App のペインでは、App が開くファイルかフォルダ。
	Path string `json:"path"`
	// Over は、この欄を出す場所のターミナルの id（app/core/server/internal/commands/app.go）。その欄は並びに足さず、Window は、そのターミナルの代わりにこれを出す。
	// 空なら、自分の場所を持つ欄。
	Over string `json:"over,omitempty"`
	// MIME と Size は、GUI が開けるかと、取る量を決めるため。
	MIME string `json:"mime"`
	Size int64  `json:"size"`
	// EnvPath は、App に渡す PATH（開いたペインのシェルのもの）。空なら、この serve のもの。Window には送らない。
	EnvPath string `json:"-"`
	// Ancestors は、このペインを開かせたペインの系譜（app/core/server/internal/commands/reach.go。Pane.Ancestors と同じ形）。Window には送らない。
	Ancestors []Origin `json:"-"`
	// Launch は、App の始め方。nil なら、Path を引数に、この serve の環境変数で始める。Window には送らない。
	Launch *AppLaunch `json:"-"`
}

// maxOpenURL は GUI に外部ブラウザで開かせる URL の長さの上限（バイト）。
const maxOpenURL = 4096

// parseOpenURL は s が外部ブラウザで開いてよい URL（ホストのある http か https。ユーザー名とパスワードを含まない）か確かめ、整えた形を返す。
func parseOpenURL(s string) (string, error) {
	if s == "" || len(s) > maxOpenURL || strings.ContainsFunc(s, unicode.IsControl) {
		return "", fmt.Errorf("invalid URL: %q", s)
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", fmt.Errorf("not an http or https URL: %q", s)
	}
	return u.String(), nil
}

// sameKindExtra は st で kind の欄の id。無ければ ""。App のペインは入れ替えない
// （入れ替えると、その App の保存していない編集が失われる）ので、いつも ""。w.mu を持って呼ぶ。
func sameKindExtra(st *wsState, kind string) string {
	if kind == KindApp {
		return ""
	}
	for _, x := range st.extras {
		if x.Kind == kind {
			return x.ID
		}
	}
	return ""
}

// AddExtra は e をワークスペースの欄に足し、GUI に出させる（閉じるまで残る）。欄は（App のペインを除いて）種類ごとにワークスペースに 1 つで、
// 開いてあればその場所で新しいものと入れ替える（開くたびに増えないように）。
func (w *Manager) AddExtra(wsID string, e Extra) (string, error) {
	if err := w.deps.Window.NeedWindow(); err != nil {
		return "", err
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[wsID]
	if st == nil {
		w.mu.Unlock()
		return "", fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	old := sameKindExtra(st, e.Kind)
	w.mu.Unlock()
	if old == "" { // 入れ替えなら、欄は増えない
		if _, err := w.planSplit(wsID, "", ""); err != nil {
			return "", err
		}
	}
	w.mu.Lock()
	if w.reg[wsID] != st || sameKindExtra(st, e.Kind) != old {
		w.mu.Unlock()
		return "", errors.New("the panes changed; try again")
	}
	w.nextExtra++
	e.ID = fmt.Sprintf("x%d", w.nextExtra)
	// 写しを置き換える（Recompute が渡した写しと、配列を分け合わないように）
	sameKind := func(x Extra) bool { return e.Kind != KindApp && x.Kind == e.Kind }
	st.extras = slices.DeleteFunc(slices.Clone(st.extras), sameKind)
	st.extras = append(st.extras, e)
	w.mu.Unlock()
	// 入れ替えでなければ、場所は Window が決める
	w.placePane(wsID, e.ID, Place{Target: "", Dir: "", Replaces: old})
	w.recomputeLocked() // workspace.changed が先に届くので、GUI は欄を知っている
	w.deps.Window.NotifyOwner("pane.show", map[string]any{"workspaceId": wsID, "extraId": e.ID})
	return e.ID, nil
}

// CloseExtra はワークスペースの、ターミナルでない欄 id を忘れる。ワークスペースの最後のペインだったら、ワークスペースも閉じる。
func (w *Manager) CloseExtra(wsID, id string) {
	// serve を止めている途中に終わった App の欄は、そのまま残す（次の起動で戻すため。ProgramExited と同じ）
	if !w.deps.Serving.IsClosed() {
		w.forgetExtra(wsID, id)
	}
	w.deps.Contents.CloseApp(id) // 待っているプログラム（app/core/server/internal/commands/app.go）には、ペインが消えてから伝わる
}

// forgetExtra は CloseExtra の、一覧から外す部分。
func (w *Manager) forgetExtra(wsID, id string) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	had, left := false, 0
	w.mu.Lock()
	if st := w.reg[wsID]; st != nil {
		had = st.hasExtra(id)
		st.extras = slices.DeleteFunc(slices.Clone(st.extras), func(e Extra) bool { return e.ID == id })
		left = len(st.extras)
	}
	w.mu.Unlock()
	if had && left == 0 && len(w.deps.Panes.in(wsID)) == 0 {
		w.closeLocked(wsID)
		return
	}
	w.recomputeLocked()
}

// OpenURL は URL u を GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる。欄は作らず、browser.open を GUI に通知するだけ
// （リモートのマシンの localhost 系の URL は、GUI が kisui relay の中継越しに開く）。開かせる GUI が（つながっていなくて）いなければ断る。
// 返す ID は空（欄が無い）。
func (w *Manager) OpenURL(wsID, u string) (string, error) {
	u, err := parseOpenURL(u)
	if err != nil {
		return "", err
	}
	w.mu.Lock()
	_, ok := w.reg[wsID]
	w.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	if !w.deps.Window.NotifyOwner("browser.open", map[string]any{"workspaceId": wsID, "url": u}) {
		return "", errors.New("no GUI is connected to open the URL")
	}
	return "", nil
}

// ExtraOf はワークスペースの id の欄。無ければ ok == false。
func (w *Manager) ExtraOf(wsID, id string) (Extra, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	if st == nil {
		return Extra{
			ID:        "",
			Kind:      "",
			Path:      "",
			MIME:      "",
			Size:      0,
			App:       "",
			Over:      "",
			EnvPath:   "",
			Ancestors: nil,
			Launch:    nil,
		}, false
	}
	for _, e := range st.extras {
		if e.ID == id {
			return e, true
		}
	}
	return Extra{
		ID:        "",
		Kind:      "",
		Path:      "",
		MIME:      "",
		Size:      0,
		App:       "",
		Over:      "",
		EnvPath:   "",
		Ancestors: nil,
		Launch:    nil,
	}, false
}

// ExtraIDNum は欄の id（"x<番号>"）の番号。
func ExtraIDNum(id string) int {
	var n int
	fmt.Sscanf(id, "x%d", &n)
	return n
}

// AppLaunch は、App の始め方。ターミナルの場所に出す App では、頼んだプログラムのもの。
type AppLaunch struct {
	Args []string `json:"args,omitempty"`
	Dir  string   `json:"dir"`
	Env  []string `json:"env,omitempty"`
}

// AddOver は、ターミナル e.Over の場所に出すペイン e を、ワークスペース wsID に足す。id を振ってから start で中身を始め、
// 始められなければ、足さなかったことにする。1 つのターミナルの場所に出せるのは 1 つだけ。start は recomputeMu を持って呼ぶ。
func (w *Manager) AddOver(wsID string, e Extra, start func(e Extra) error) error {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	w.mu.Lock()
	st := w.reg[wsID]
	if st == nil {
		w.mu.Unlock()
		return fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	if slices.ContainsFunc(st.extras, func(x Extra) bool { return x.Over == e.Over }) {
		w.mu.Unlock()
		return errors.New("the terminal already shows an app")
	}
	w.nextExtra++
	e.ID = fmt.Sprintf("x%d", w.nextExtra)
	st.extras = append(slices.Clone(st.extras), e)
	w.mu.Unlock()
	if err := start(e); err != nil {
		w.mu.Lock()
		st.extras = slices.DeleteFunc(slices.Clone(st.extras), func(x Extra) bool { return x.ID == e.ID })
		w.mu.Unlock()
		return err
	}
	w.recomputeLocked()
	return nil
}

// coverUnsaved は、ターミナル term の場所に出している App に、保存していないものがあるか。
func (w *Manager) coverUnsaved(term string) bool {
	var over []Extra
	w.mu.Lock()
	for _, st := range w.reg {
		for _, e := range st.extras {
			if e.Over == term {
				over = append(over, e)
			}
		}
	}
	w.mu.Unlock()
	return slices.ContainsFunc(over, func(e Extra) bool { return w.deps.Contents.ProgramOf(e).State().Loses == apphost.LosesUnsaved })
}

// closeOver は、閉じたターミナル term の場所に出していた App のペインを閉じる。recomputeMu を持って呼ぶ（一覧は作り直さない）。
func (w *Manager) closeOver(term string) {
	var closed []string
	w.mu.Lock()
	for _, st := range w.reg {
		st.extras = slices.DeleteFunc(slices.Clone(st.extras), func(e Extra) bool {
			if e.Over != term {
				return false
			}
			closed = append(closed, e.ID)
			return true
		})
	}
	w.mu.Unlock()
	for _, id := range closed {
		w.deps.Contents.CloseApp(id)
	}
}
