package workspace

// ペインの足し方。設計は docs/design/gui-protocol.md の「ペインの配置」。
//
// ペインの並び（分割の木）は、手元の Window が持つ（#747）。serve が決めるのは、どのペインがあるかと、分けてよい大きさかだけ。
// 足したペインを Window がどこに置くかは、頼まれたとおりに Workspace.places で伝える（Place）。

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
)

// 欄を分けるときの、分けた後の欄の最小の大きさ（端末の列と行）。
const (
	minSplitCols = 20
	minSplitRows = 5
)

// planSplit の失敗の種類。term.create は、小さすぎるときだけ busy にし、呼ぶ側の誤りは not_found・invalid_params にする。
var (
	errTooSmall    = errors.New("too small")
	errNoWorkspace = errors.New("no such workspace")
	errNoPane      = errors.New("no such pane")
	errBadDir      = errors.New("invalid split direction")
)

// 欄を分ける向き。新しい欄を、その向きの側に置く。
const (
	dirRight = "right"
	dirDown  = "down"
	dirLeft  = "left"
	dirUp    = "up"
)

// Place は、足した欄を Window がどこに置くか。どれも空なら、Window が決める。
type Place struct {
	// Target の欄を Dir の向きに分けて、その側に置く
	Target string `json:"target,omitempty"`
	Dir    string `json:"dir,omitempty"`
	// Replaces の欄と、同じ場所で入れ替える（同じ種類の、ターミナルでない欄を開き直した）
	Replaces string `json:"replaces,omitempty"`
}

// validSplitDir は分けるときの向きとして正しいか。
func validSplitDir(dir string) bool {
	switch dir {
	case dirRight, dirDown, dirLeft, dirUp:
		return true
	}
	return false
}

// checkSplit は target を dir に分けてよいか。分けた後の欄が最小の大きさ（minSplitCols 列・minSplitRows 行）を
// 下回るなら断る。大きさが分かるのはターミナルだけで、ターミナルでない欄は断らない。
func (w *Manager) checkSplit(target, dir string) error {
	p, err := w.deps.Panes.Get(target)
	if err != nil {
		return nil
	}
	if p.Prog.Screen == nil {
		return nil
	}
	cols, rows := p.Prog.Screen.Size()
	switch dir {
	case dirRight, dirLeft:
		if c := cols / 2; c < minSplitCols {
			return fmt.Errorf("%w: the pane is too narrow to split %s: %d columns would be left (at least %d)", errTooSmall, dir, c, minSplitCols)
		}
	case dirDown, dirUp:
		if r := rows / 2; r < minSplitRows {
			return fmt.Errorf("%w: the pane is too short to split %s: %d rows would be left (at least %d)", errTooSmall, dir, r, minSplitRows)
		}
	}
	return nil
}

// checkRoom は、wsID のワークスペースに、分けられる欄が 1 つでもあるか（場所を Window が決める欄を足すとき）。
// どの欄も、右にも下にも分けられなければ断る。
func (w *Manager) checkRoom(wsID string) error {
	w.mu.Lock()
	x := w.list[wsID]
	w.mu.Unlock()
	if x == nil || slices.ContainsFunc(x.Extras, func(e Extra) bool { return e.Over == "" }) {
		return nil
	}
	for _, id := range x.Terms {
		if w.checkSplit(id, dirRight) == nil || w.checkSplit(id, dirDown) == nil {
			return nil
		}
	}
	return fmt.Errorf("%w: every pane of the tab is too small to split (at least %d columns or %d rows must be left)", errTooSmall, minSplitCols, minSplitRows)
}

// CreatePane は term.create。ワークスペース ps.wsID の、want の場所に、ターミナルを足す。asked は要求に付いたシェル（ShellFor。
// ps.shell は、これで決めたものに替える）。場所を決めるのと作るのを、Recompute と同じロックで 1 つずつにする。
func (w *Manager) CreatePane(want SplitParams, asked *string, ps PaneStart) (*Pane, error) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	place, err := w.planSplit(ps.WorkspaceID, want.Target, want.Dir)
	if err != nil {
		return nil, splitRefusal(err)
	}
	if ps.Shell, err = w.ShellFor(ps.WorkspaceID, asked); err != nil {
		return nil, err
	}
	p, err := w.StartPane(ps)
	if err != nil {
		return nil, err
	}
	w.rememberShellLocked(ps.WorkspaceID, asked)
	w.placePane(ps.WorkspaceID, p.ID, place)
	w.recomputeLocked()
	return p, nil
}

// splitRefusal は、planSplit の断り方。
func splitRefusal(err error) *rpc.Error {
	code := rpc.CodeBusy
	switch {
	case errors.Is(err, errNoWorkspace), errors.Is(err, errNoPane):
		code = rpc.CodeNotFound
	case errors.Is(err, errBadDir):
		code = rpc.CodeInvalidParams
	}
	return rpc.Errorf(code, "%v", err)
}

