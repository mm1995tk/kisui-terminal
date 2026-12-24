package server

// serve-primary.rpc：ペインの中のプログラムの頼みを受ける口。serve.rpc（Window との接続）と同じ場所・同じ権限で、
// 1 本の接続で 1 つの頼み（1 行の JSON）を受ける。kisui open・kisui pane などのコマンド（panecmd.go）と、
// ターミナルの場所に App を出させる shj（apprun.go）が使う。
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
	"path/filepath"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
)

type primaryServer struct {
	ln   *net.UnixListener
	path string

	mu    sync.Mutex
	conns map[net.Conn]struct{}
	wg    sync.WaitGroup
}

// maxPrimaryLine は serve-primary.rpc の 1 行の上限。
const maxPrimaryLine = 4 << 20

// primarySocketPath は serve-primary.rpc の場所（serve.rpc と同じディレクトリ）。
func (s *Server) primarySocketPath() string {
	return filepath.Join(filepath.Dir(s.opts.SocketPath), ctl.ServePrimaryName)
}

// startPrimary は serve-primary.rpc を開く。開けなくても serve は動く（ペインの中のコマンドが使えないだけ）。
func (s *Server) startPrimary() {
	path := s.primarySocketPath()
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err == nil {
		err = os.Chmod(path, 0o600)
		if err != nil {
			ln.Close()
		}
	}
	if err != nil {
		s.log.Warn("primary socket", "err", err)
		return
	}
	s.servePrimary(ln.(*net.UnixListener), path)
}

// servePrimary は ln で頼みを受ける。
func (s *Server) servePrimary(ln *net.UnixListener, path string) {
	p := &primaryServer{
		ln:    ln,
		path:  path,
		mu:    sync.Mutex{},
		conns: map[net.Conn]struct{}{},
		wg:    sync.WaitGroup{},
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		ln.Close()
		return
	}
	s.primary = p
	s.mu.Unlock()
	p.wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				if errors.Is(err, os.ErrDeadlineExceeded) && !s.waitHandover() {
					continue // 引き継ぎが失敗した。受け直す
				}
				return
			}
			p.mu.Lock()
			p.conns[c] = struct{}{}
			p.mu.Unlock()
			p.wg.Go(func() {
				s.primaryConn(c)
				p.mu.Lock()
				delete(p.conns, c)
				p.mu.Unlock()
				if !s.isHandedOver() { // 引き継いだあとは、こちらの fd はプロセスと一緒に閉じる
					c.Close()
				}
			})
		}
	})
}

func (s *Server) stopPrimary() {
	s.mu.Lock()
	p := s.primary
	s.primary = nil
	s.mu.Unlock()
	if p == nil {
		return
	}
	p.ln.Close()
	p.mu.Lock()
	for c := range p.conns {
		c.Close()
	}
	p.mu.Unlock()
	p.wg.Wait()
}

// primaryConn は 1 本の接続。最初の行の頼みを行う。
func (s *Server) primaryConn(c net.Conn) {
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
	case rq.Op == ctl.OpApp: // ターミナルの場所に App を出す頼み（apprun.go）
		s.appConn(c, line)
	case rq.Op != "":
		refuse(c, fmt.Sprintf("unknown op: %q", rq.Op))
	case rq.Cmd != "": // ペインの中のコマンド（kisui open など。panecmd.go）
		s.paneCmdConn(c, line)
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
