package server

// 引き継ぎで、止めた状態を新しい serve に渡す形にする（handover.go の手順の 3）。

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/unixsock"
)

// collect は、止めた状態を handoverState と、送る fd の並びにする。accepts は、新しい serve が受け取れるもの（handoverMsg.Accepts）。
func (s *Server) collect(ver int, accepts []string) (*handoverState, []int, error) {
	var fds unixsock.FDList
	st, err := s.collectServer(ver, &fds)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range s.handoverParts() {
		if err := p.collect(st, &fds, accepts); err != nil {
			return nil, nil, err
		}
	}
	st.FDs = len(fds)
	return st, fds, nil
}

// collectServer はサーバー全体のもの（serve.rpc の待ち受け・serverId・版・GUI の時刻）。
func (s *Server) collectServer(ver int, fds *unixsock.FDList) (*handoverState, error) {
	st := &handoverState{
		Version:       ver,
		SocketPath:    s.opts.SocketPath,
		PrimaryLn:     -1,
		ServerID:      s.serverID,
		StartedAt:     s.startedAt,
		FDs:           0,
		Listener:      0,
		PrimaryPath:   "",
		LastClient:    time.Time{},
		Rev:           0,
		NextTerm:      0,
		NextWorkspace: 0,
		NextExtra:     0,
		Focus:         "",
		Terms:         nil,
		Workspaces:    nil,
		Links:         nil,
		Proxy:         nil,
		Apps:          nil,
		AppRuns:       nil,
	}
	var err error
	if st.Listener, err = fds.Add(s.ln); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st.Rev = s.rev
	st.LastClient = s.lastClient
	if len(s.sessions) > 0 {
		st.LastClient = s.now() // つながっている GUI は引き継ぎのあとに切れる
	}
	return st, nil
}
