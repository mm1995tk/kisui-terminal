package server

// ssh 先のターミナルの中のプログラム（Claude Code の /voice）に、Window の動くコンピュータのマイクの音を渡す（#717）。
// 設計は docs/design/gui-protocol.md の「マイク（kisui arecord）」。
//
// ターミナルの中の kisui arecord（PATH の arecord。shellinit/bin/arecord）が、serve-primary.rpc に cmd "mic" の頼みを送る。
// serve は Window に mic.start {id, pane, workspaceId, program} を通知し、Window が mic.started {id, error} で答えるのを待つ
// （Window はユーザーに許すかを聞くことがあるので、長く待つ）。許されたら OK の返事の 1 行を書き、そのあとは
// Window の mic.data {id, data}（16kHz・16 bit・モノラルの raw を base64 にしたもの）の中身を、同じ接続にそのまま書き続ける。
// kisui arecord が止められて接続が切れたら、Window に mic.stop {id} を通知してマイクを閉じさせる。
// Window が mic.stopped {id} を送るか、音が micIdle のあいだ届かなければ（Window が切れたなど）、接続を閉じて終わる。
//
// probe（cmd "mic" の Probe）は、Window がつながっているかだけを答える（Claude Code が /voice を有効にするときの試し）。

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
)

// CapMic は、Window が session.hello の capabilities に入れる、mic.start を受けられる印。
const CapMic = "mic"

const (
	// micAnswerWait は、Window が mic.started で答えるのを待つ時間。ユーザーが Dialog に答えるのを待つ。
	micAnswerWait = 2 * time.Minute
	// micIdle は、録っている間に音が届かないまま待つ時間。過ぎたら Window が切れたとみなして終える。
	micIdle = 5 * time.Second
	// micWriteWait は、音を kisui arecord に書くのを待つ時間。
	micWriteWait = 5 * time.Second
)

// micStream は、録っている 1 本の頼み。
type micStream struct {
	started chan string // Window の答え（空なら許された、それ以外は断りの理由）。容量 1
	data    chan []byte // Window から届いた音
	ended   chan struct{}
	endOnce sync.Once
}

func (m *micStream) end() { m.endOnce.Do(func() { close(m.ended) }) }

// micTable は、録っている頼み（id -> micStream）。
type micTable struct {
	mu   sync.Mutex
	next int
	m    map[string]*micStream
}

func (t *micTable) add() (string, *micStream) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.m == nil {
		t.m = map[string]*micStream{}
	}
	t.next++
	id := "a" + strconv.Itoa(t.next)
	ms := &micStream{
		started: make(chan string, 1),
		data:    make(chan []byte, 64),
		ended:   make(chan struct{}),
		endOnce: sync.Once{},
	}
	t.m[id] = ms
	return id, ms
}

func (t *micTable) get(id string) *micStream {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.m[id]
}

func (t *micTable) remove(id string) {
	t.mu.Lock()
	delete(t.m, id)
	t.mu.Unlock()
}

// micPane は、頼みの id と秘密が生きているこの serve のターミナルのものなら、そのターミナルの id と、
// それのあるワークスペース（Window の Terminal tab）の id を返す。
func (s *Server) micPane(rq panecmd.Request) (pane, ws string, err error) {
	t, err := s.terms.get(rq.Pane)
	if err != nil {
		return "", "", errNotAPane
	}
	t.mu.Lock()
	token, wsID, alive := t.token, t.wsID, t.alive
	t.mu.Unlock()
	if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(rq.Token)) != 1 || !alive || wsID == "" {
		return "", "", errNotAPane
	}
	return t.id, wsID, nil
}

// micReady は、マイクを頼める Window（mic.start を受けられるもの）がつながっているか。
func (s *Server) micReady() error {
	caps, ok := s.ownerCapabilities()
	if !ok {
		return &paneCmdError{code: panecmd.CodeNoWindow, msg: errNoWindow.Error()}
	}
	if !slices.Contains(caps, CapMic) {
		return errMicTooOld
	}
	return nil
}

// micProbe は cmd "mic" の Probe。マイクを頼める Window がつながっていれば OK。
func (s *Server) micProbe() (panecmd.Reply, error) {
	return panecmd.Reply{}, s.micReady()
}

