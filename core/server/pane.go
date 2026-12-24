package server

// 連携している shj が端末のコマンド（Ctrl+`・:sh・:run など）に使う欄。設計は docs/design/gui-protocol.md の「shj のペイン」。
//
// 欄は同じワークスペースの足したターミナルで、kisui serve が term.create と同じように始める。頼むのは
// 名乗りが通った shj（どのペインの shj でも。ctl.PaneRequest。名乗りとは別の接続で 1 回ごと）。見せる・隠すは GUI の状態なので、
// pane.show・pane.hide を GUI に通知するだけにする。shj が終わったら（名乗りの接続が切れたら）その shj の欄を閉じる。

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
)

// paneTailMax は tail で返す行数の上限。
const paneTailMax = 200

// paneConn は ctl.PaneRequest 1 つを受けて、ctl.PaneReply を返す。
func (s *Server) paneConn(c net.Conn, line []byte) {
	var rq ctl.PaneRequest
	if err := json.Unmarshal(line, &rq); err != nil {
		replyPane(c, ctl.PaneReply{
			Error: err.Error(),
			OK:    false,
			ID:    "",
			Alive: false,
			Lines: nil,
		})
		return
	}
	s.opMu.RLock() // 引き継ぎ（handover.go）の間は待つ
	defer s.opMu.RUnlock()
	if s.isHandedOver() {
		replyPane(c, ctl.PaneReply{
			Error: errHandedOver.Error(),
			OK:    false,
			ID:    "",
			Alive: false,
			Lines: nil,
		})
		return
	}
	r, err := s.ws.pane(rq)
	if err != nil {
		r = ctl.PaneReply{
			Error: err.Error(),
			OK:    false,
			ID:    "",
			Alive: false,
			Lines: nil,
		}
	}
	replyPane(c, r)
}

func replyPane(c net.Conn, r ctl.PaneReply) {
	r.OK = r.Error == ""
	b, _ := json.Marshal(r)
	_, _ = c.Write(append(b, '\n'))
}

// claimOf は rq を頼んだ shj が、ペイン rq.TermID で連携している shj かを確かめ、その claim とワークスペースを返す。
func (w *wsManager) claimOf(rq ctl.PaneRequest) (*paneShj, string, error) {
	t, err := w.srv.terms.get(rq.TermID)
	if err != nil {
		return nil, "", err
	}
	t.mu.Lock()
	wsID := t.wsID
	t.mu.Unlock()
	w.mu.Lock()
	defer w.mu.Unlock()
	var claim *paneShj
	if st := w.reg[wsID]; st != nil {
		claim = st.shjIn(rq.TermID)
	}
	if claim == nil || claim.PID != rq.PID {
		return nil, "", errors.New("not the shj of the pane")
	}
	return claim, wsID, nil
}

// ownPane は id が claim の shj の作った欄か。
func (w *wsManager) ownPane(claim *paneShj, id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Contains(claim.panes, id)
}

// pane は rq を行う。頼んだ shj が、そのペインで連携している shj でなければ断る。
// split・open・hide・explorer・changes のほかは、その shj が作った欄にだけ効く。
func (w *wsManager) pane(rq ctl.PaneRequest) (ctl.PaneReply, error) {
	claim, wsID, err := w.claimOf(rq)
	if err != nil {
		return ctl.PaneReply{}, err
	}
	switch rq.Op {
	case "split":
		id, err := w.splitPane(claim, wsID, rq)
		return ctl.PaneReply{
			ID:    id,
			OK:    false,
			Error: "",
			Alive: false,
			Lines: nil,
		}, err
	case "open":
		if rq.Kind == "browser" { // 欄は作らず、GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる
			id, err := w.openURL(wsID, rq.URL)
			return ctl.PaneReply{
				ID:    id,
				OK:    false,
				Error: "",
				Alive: false,
				Lines: nil,
			}, err
		}
		id, err := w.openExtra(claim, wsID, rq)
		return ctl.PaneReply{
			ID:    id,
			OK:    false,
			Error: "",
			Alive: false,
			Lines: nil,
		}, err
	case "hide": // その shj のペインだけを出させる（termId。GUI はそのペインにキーを向けて、ほかを隠す）
		w.notifyFacing(claim, "pane.hide", map[string]any{"workspaceId": wsID, "termId": claim.Pane})
		return ctl.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	case "explorer": // ファイルエクスプローラにキーを向けさせる。GUI の状態なので、通知するだけ
		w.notifyFacing(claim, "explorer.focus", map[string]any{"workspaceId": wsID})
		return ctl.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	case "changes": // サイドバーの CHANGES にキーを向けさせる。explorer と同じく通知するだけ
		w.notifyFacing(claim, "changes.focus", map[string]any{"workspaceId": wsID})
		return ctl.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	case "copied": // shj の中でマウスで選んだ文をコピーした。GUI の「コピーしました」を出させる（#703）
		w.notifyFacing(claim, "toast.copied", map[string]any{"workspaceId": wsID})
		return ctl.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	case "show", "send", "tail", "alive", "close":
	default:
		return ctl.PaneReply{}, fmt.Errorf("unknown op: %q", rq.Op)
	}
	if w.ownExtra(claim, rq.ID) { // ターミナルでない欄に効くのは、見せると閉じるだけ
		switch rq.Op {
		case "show":
			w.notifyFacing(claim, "pane.show", map[string]any{"workspaceId": wsID, "extraId": rq.ID})
			return ctl.PaneReply{
				OK:    false,
				Error: "",
				ID:    "",
				Alive: false,
				Lines: nil,
			}, nil
		case "close":
			if w.srv.apps.unsaved(rq.ID) {
				return ctl.PaneReply{}, busyError(reasonUnsaved)
			}
			w.closeExtra(wsID, rq.ID)
			return ctl.PaneReply{
				OK:    false,
				Error: "",
				ID:    "",
				Alive: false,
				Lines: nil,
			}, nil
		}
	}
	if !w.ownPane(claim, rq.ID) {
		if rq.Op == "alive" { // 閉じたあとに聞かれても、いないだけ
			return ctl.PaneReply{
				OK:    false,
				Error: "",
				ID:    "",
				Alive: false,
				Lines: nil,
			}, nil
		}
		return ctl.PaneReply{}, fmt.Errorf("not a pane of this shj: %s", rq.ID)
	}
	if rq.Op == "close" {
		if w.coverUnsaved(rq.ID) {
			return ctl.PaneReply{}, busyError(reasonUnsaved)
		}
		w.closePane(claim, rq.ID)
		return ctl.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, nil
	}
	pt, err := w.srv.terms.get(rq.ID)
	if rq.Op == "alive" {
		return ctl.PaneReply{
			Alive: err == nil && pt.isAlive(),
			OK:    false,
			Error: "",
			ID:    "",
			Lines: nil,
		}, nil
	}
	if err != nil {
		return ctl.PaneReply{}, err
	}
	switch rq.Op {
	case "show":
		w.notifyFacing(claim, "pane.show", map[string]any{"workspaceId": wsID, "termId": rq.ID})
	case "send":
		text := rq.Text
		if rq.Enter {
			text += "\r"
		}
		ptmx, _ := pt.proc()
		if _, err := ptmx.WriteString(text); err != nil {
			return ctl.PaneReply{}, fmt.Errorf("terminal has exited: %s", rq.ID)
		}
	case "tail":
		return ctl.PaneReply{
			Lines: pt.tailLines(min(max(rq.N, 1), paneTailMax)),
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
		}, nil
	}
	return ctl.PaneReply{
		OK:    false,
		Error: "",
		ID:    "",
		Alive: false,
		Lines: nil,
	}, nil
}

