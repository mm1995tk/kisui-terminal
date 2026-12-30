package server

// ペインの足し方。設計は docs/design/gui-protocol.md の「ペインの配置」。
//
// ペインの並び（分割の木）は、手元の Window が持つ（#747）。serve が決めるのは、どのペインがあるかと、分けてよい大きさかだけ。
// 足したペインを Window がどこに置くかは、頼まれたとおりに Workspace.places で伝える（panePlace）。

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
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

// panePlace は、足した欄を Window がどこに置くか。どれも空なら、Window が決める。
type panePlace struct {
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
func (w *wsManager) checkSplit(target, dir string) error {
	p, err := w.srv.panes.get(target)
	if err != nil {
		return nil
	}
	if p.prog.Screen == nil {
		return nil
	}
	cols, rows := p.prog.Screen.Size()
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
func (w *wsManager) checkRoom(wsID string) error {
	w.mu.Lock()
	x := w.list[wsID]
	w.mu.Unlock()
	if x == nil || slices.ContainsFunc(x.Extras, func(e extraPane) bool { return e.Over == "" }) {
		return nil
	}
	for _, id := range x.Terms {
		if w.checkSplit(id, dirRight) == nil || w.checkSplit(id, dirDown) == nil {
			return nil
		}
	}
	return fmt.Errorf("%w: every pane of the tab is too small to split (at least %d columns or %d rows must be left)", errTooSmall, minSplitCols, minSplitRows)
}

// createPane は term.create。ワークスペース ps.wsID の、want の場所に、ターミナルを足す。asked は要求に付いたシェル（shellFor。
// ps.shell は、これで決めたものに替える）。場所を決めるのと作るのを、recompute と同じロックで 1 つずつにする。
func (w *wsManager) createPane(want splitParams, asked *string, ps paneStart) (*pane, error) {
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	place, err := w.planSplit(ps.wsID, want.Target, want.Dir)
	if err != nil {
		return nil, splitRefusal(err)
	}
	if ps.shell, err = w.shellFor(ps.wsID, asked); err != nil {
		return nil, err
	}
	p, err := w.srv.startPane(ps)
	if err != nil {
		return nil, err
	}
	w.rememberShellLocked(ps.wsID, asked)
	w.placePane(ps.wsID, p.id, place)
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
func (w *wsManager) planSplit(wsID, target, dir string) (panePlace, error) {
	none := panePlace{Target: "", Dir: "", Replaces: ""}
	if !w.has(wsID) {
		return none, fmt.Errorf("%w: %s", errNoWorkspace, wsID)
	}
	if target == "" {
		return none, w.checkRoom(wsID)
	}
	if !validSplitDir(dir) {
		return none, fmt.Errorf("%w: %q", errBadDir, dir)
	}
	if _, isTerm := w.termIn(wsID, target); !isTerm {
		if _, isExtra := w.extraOf(wsID, target); !isExtra {
			return none, fmt.Errorf("%w: %s", errNoPane, target)
		}
	}
	if err := w.checkSplit(target, dir); err != nil {
		return none, err
	}
	return panePlace{Target: target, Dir: dir, Replaces: ""}, nil
}

// placePane は recomputeMu を持って呼ぶ。足した欄 id の場所を、次の recompute で Window に伝える。
func (w *wsManager) placePane(wsID, id string, p panePlace) {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.reg[wsID]
	if st == nil || p == (panePlace{Target: "", Dir: "", Replaces: ""}) {
		return
	}
	if st.places == nil {
		st.places = map[string]panePlace{}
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

// needWindow は、Window がつながっていなければ、その理由のエラー。ペインを足す頼み（kisui pane split・kisui open）は、
// 並びを持つ Window への頼みなので、つながっていなければ、ペインを作らずに断る。
func (s *Server) needWindow() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.owner == nil {
		return &paneCmdError{code: panecmd.CodeNoWindow, msg: errNoWindow.Error()}
	}
	return nil
}
