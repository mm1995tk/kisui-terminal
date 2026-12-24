package server

// ファイルを読むだけの、文字のペイン（種類は "text"）。shj を GUI の画面にする計画の、スクロールの試作
// （docs/design/gui-protocol.md の「文字のペイン（試作）」）。`kisui open --text <ファイル>` でだけ開き、ヘルプには出さない。
//
// 中身を作るのは shj（`shj --text-view <ファイル>`）で、ペイン 1 つにつき 1 つ動かす。serve は shj の答えの中を読まず、GUI の
// 要求（text.open・text.lines）と shj の答えをつなぐだけ。スクロールの位置は GUI が持ち、行の範囲を指して取る。
// shj は最初の要求で始め、ペインを閉じるか、textIdle の間要求が無ければ終わらせる（次の要求で始め直す）。

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/internal/rpc"
)

// kindText は文字のペインの種類。ファイルの種類の表（fileKinds）には無い（中身を media.read で取らない）。
const kindText = "text"

const (
	// textIdle の間要求が無い shj は終わらせる。
	textIdle = 10 * time.Minute
	// textTimeout は shj の答えを待つ長さ。
	textTimeout = 20 * time.Second
)

// errTextEnded は、答える前に shj が終わったとき。
var errTextEnded = errors.New("the shj that reads the file ended")

// textManager は、文字のペインの shj を、ペインの id で持つ。
type textManager struct {
	srv *Server
	// command は、ファイル path の行を渡す shj のコマンド（テストが差し替える）。
	command func(path string) *exec.Cmd
	mu      sync.Mutex
	m       map[string]*textSource
}

func newTextManager(srv *Server) *textManager {
	m := textManager{srv: srv, command: shjTextCommand, mu: sync.Mutex{}, m: map[string]*textSource{}}
	return &m
}

// shjTextCommand は `shj --text-view <path>`。shj は kisui と一緒に配ったもの、無ければ PATH のもの。
func shjTextCommand(path string) *exec.Cmd {
	shj := "shj"
	if d := bundledShjDir(); d != "" {
		shj = filepath.Join(d, "shj")
	}
	return exec.Command(shj, "--text-view", path)
}

// textSource は、ファイル 1 つの行を渡す shj。
type textSource struct {
	stdin io.WriteCloser
	idle  *time.Timer
	// ready は最初の答え（opened）が届いたか、届く前に終わったら閉じる。opened と openErr はそのあと変わらない。
	ready   chan struct{}
	opened  json.RawMessage
	openErr error
	done    chan struct{} // shj が終わった

	mu   sync.Mutex // 以下と stdin への書き込みを守る
	next int
	wait map[int]chan json.RawMessage
}

// textMessage は shj からの 1 行のうち、serve が見る項目。
type textMessage struct {
	Event string `json:"event"`
	ID    int    `json:"id"`
	Rev   int    `json:"rev"`
	Error string `json:"error"`
}

// source はペイン e の shj。動いていなければ始める。
func (m *textManager) source(wsID string, e extraPane) (*textSource, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.m[e.ID]; s != nil {
		select {
		case <-s.done: // 終わっている。始め直す
		default:
			s.idle.Reset(textIdle)
			return s, nil
		}
	}
	cmd := m.command(e.Path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	src := textSource{
		stdin:   stdin,
		idle:    time.AfterFunc(textIdle, func() { stdin.Close() }),
		ready:   make(chan struct{}),
		opened:  nil,
		openErr: nil,
		done:    make(chan struct{}),
		mu:      sync.Mutex{},
		next:    0,
		wait:    map[int]chan json.RawMessage{},
	}
	s := &src
	m.m[e.ID] = s
	go func() {
		s.read(stdout, func(rev int) {
			m.srv.notifyOwner("text.changed", map[string]any{"workspaceId": wsID, "id": e.ID, "rev": rev})
		})
		// 読めない行で読むのをやめたときも、shj が書けずに待ち続けないように終わらせる
		s.close()
		_, _ = io.Copy(io.Discard, stdout)
		_ = cmd.Wait()
	}()
	return s, nil
}

// close はペイン id の shj を終わらせる。
func (m *textManager) close(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.m[id]; s != nil {
		s.close()
		delete(m.m, id)
	}
}

// closeAll は全部の shj を終わらせる。
func (m *textManager) closeAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.m {
		s.close()
		delete(m.m, id)
	}
}

// close は shj を終わらせる（標準入力が終わると、shj は終わる）。
func (s *textSource) close() {
	s.idle.Stop()
	s.stdin.Close()
}

