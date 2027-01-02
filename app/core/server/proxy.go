package server

// プロキシ（proxy.*。#409）を serve につなぐ所。scope ごとの待ち受け口と記録は app/core/server/internal/proxyscope が持つ。取り決めは
// docs/design/gui-protocol.md の「プロキシ」。

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/proxyscope"
)

// CapProxy は session.hello の capabilities に入れる、proxy.* を受けられる印。
const CapProxy = "proxy"

// CapProxyResend は capabilities に入れる、proxy.resend（記録した通信の要求を書き換えて送り直す。#410）を受けられる印。
const CapProxyResend = "proxy.resend"

// CapProxyHold は capabilities に入れる、proxy.hold・proxy.release（要求を行き先に送る前に止めて、流す・書き換える・捨てる。#411）を
// 受けられる印。
const CapProxyHold = "proxy.hold"

// CapProxyPane は capabilities に入れる、ターミナルを 1 ペインずつ通せる印（#763）：term.create の proxy・proxy.start の termId・
// proxy.layers。
const CapProxyPane = "proxy.pane"

// ProxyCADir はプロキシの認証局を置くフォルダ（kisui の状態を置くフォルダ）。`kisui proxy` も同じものを使う。
func ProxyCADir() (string, error) { return stateDir() }

// proxyDeps は、この serve をプロキシの表に渡す形にする。
func (s *Server) proxyDeps() proxyscope.Deps {
	return proxyscope.Deps{
		Log:     s.log,
		CADir:   s.opts.ProxyCADir,
		RootCAs: s.opts.ProxyRootCAs,
		Notify:  func(method string, params any) { s.notifyOwner(method, params) },
	}
}

// proxyRequest は proxy.* のうち返事のあるもの。扱わないメソッドは handled == false。
func (ss *session) proxyRequest(req *rpc.Message) (res any, err error, handled bool) {
	if !strings.HasPrefix(req.Method, "proxy.") {
		return nil, nil, false
	}
	if err := ss.needHello(); err != nil {
		return nil, err, true
	}
	res, err = ss.srv.proxy.Request(req)
	return res, err, true
}

// proxyHandover は、プロキシの待ち受け口の引き継ぎ。
type proxyHandover struct{ table *proxyscope.Table }

// pause は何もしない。通している最中の接続は渡さないので、止めずに古い serve の側で切れる。
func (h proxyHandover) pause(*undoList) error { return nil }

func (h proxyHandover) collect(st *handoverState, fds *unixsock.FDList, _ []string) (err error) {
	st.Proxy, err = h.table.Collect(fds.Add)
	return err
}

func (h proxyHandover) adopt(st *handoverState, ft *unixsock.FDTable) error {
	h.table.Adopt(st.Proxy, ft.Take)
	return nil
}

func (h proxyHandover) resume() { h.table.Resume() }

// release は、待ち受け口のこちらの分を閉じる。次の serve に渡したものは、あちらの fd で動き続ける。
func (h proxyHandover) release() { h.table.Shutdown() }
