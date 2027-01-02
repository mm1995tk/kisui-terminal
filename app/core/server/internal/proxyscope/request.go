package proxyscope

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/app/core/internal/rpc"
	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
)

// Request は proxy.* の要求 1 つに答える。
func (t *Table) Request(req *rpc.Message) (any, error) {
	var p struct {
		Scope  string `json:"scope"`
		TermID string `json:"termId"`
		ID     int64  `json:"id"`
		// proxy.start の、内蔵ブラウザのページの scope だけ："local" か "remote"
		Loopback string `json:"loopback"`
		// proxy.layers
		Layers []string `json:"layers"`
		// proxy.relay
		Port  int `json:"port"`
		Local int `json:"local"`
		// proxy.resend（#410）
		From      int64       `json:"from"`
		Method    string      `json:"method"`
		URL       string      `json:"url"`
		Headers   [][2]string `json:"headers"`
		Body      *string     `json:"body"`
		ConnectTo string      `json:"connectTo"`
		// proxy.hold・proxy.release（#411）
		On     bool   `json:"on"`
		Action string `json:"action"`
	}
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "invalid params: %v", err)
		}
	}
	noScope := func() error { return rpc.Errorf(rpc.CodeNotFound, "no such proxy: %s", p.Scope) }
	switch req.Method {
	case "proxy.list":
		return map[string]any{"scopes": t.List()}, nil
	case "proxy.start":
		var sc *scope
		loopback := ""
		if p.TermID != "" {
			// 通せるのは、通すものとして作ったペインだけ（ほかのペインのシェルは、待ち受け口を知らない）。やめていたら、また記録する
			if sc = t.get(paneScopePrefix + p.TermID); sc == nil {
				return nil, rpc.Errorf(rpc.CodeNotFound, "the terminal was not created with a proxy: %s", p.TermID)
			}
			sc.setLayers([]string{layerHTTP})
		} else {
			key := p.Scope
			if !scopeName.MatchString(key) || strings.HasPrefix(key, wsScopePrefix) || strings.HasPrefix(key, paneScopePrefix) {
				return nil, rpc.Errorf(rpc.CodeInvalidParams, "scope or termId is required")
			}
			if !slices.Contains([]string{"", loopbackLocal, loopbackRemote}, p.Loopback) {
				return nil, rpc.Errorf(rpc.CodeInvalidParams, "loopback must be %s or %s", loopbackLocal, loopbackRemote)
			}
			var err error
			if sc, err = t.start(key, ""); err != nil {
				return nil, err
			}
			if p.Loopback != "" {
				loopback = sc.px.EnableLoopback(p.Loopback == loopbackRemote)
			}
		}
		info := sc.info()
		info.Loopback = loopback
		return struct {
			Info
			Flows []proxy.Summary `json:"flows"`
		}{info, sc.store.Summaries()}, nil
	case "proxy.relay":
		if p.Port < 1 || p.Port > 65535 || p.Local < 1 || p.Local > 65535 {
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "port and local must be port numbers")
		}
		sc := t.get(p.Scope)
		if sc == nil || !sc.px.RelayLoopback(p.Port, p.Local) {
			return nil, noScope()
		}
		return struct{}{}, nil
	case "proxy.stop":
		if !t.stop(p.Scope) {
			return nil, noScope()
		}
		return struct{}{}, nil
	case "proxy.layers":
		sc := t.get(p.Scope)
		if sc == nil {
			return nil, noScope()
		}
		if err := checkLayers(p.Layers); err != nil {
			return nil, err
		}
		sc.setLayers(p.Layers)
		t.deps.Log.Info("proxy layers", "scope", p.Scope, "layers", p.Layers)
		return map[string]any{"layers": sc.layers(), "holding": sc.px.Holding()}, nil
	case "proxy.flows":
		sc := t.get(p.Scope)
		if sc == nil {
			return nil, noScope()
		}
		return map[string]any{"flows": sc.store.Summaries()}, nil
	case "proxy.detail":
		sc := t.get(p.Scope)
		if sc == nil {
			return nil, noScope()
		}
		d, ok := sc.store.Detail(p.ID)
		if !ok {
			return nil, rpc.Errorf(rpc.CodeNotFound, "no such flow: %d", p.ID)
		}
		return d, nil
	case "proxy.resend":
		sc := t.get(p.Scope)
		if sc == nil {
			return nil, noScope()
		}
		r := proxy.Resend{
			From:      p.From,
			Method:    p.Method,
			URL:       p.URL,
			Header:    p.Headers,
			ConnectTo: p.ConnectTo,
			Body:      nil,
		}
		if p.Body != nil {
			b := []byte(*p.Body)
			r.Body = &b
		}
		sum, err := sc.px.Resend(r)
		if err != nil {
			return nil, resendError(err, p.From)
		}
		return map[string]any{"flow": sum}, nil
	case "proxy.hold":
		sc := t.get(p.Scope)
		// 中継だけしている scope は、通していないのと同じに扱う
		if sc == nil || !sc.px.Recording() {
			return nil, noScope()
		}
		sc.px.SetHold(p.On)
		t.deps.Log.Info("proxy hold", "scope", p.Scope, "on", p.On)
		return map[string]any{"holding": sc.px.Holding()}, nil
	case "proxy.release":
		sc := t.get(p.Scope)
		if sc == nil {
			return nil, noScope()
		}
		r := proxy.Release{ID: p.ID, Drop: false, Edit: nil}
		switch p.Action {
		case "forward":
		case "drop":
			r.Drop = true
		case "edit":
			e := proxy.Resend{
				Method:    p.Method,
				URL:       p.URL,
				Header:    p.Headers,
				ConnectTo: p.ConnectTo,
				From:      0,
				Body:      nil,
			}
			if p.Body != nil {
				b := []byte(*p.Body)
				e.Body = &b
			}
			r.Edit = &e
		default:
			return nil, rpc.Errorf(rpc.CodeInvalidParams, "action must be forward, edit or drop")
		}
		if err := sc.px.Release(r); err != nil {
			return nil, releaseError(err, p.ID)
		}
		return struct{}{}, nil
	}
	return nil, rpc.Errorf(rpc.CodeMethodNotFound, "method not found: %s", req.Method)
}

// releaseError は proxy.release の断り方。
func releaseError(err error, id int64) error {
	var bad *proxy.InvalidRequestError
	switch {
	case errors.Is(err, proxy.ErrNotHeld):
		return rpc.Errorf(rpc.CodeNotFound, "the request is not held: %d", id)
	case errors.As(err, &bad):
		return rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	return rpc.Errorf(rpc.CodeInternalError, "%v", err)
}

// resendError は proxy.resend の断り方。
func resendError(err error, from int64) error {
	var bad *proxy.InvalidRequestError
	switch {
	case errors.Is(err, proxy.ErrNoFlow):
		return rpc.Errorf(rpc.CodeNotFound, "no such flow: %d", from)
	case errors.Is(err, proxy.ErrBusy):
		return rpc.Errorf(rpc.CodeBusy, "%v", err)
	case errors.Is(err, proxy.ErrBodyCut), errors.As(err, &bad):
		return rpc.Errorf(rpc.CodeInvalidParams, "%v", err)
	}
	return rpc.Errorf(rpc.CodeInternalError, "%v", err)
}