// planSplit は recomputeMu を持って呼ぶ。wsID のワークスペースに足す新しい欄の場所を確かめる。
// target が空なら、場所は Window が決める（checkRoom）。最小の大きさを下回るなら断る。
func (w *Manager) planSplit(wsID, target, dir string) (Place, error) {
	none := Place{Target: "", Dir: "", Replaces: ""}
	if !w.Has(wsID) {
		return none, fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	if target == "" {
		return none, w.checkRoom(wsID)
	}
	if !validSplitDir(dir) {
		return none, fmt.Errorf("%w: %q", errBadDir, dir)
	}
	if _, isTerm := w.termIn(wsID, target); !isTerm {
		if _, isExtra := w.ExtraOf(wsID, target); !isExtra {
			return none, fmt.Errorf("%w: %s", errNoPane, target)
		}
	}
	if err := w.checkSplit(target, dir); err != nil {
		return none, err
	}
	return Place{Target: target, Dir: dir, Replaces: ""}, nil
}

// placePane は recomputeMu を持って呼ぶ。足した欄 id の場所を、次の Recompute で Window に伝える。
func (w *Manager) placePane(wsID, id string, p Place) {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	if st == nil || p == (Place{Target: "", Dir: "", Replaces: ""}) {
		return
	}
	if st.places == nil {
		st.places = map[string]Place{}
	}
	st.places[id] = p
}

// oldLayout は、並びを serve が持っていた版（#747 より前）が残した分割の木。中身は見ずに Window に渡す
// （Window は、自分の記録に無いタブの、最初の並びとして引き取る）。無ければ nil。
func oldLayout(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	return raw
}

// MaxPaneName は欄の名前の長さの上限（文字数）。
const MaxPaneName = 100

// 名前を断る理由。CleanPaneName が返す（errors.Is で見分けられる）。
var (
	errNameTooLong = errors.New("the name is too long")
	errNameControl = errors.New("the name has a control character")
)

// CleanPaneName は kisui pane title の名前を確かめる。前後の空白は落とす。空なら名前を外す。
// 改行などの制御文字と、長すぎる名前は断る。
func CleanPaneName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > MaxPaneName {
		return "", fmt.Errorf("%w (at most %d characters)", errNameTooLong, MaxPaneName)
	}
	if strings.ContainsFunc(s, unicode.IsControl) {
		return "", errNameControl
	}
	return s, nil
}

// SplitFrom は kisui pane split。rq.Pane の欄を rq.Dir に分け、新しい欄でシェルか rq.Argv を動かす。
// 分け方と最小の大きさの決まりは GUI で分けるときと同じ（planSplit）。フォルダは rq.Cwd（フォルダでなければ、打った欄の cwd）。
// rq.Name があれば、新しい欄にその名前を付ける（kisui pane title と同じ決まり。重なれば欄を作らずに断る）。
// ancestors は、新しい欄に持たせる系譜（打った欄から届くように。app/core/server/internal/commands/reach.go）。
func (w *Manager) SplitFrom(wsID string, rq panecmd.Request, ancestors []Origin) (string, error) {
	if !validSplitDir(rq.Dir) {
		return "", fmt.Errorf("%w: %q", errBadDir, rq.Dir)
	}
	env, err := ValidCommand(rq.Argv, rq.Env)
	if err != nil {
		return "", err
	}
	dir := ""
	if fi, err := os.Stat(rq.Cwd); rq.Cwd != "" && err == nil && fi.IsDir() {
		dir = rq.Cwd
	} else {
		var ok bool
		if dir, ok = w.PaneDir(wsID, rq.Pane); !ok {
			return "", fmt.Errorf("%w: %s", errNoWorkspace, wsID)
		}
	}
	name, err := CleanPaneName(rq.Name)
	if err != nil {
		return "", err
	}
	if err := w.deps.Window.NeedWindow(); err != nil {
		return "", err
	}
	// 名前が重ならないことを確かめてから、その名前で作るまでの間、ほかのペインに名前を取らせない（nameMu は recomputeMu より先に取る）
	panes := w.deps.Panes
	panes.nameMu.Lock()
	defer panes.nameMu.Unlock()
	if err := panes.checkNameLocked(name, ""); err != nil {
		return "", err
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	place, err := w.planSplit(wsID, rq.Pane, rq.Dir)
	if err != nil {
		return "", err
	}
	p, err := w.StartPane(PaneStart{
		ID:          "",
		Cols:        startCols,
		Rows:        startRows,
		Dir:         dir,
		Env:         env,
		WorkspaceID: wsID,
		Argv:        rq.Argv,
		Name:        name,
		Ancestors:   ancestors,
		Shell:       "",
		KeepOnExit:  false,
		Proxy:       false,
	})
	if err != nil {
		return "", err
	}
	w.placePane(wsID, p.ID, place)
	w.recomputeLocked() // workspace.changed が先に届くので、GUI は欄を知っている
	w.deps.Window.NotifyOwner("pane.show", map[string]any{"workspaceId": wsID, "termId": p.ID})
	return p.ID, nil
}

// ValidCommand は、新しいペインで動かすコマンド argv（空ならシェル。最初の語は絶対パス）と環境変数 env（"NAME=value"）を
// 確かめ、env を返す（kisui pane split・kisui pane open）。
func ValidCommand(argv, env []string) ([]string, error) {
	e, err := validEnv(env)
	if err != nil {
		return nil, err
	}
	if len(argv) > 0 && !filepath.IsAbs(argv[0]) {
		return nil, fmt.Errorf("not an absolute path: %s", argv[0])
	}
	for _, a := range argv {
		if strings.ContainsRune(a, 0) {
			return nil, errors.New("the command has a NUL character")
		}
	}
	return e, nil
}

// validEnv は欄に渡す環境変数（"NAME=value"）を確かめる。名前が空・"=" が無い・NUL を含むものがあれば断る。
func validEnv(kvs []string) ([]string, error) {
	var env []string
	for _, kv := range kvs {
		k, _, ok := strings.Cut(kv, "=")
		if !ok || k == "" || strings.ContainsRune(kv, 0) {
			return nil, fmt.Errorf("invalid env: %q", kv)
		}
		env = append(env, kv)
	}
	return env, nil
}
