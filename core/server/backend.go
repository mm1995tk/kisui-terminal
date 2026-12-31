package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/core/server/internal/workspace"
)

// backend は、差し込まれた App の裏の処理（core/apphost）1 つ。App のペインのプロセス（apps.go）とは別のもの。
type backend struct {
	name string
	caps []string
	// files は、App がペインに出すファイル。無ければ nil
	files *apphost.Files
	impl  apphost.Backend
	asks  windowWaits[json.RawMessage] // App の頼み（Host.Ask）が Window の答えを待っている
}

// newBackends は Options.Backends を動かし始める。
func newBackends(s *Server) []*backend {
	out := make([]*backend, len(s.opts.Backends))
	for i, spec := range s.opts.Backends {
		b := &backend{
			name:  spec.Name,
			caps:  spec.Capabilities,
			files: spec.Files,
			impl:  nil,
			asks:  windowWaits[json.RawMessage]{prefix: spec.Name, mu: sync.Mutex{}, next: 0, wait: nil},
		}
		b.impl = spec.New(backendHost{s: s, b: b})
		out[i] = b
	}
	return out
}

// backendOf は、名前 s（要求・通知の method か、ペインの中のコマンドの頼みの cmd）が「<App の名前><sep>」で始まる App。無ければ nil。
func (s *Server) backendOf(name, sep string) *backend {
	for _, b := range s.backends {
		if strings.HasPrefix(name, b.name+sep) {
			return b
		}
	}
	return nil
}

// capabilities は、session.hello で知らせる印。
func (s *Server) capabilities() []string {
	out := []string{CapHandover}
	for _, b := range s.backends {
		out = append(out, b.caps...)
	}
	return append(out, CapCreateCommand, CapCreateCloseOnExit, CapCreateShell, CapCreateRequireDir, CapTermCreateDir, CapPaneCwd, CapPaneRun, CapPaneRelayWait, CapGwsSet, CapPaneFocus, CapProxy, CapProxyResend, CapProxyHold, CapProxyPane)
}

// paneTarget は kisui open の相手（URL でないもの）から欄を作る（ID は付けない）。絶対パスのファイルとして、出せる App に作らせる。
func (s *Server) paneTarget(target string) (workspace.Extra, error) {
	if !filepath.IsAbs(target) {
		return workspace.Extra{}, fmt.Errorf("not an absolute path: %s", target)
	}
	fi, err := os.Stat(target)
	if err != nil {
		return workspace.Extra{}, err
	}
	if !fi.Mode().IsRegular() {
		return workspace.Extra{}, fmt.Errorf("not a file: %s", target)
	}
	var shows []string
	for _, b := range s.backends {
		if b.files == nil {
			continue
		}
		shows = append(shows, b.files.What)
		p, ok, err := b.files.Pane(target, fi.Size())
		if err != nil {
			return workspace.Extra{}, err
		}
		if ok {
			return workspace.Extra{ID: "", Kind: p.Kind, App: "", Path: p.Path, Over: "", MIME: p.MIME, Size: p.Size, EnvPath: "", Ancestors: nil, Launch: nil}, nil
		}
	}
	if len(shows) == 0 {
		return workspace.Extra{}, fmt.Errorf("kisui cannot show files: %s", target)
	}
	return workspace.Extra{}, fmt.Errorf("kisui cannot show this kind of file (it shows %s): %s", strings.Join(shows, "; "), target)
}

// knownExtras は、extras のうち、この serve が知っている種類（App のペインと、差し込まれた App のファイルのペイン）のもの。
func (s *Server) knownExtras(extras []workspace.Extra) []workspace.Extra {
	return slices.DeleteFunc(slices.Clone(extras), func(e workspace.Extra) bool {
		return e.Kind != workspace.KindApp && !slices.ContainsFunc(s.backends, func(b *backend) bool {
			return b.files != nil && slices.Contains(b.files.Kinds, e.Kind)
		})
	})
}

// backendsOwnerGone は、持ち主が替わる（いなくなる）ことを App に知らせる。持ち主が替わるのと前後しないように、mu を持ったまま呼ぶ。
func (s *Server) backendsOwnerGone() {
	for _, b := range s.backends {
		b.impl.OwnerGone()
	}
}

// backendRequest は App の要求を渡す。ほかの要求と違い、srv.opMu の読みロックの外で呼ぶ：App の仕事（DB の SQL など）は長くかかる
// ことがあり、ロックを持ったままだと、その間 serve の引き継ぎ（書きロックを待つ）と、引き継ぎを待つ全部の要求が止まる。
// App は serve の状態（ワークスペース・ターミナル）を変えないので、ロックは要らない。
func (ss *session) backendRequest(ctx context.Context, b *backend, req *rpc.Message) (any, error) {
	if ss.srv.isHandedOver() {
		return nil, errHandedOverRPC()
	}
	if ss.isSuperseded() {
		return nil, errNotOwner()
	}
	if err := ss.needHello(); err != nil {
		return nil, err
	}
	return b.impl.Request(ctx, ss, req.Method, req.Params)
}

// backendNotify は、App の頼み（Host.Ask）への Window の答え。いまの GUI（owner）のものだけを受ける。
func (ss *session) backendNotify(req *rpc.Message) {
	b := ss.srv.backendOf(req.Method, ".")
	if b == nil || ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(req.Params, &p) != nil || p.ID == "" {
		return
	}
	b.asks.deliver(p.ID, req.Params)
}

// backendCmd は、ペインの中のコマンドの頼みを App に渡す（--machine の付いたものは、ここに来る前に paneRelayStart が中継する）。
// 行うのは、呼ぶ側が読みロックを手放してから。
func (b *backend) backendCmd(rq panecmd.Request) (panecmd.Reply, error) {
	return panecmd.Reply{}, &paneCmdLater{run: func(ctx context.Context) (panecmd.Reply, error) {
		return b.impl.Command(ctx, rq)
	}}
}

// backendHost は apphost.Host。
type backendHost struct {
	s *Server
	b *backend
}

func (h backendHost) Log() *slog.Logger         { return h.s.log }
func (h backendHost) Now() time.Time            { return h.s.now() }
func (h backendHost) StateDir() (string, error) { return stateDir() }

func (h backendHost) WhileOwner(from apphost.Client, f func()) bool {
	h.s.mu.Lock()
	defer h.s.mu.Unlock()
	ss, ok := from.(*session)
	if !ok || ss == nil || h.s.owner != ss {
		return false
	}
	f()
	return true
}

func (h backendHost) Pane(workspaceID, id string) (apphost.FilePane, bool) {
	e, ok := h.s.ws.ExtraOf(workspaceID, id)
	return apphost.FilePane{Kind: e.Kind, Path: e.Path, MIME: e.MIME, Size: e.Size}, ok
}

func (h backendHost) Ask(ctx context.Context, q apphost.Question) (json.RawMessage, error) {
	id, ch := h.b.asks.add()
	defer h.b.asks.remove(id)
	params := map[string]any{"id": id}
	maps.Copy(params, q.Params)
	if !h.s.notifyOwner(q.Method, params) {
		return nil, apphost.ErrNoWindow
	}
	select {
	case r := <-ch:
		return r, nil
	case <-time.After(q.Wait):
	case <-ctx.Done(): // 頼んだコマンドが切れた（返事を受け取る相手がいない）
	}
	h.s.notifyOwner(q.Withdraw, map[string]any{"id": id})
	return nil, apphost.ErrNoAnswer
}