// read は shj の出力を、終わるまで読む。色が変わったら changed を呼ぶ。
func (s *textSource) read(out io.Reader, changed func(rev int)) {
	defer close(s.done)
	defer func() {
		select {
		case <-s.ready:
		default:
			s.openErr = errTextEnded
			close(s.ready)
		}
	}()
	r := bufio.NewReader(out)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var msg textMessage
		if json.Unmarshal(line, &msg) != nil {
			return
		}
		switch msg.Event {
		case "opened", "failed":
			s.opened = line
			if msg.Event == "failed" {
				s.openErr = errors.New(msg.Error)
			}
			close(s.ready)
		case "changed":
			changed(msg.Rev)
		case "":
			s.mu.Lock()
			ch := s.wait[msg.ID]
			delete(s.wait, msg.ID)
			s.mu.Unlock()
			if ch != nil {
				ch <- line // 容量 1 で、1 回しか送らない
			}
		}
	}
}

// open は最初の答え（全体の行数と色）。
func (s *textSource) open(ctx context.Context) (json.RawMessage, error) {
	select {
	case <-s.ready:
		return s.opened, s.openErr
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// lines は行 [from, to) の答え。
func (s *textSource) lines(ctx context.Context, from, to int) (json.RawMessage, error) {
	ch := make(chan json.RawMessage, 1)
	s.mu.Lock()
	s.next++
	id := s.next
	s.wait[id] = ch
	_, err := fmt.Fprintf(s.stdin, `{"id":%d,"from":%d,"to":%d}`+"\n", id, from, to)
	s.mu.Unlock()
	if err != nil {
		return nil, errTextEnded
	}
	select {
	case r := <-ch:
		return r, nil
	case <-s.done:
		return nil, errTextEnded
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// isTextRequest は、method が text.* の要求か。
func isTextRequest(req *rpc.Message) bool {
	return !req.IsNotification() && strings.HasPrefix(req.Method, "text.")
}

// textParams は text.* の引数。from と to は text.lines だけが使う。
type textParams struct {
	extraParams
	From int `json:"from"`
	To   int `json:"to"`
}

// textRequest は text.* を振り分ける。db.* と同じく、srv.opMu の読みロックの外で呼ぶ：shj の答えは、ファイルを読む速さしだいで
// 長くかかることがあり、ロックを持ったまま待つと、その間 serve の引き継ぎ（書きロックを待つ）と、引き継ぎを待つ全部の要求が止まる。
func (ss *session) textRequest(ctx context.Context, req *rpc.Message) (any, error) {
	if req.Method != "text.open" && req.Method != "text.lines" {
		return nil, rpc.Errorf(rpc.CodeMethodNotFound, "method not found: %s", req.Method)
	}
	var p textParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return nil, invalidParams(err)
	}
	src, path, err := ss.textSource(p.extraParams)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, textTimeout)
	defer cancel()
	raw, err := src.open(ctx)
	if err == nil && req.Method == "text.lines" {
		raw, err = src.lines(ctx, p.From, p.To)
	}
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternalError, "%s: %v", path, err)
	}
	return raw, nil
}

// textSource は、要求が指すペインの shj（動いていなければ始める）と、そのファイル。ペインの一覧を見て shj を始める間だけ、
// srv.opMu の読みロックを持つ（引き継いだ後の serve が、新しく shj を始めないように）。
func (ss *session) textSource(p extraParams) (*textSource, string, error) {
	ss.srv.opMu.RLock()
	defer ss.srv.opMu.RUnlock()
	if ss.srv.isHandedOver() {
		return nil, "", errHandedOverRPC()
	}
	if ss.isSuperseded() {
		return nil, "", errNotOwner()
	}
	if err := ss.needHello(); err != nil {
		return nil, "", err
	}
	e, ok := ss.srv.ws.extraOf(p.WorkspaceID, p.ID)
	if !ok || e.Kind != kindText {
		return nil, "", rpc.Errorf(rpc.CodeNotFound, "no such text pane: %s", p.ID)
	}
	src, err := ss.srv.texts.source(p.WorkspaceID, e)
	if err != nil {
		return nil, "", rpc.Errorf(rpc.CodeInternalError, "%s: %v", e.Path, err)
	}
	return src, e.Path, nil
}

// textTarget は `kisui open --text` のファイルから、文字のペインを作る（ID は付けない）。開けるかは shj が決める。
func textTarget(target string) (extraPane, error) {
	if !filepath.IsAbs(target) {
		return extraPane{}, fmt.Errorf("not an absolute path: %s", target)
	}
	fi, err := statRegular(target)
	if err != nil {
		return extraPane{}, err
	}
	return extraPane{ID: "", Kind: kindText, App: "", Path: target, MIME: "text/plain", Size: fi.Size(), EnvPath: ""}, nil
}
