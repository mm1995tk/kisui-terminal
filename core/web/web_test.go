package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newTest(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	s, err := New(Options{Host: "kisui.example.com", Assets: fstest.MapFS{"index.html": {Data: []byte("window")}}, Log: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	return s, s.Handler("127.0.0.1:7878")
}

func do(h http.Handler, host, path string, cookie *http.Cookie, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	r.Host = host
	if cookie != nil {
		r.AddCookie(cookie)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func login(t *testing.T, s *Server, h http.Handler) *http.Cookie {
	t.Helper()
	u := s.LoginURL("")
	path := u[strings.Index(u, "/login"):]
	w := do(h, "kisui.example.com", path, nil, nil)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("login: %d", w.Code)
	}
	cs := w.Result().Cookies()
	if len(cs) != 1 || !cs[0].HttpOnly || !cs[0].Secure || cs[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie: %+v", cs)
	}
	return cs[0]
}

func TestLoginIsNeededEvenFromLocalhost(t *testing.T) {
	_, h := newTest(t)
	if w := do(h, "kisui.example.com", "/", nil, nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie: %d", w.Code)
	}
}

func TestOnlyTheHostIsAnswered(t *testing.T) {
	s, h := newTest(t)
	c := login(t, s, h)
	for _, host := range []string{"127.0.0.1:7878", "localhost:7878", "evil.example"} {
		if w := do(h, host, "/", c, nil); w.Code != http.StatusMisdirectedRequest {
			t.Errorf("%s: %d", host, w.Code)
		}
	}
	if w := do(h, "kisui.example.com", "/", c, nil); w.Code != http.StatusOK {
		t.Fatalf("own host: %d", w.Code)
	}
}

func TestLoginLinkWorksOnce(t *testing.T) {
	s, h := newTest(t)
	u := s.LoginURL("")
	path := u[strings.Index(u, "/login"):]
	login(t, s, h)
	if w := do(h, "kisui.example.com", path, nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("second use: %d", w.Code)
	}
	if w := do(h, "kisui.example.com", "/login?token=", nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("empty token: %d", w.Code)
	}
}

func TestWebSocketFromAnotherOriginIsRefused(t *testing.T) {
	s, h := newTest(t)
	c := login(t, s, h)
	w := do(h, "kisui.example.com", "/ws", c, map[string]string{
		"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13",
		"Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ==", "Origin": "https://evil.example",
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross origin: %d", w.Code)
	}
}

func TestValidHost(t *testing.T) {
	for h, want := range map[string]bool{"dev-vm": true, "-oProxyCommand=x": false, "a b": false, "": false, "user@host": true} {
		if validHost(h) != want {
			t.Errorf("%q: want %v", h, want)
		}
	}
}
