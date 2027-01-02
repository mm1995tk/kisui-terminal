package proxyscope

// serve の引き継ぎ（app/core/server/handover.go）。
// 待ち受け口は fd ごと次の serve に渡す（環境変数にポートを持つペインが、引き継いだあとも通信できるように）。
// 記録と、通している最中の接続は渡さない（古い serve が終わると切れる）。要求を止めるのを入れていたこと（#411）も渡さない
// （止めていた要求は接続ごと切れる。次の serve は、止めない所から始まる）。

import (
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"syscall"
)

// Handed は、引き継ぎで渡す scope 1 つ。
type Handed struct {
	Scope string `json:"scope"`
	Term  string `json:"term,omitempty"`
	// Workspace は、ワークスペースごとに通していた版の serve が渡すもの。待ち受け口を知っているペインが残っているので、
	// ワークスペースを閉じるまで、中継だけを続ける
	Workspace string `json:"workspace,omitempty"`
	Recording bool   `json:"recording"`
	FD        int    `json:"fd"`
}

// Collect は、動いている scope を渡す形にする。add は、送る fd の並びに足して、その位置を返す。
func (t *Table) Collect(add func(syscall.Conn) (int, error)) ([]Handed, error) {
	var out []Handed
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, sc := range t.scopes {
		tl, ok := sc.ln.(*net.TCPListener)
		if !ok {
			continue
		}
		fd, err := add(tl)
		if err != nil {
			return nil, fmt.Errorf("proxy %s: %w", sc.key, err)
		}
		out = append(out, Handed{Scope: sc.key, Term: sc.termID, Workspace: sc.wsID, Recording: sc.px.Recording(), FD: fd})
	}
	slices.SortFunc(out, func(a, b Handed) int { return strings.Compare(a.Scope, b.Scope) })
	return out, nil
}

// Adopt は受け取った待ち受け口で scope を作り直す。take は、渡された位置の fd を取り出す。動かし始めるのは Resume。
// 認証局が読めないときは、プロキシだけをあきらめる（ターミナルの引き継ぎは止めない）。
func (t *Table) Adopt(handed []Handed, take func(i int, name string) (*os.File, error)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, hp := range handed {
		f, err := take(hp.FD, "proxy")
		if err != nil {
			t.deps.Log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			continue
		}
		ln, err := net.FileListener(f)
		f.Close()
		if err != nil {
			t.deps.Log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			continue
		}
		ca, err := t.loadCA()
		if err != nil {
			t.deps.Log.Warn("handover: proxy", "scope", hp.Scope, "err", err)
			ln.Close()
			continue
		}
		sc := t.newScope(hp.Scope, hp.Term, hp.Workspace, ln, ca)
		if hp.Recording && hp.Workspace == "" {
			sc.setLayers([]string{layerHTTP})
		} else {
			sc.setLayers(nil)
		}
	}
}

// Resume は引き継いだ scope の待ち受けを始める。
func (t *Table) Resume() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, sc := range t.scopes {
		t.serve(sc)
	}
}
