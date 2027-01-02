package commands

// serve-primary.rpc：ペインの中のプログラムの頼みを受ける口。serve.rpc（Window との接続）と同じ場所・同じ権限で、
// 1 本の接続で 1 つの頼み（1 行の JSON）を受ける。kisui open・kisui pane などのコマンド（command.go）と、
// ターミナルの場所に App を出させる shj（app.go）が使う。
//
// エディタ shj の、ペインで動いていることを名乗る行（docs/protocol.md の「なくしたもの」）は断る。断られた shj は、kisui の外と
// 同じに動く。

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/ctl"
)

// listener は、開いている serve-primary.rpc。
type listener struct {
	ln   *net.UnixListener
	path string

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	wg    sync.WaitGroup
}

// close は、待ち受けと、受けた接続を閉じる。
func (l *listener) close() {
	l.ln.Close()
	l.mu.Lock()
	defer l.mu.Unlock()
	for c := range l.conns {
		c.Close()
	}
}

// maxPrimaryLine は serve-primary.rpc の 1 行の上限。
const maxPrimaryLine = 4 << 20

// Start は serve-primary.rpc を開いて、頼みを受け始める。開けなくても serve は動く（ペインの中のコマンドが使えないだけ）。
func (m *Manager) Start() {
	path := m.deps.SocketPath
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err == nil {
		err = os.Chmod(path, 0o600)
		if err != nil {
			ln.Close()
		}
	}
	if err != nil {
		m.deps.Log.Warn("primary socket", "err", err)
		return
	}
	m.serve(ln.(*net.UnixListener), path)
}

// serve は ln で頼みを受ける。
func (m *Manager) serve(ln *net.UnixListener, path string) {
	l := &listener{
		ln:    ln,
		path:  path,
		mu:    sync.Mutex{},
		conns: map[net.Conn]struct{}{},
		wg:    sync.WaitGroup{},
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		ln.Close()
		return
	}
	m.open = l
	m.mu.Unlock()
	l.wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				if errors.Is(err, os.ErrDeadlineExceeded) && !m.deps.Serving.WaitHandover() {
					continue // 引き継ぎが失敗した。受け直す
				}
				return
			}
			l.mu.Lock()
			l.conns[c] = struct{}{}
			l.mu.Unlock()
			l.wg.Go(func() {
				m.primaryConn(c)
				l.mu.Lock()
				delete(l.conns, c)
				l.mu.Unlock()
				if !m.deps.Serving.HandedOver() { // 引き継いだあとは、こちらの fd はプロセスと一緒に閉じる
					c.Close()
				}
			})
		}
	})
}

// Stop は、頼みを受けるのをやめ、受けた接続を閉じて、終わるのを待つ。
func (m *Manager) Stop() {
	m.mu.Lock()
	l := m.open
	m.open, m.closed = nil, true
	m.mu.Unlock()
	if l == nil {
		return
	}
	l.close()
	l.wg.Wait()
}

// primaryConn は 1 本の接続。最初の行の頼みを行う。
func (m *Manager) primaryConn(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	line, err := bufio.NewReader(io.LimitReader(c, maxPrimaryLine+1)).ReadBytes('\n')
	if err != nil {
		refuse(c, "no request")
		return
	}
	line = bytes.TrimRight(line, "\r\n")
	var rq struct {
		Op  string `json:"op"`
		Cmd string `json:"cmd"`
	}
	if err := json.Unmarshal(line, &rq); err != nil {
		refuse(c, err.Error())
		return
	}
	switch {
	case rq.Op == ctl.OpApp: // ターミナルの場所に App を出す頼み（app.go）
		m.appConn(c, line)
	case rq.Op != "":
		refuse(c, fmt.Sprintf("unknown op: %q", rq.Op))
	case rq.Cmd != "": // ペインの中のコマンド（kisui open など。command.go）
		m.paneCmdConn(c, line)
	default: // 名乗り
		refuse(c, "kisui has no place for a shj in its sidebar any more")
	}
}

// refuse は、頼みを断る 1 行を返す（docs/protocol.md。版の違いで断るときの code は付けない）。
func refuse(c net.Conn, reason string) {
	b, _ := json.Marshal(struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}{OK: false, Error: reason})
	_, _ = c.Write(append(b, '\n'))
}