// micConn は cmd "mic"（Probe でないもの）の接続 c を、録り終えるまで受け持つ。
func (s *Server) micConn(c net.Conn, rq panecmd.Request) {
	s.opMu.RLock()
	if s.isHandedOver() {
		s.opMu.RUnlock()
		replyPaneCmd(c, panecmd.Reply{
			Error:  errHandedOver.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	pane, ws, err := s.micPane(rq)
	if err != nil {
		s.opMu.RUnlock()
		replyPaneCmd(c, panecmd.Reply{
			Error:  err.Error(),
			Code:   panecmd.CodeNotInPane,
			OK:     false,
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	if err := s.micReady(); err != nil {
		s.opMu.RUnlock()
		r := panecmd.Reply{
			Error:  err.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		}
		if e, ok := errors.AsType[*paneCmdError](err); ok {
			r.Code = e.code
		}
		replyPaneCmd(c, r)
		return
	}
	id, ms := s.mics.add()
	defer s.mics.remove(id)
	ok := s.notifyOwner("mic.start", map[string]any{"id": id, "pane": pane, "workspaceId": ws, "program": rq.Program})
	s.opMu.RUnlock()
	if !ok {
		replyPaneCmd(c, panecmd.Reply{
			Error:  errNoWindow.Error(),
			Code:   panecmd.CodeNoWindow,
			OK:     false,
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	}
	ctx, stop := untilClosed(c)
	defer stop()
	stopWindow := func() { s.notifyOwner("mic.stop", map[string]any{"id": id}) }

	select {
	case why := <-ms.started:
		if why != "" {
			replyPaneCmd(c, panecmd.Reply{
				Error:  why,
				Code:   panecmd.CodeDeclined,
				OK:     false,
				ID:     "",
				Update: nil,
				Panes:  nil,
				Text:   "",
				DB:     nil,
				Result: nil,
			})
			return
		}
	case <-ms.ended:
		replyPaneCmd(c, panecmd.Reply{
			Error:  errMicEnded.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	case <-time.After(micAnswerWait):
		stopWindow()
		replyPaneCmd(c, panecmd.Reply{
			Error:  errMicTimeout.Error(),
			OK:     false,
			Code:   "",
			ID:     "",
			Update: nil,
			Panes:  nil,
			Text:   "",
			DB:     nil,
			Result: nil,
		})
		return
	case <-ctx.Done():
		stopWindow()
		return
	}
	defer stopWindow()
	replyPaneCmd(c, panecmd.Reply{
		OK:     false,
		Error:  "",
		Code:   "",
		ID:     "",
		Update: nil,
		Panes:  nil,
		Text:   "",
		DB:     nil,
		Result: nil,
	})
	idle := time.NewTimer(micIdle)
	defer idle.Stop()
	for {
		select {
		case b := <-ms.data:
			_ = c.SetWriteDeadline(time.Now().Add(micWriteWait))
			if _, err := c.Write(b); err != nil {
				return
			}
			idle.Reset(micIdle)
		case <-idle.C:
			return
		case <-ms.ended:
			return
		case <-ctx.Done():
			return
		}
	}
}

var (
	errMicEnded   = errors.New("the window stopped the microphone")
	errMicTimeout = errors.New("the window did not answer in time")
	errMicTooOld  = errors.New("the kisui-terminal window is too old to lend its microphone (update it)")
)

// micStartedNotify は Window の mic.started {id, error}。
func (ss *session) micStartedNotify(params json.RawMessage) {
	if ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		ID    string `json:"id"`
		Error string `json:"error"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}
	if ms := ss.srv.mics.get(p.ID); ms != nil {
		select {
		case ms.started <- p.Error:
		default: // 2 度目の答えは捨てる
		}
	}
}

// micDataNotify は Window の mic.data {id, data}。届かなくなった（詰まった）音は捨てる。
func (ss *session) micDataNotify(params json.RawMessage) {
	if ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		ID   string `json:"id"`
		Data string `json:"data"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}
	ms := ss.srv.mics.get(p.ID)
	if ms == nil {
		return
	}
	b, err := base64.StdEncoding.DecodeString(p.Data)
	if err != nil || len(b) == 0 {
		return
	}
	select {
	case ms.data <- b:
	default:
	}
}

// micStoppedNotify は Window の mic.stopped {id}（マイクが使えなくなった、ユーザーが止めた）。
func (ss *session) micStoppedNotify(params json.RawMessage) {
	if ss.isSuperseded() || ss.needHello() != nil {
		return
	}
	var p struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}
	if ms := ss.srv.mics.get(p.ID); ms != nil {
		ms.end()
	}
}