// splitPane は claim の shj の欄を 1 つ足して GUI に出させる。フォルダは cwd（無いか、フォルダでなければ、その shj が
// 動いているペインのシェルの cwd）。
func (w *wsManager) splitPane(claim *paneShj, wsID string, rq ctl.PaneRequest) (string, error) {
	env, err := validEnv(rq.Env)
	if err != nil {
		return "", err
	}
	dir, ok := w.paneDir(wsID, claim.Pane)
	if !ok {
		return "", fmt.Errorf("no such workspace: %s", wsID)
	}
	if fi, err := os.Stat(rq.Cwd); err == nil && fi.IsDir() && rq.Cwd != "" {
		dir = rq.Cwd
	}
	if err := w.srv.needWindow(); err != nil {
		return "", err
	}
	w.recomputeMu.Lock()
	defer w.recomputeMu.Unlock()
	if _, err := w.planSplit(wsID, "", ""); err != nil {
		return "", err
	}
	// shj が足すペインは、その shj が動いているペインが作ったペインとして数える（panereach.go）
	t, err := w.srv.terms.start(termStart{
		id:         "",
		cols:       80,
		rows:       24,
		dir:        dir,
		env:        env,
		wsID:       wsID,
		ancestors:  w.srv.paneAncestors(wsID, claim.Pane),
		shell:      "",
		argv:       nil,
		keepOnExit: false,
		name:       "",
		proxy:      false,
	})
	if err != nil {
		return "", err
	}
	// 確かめてから始めるまでの間に shj が終わっていたら、誰も閉じないので、ここで閉じる。
	w.mu.Lock()
	if !w.reg[wsID].has(claim) {
		w.mu.Unlock()
		w.srv.terms.closeTerm(t.id)
		return "", errors.New("the shj has ended")
	}
	claim.panes = append(claim.panes, t.id)
	w.mu.Unlock()
	w.recomputeLocked() // workspace.changed が先に届くので、GUI は欄を知っている
	w.notifyFacing(claim, "pane.show", map[string]any{"workspaceId": wsID, "termId": t.id})
	return t.id, nil
}

// notifyFacing は、shj claim の頼みで GUI がキーの行き先を変える知らせ（ペインを出す・隠す、ファイルエクスプローラ・CHANGES に
// キーを向ける）を送る。送るのは、claim が、フォーカスしているペインの shj（faces）のときだけ。フォーカスしていないペインの shj
// （エージェントが別のペインで動かしているものなど）の頼みでは、人が打っているキーの行き先も、出ているペインも変えない
// （ペインは作るが、キーは向けない）。
// サイドバーから頼んだ直後の、サイドバーの shj の頼みは通す（faces）。
func (w *wsManager) notifyFacing(claim *paneShj, method string, params map[string]any) {
	if w.faces(claim) {
		w.srv.notifyOwner(method, params)
	}
}

// closePane は claim の shj の欄を終わらせて忘れる。
func (w *wsManager) closePane(claim *paneShj, id string) {
	w.mu.Lock()
	claim.panes = slices.DeleteFunc(claim.panes, func(x string) bool { return x == id })
	w.mu.Unlock()
	w.closeTerminal(id)
}

func (t *terminal) isAlive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.alive
}

// tailLines は画面の最後の n 行。ターミナルの画面は持たないので、残してある出力から制御列を取り除いて行に分ける。
func (t *terminal) tailLines(n int) []string {
	t.mu.Lock()
	_, data := t.ringBytes(0, t.total)
	t.mu.Unlock()
	text := strings.ReplaceAll(ansi.Strip(string(data)), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(strings.TrimRight(text, "\n \t"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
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
