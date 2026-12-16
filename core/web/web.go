// Package web is "kisui web", a trial of the browser version of kisui-terminal:
// it serves the window's web files and a WebSocket, so that the window opened
// in a browser connects to the machines the way the Tauri shell does (it runs
// "kisui attach" on this machine, or "ssh <host> -- kisui attach").
//
// Every request needs a login, also from localhost (the way in from outside,
// such as a tunnel, comes from 127.0.0.1 too). The first login is a link with a
// one-time token that "kisui web" prints; it sets a session cookie. Passkeys
// come later.
package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// cookieName is the session cookie.
const cookieName = "kisui_session"

// Options are what "kisui web" was started with.
type Options struct {
	// Listen is the address to listen on, such as "127.0.0.1:7878".
	Listen string
	// Assets are the window's web files (the build of ui/gui).
	Assets fs.FS
	// Kisui is the kisui executable that runs "kisui attach" on this machine.
	Kisui string
	// Suffix is the channel's suffix of the configuration directory.
	Suffix string
	// Host is the name browsers open, such as "kisui.example.com" (with
	// ":port" when it is not 443). Only this Host is answered: there is no way
	// in through localhost. Empty means the listening address (for tests).
	Host string
	// CertFile and KeyFile are the TLS certificate and key. Without them it
	// serves plain HTTP, for a tunnel in front that does TLS.
	CertFile, KeyFile string
	// Log is where the login link and errors go.
	Log io.Writer
}

// Server serves the window to browsers.
type Server struct {
	opt Options

	mu       sync.Mutex
	token    string // the one-time login token; "" once used
	sessions map[string]time.Time
}

// New makes a Server with a fresh one-time login token.
func New(opt Options) (*Server, error) {
	tok, err := randomHex(24)
	if err != nil {
		return nil, err
	}
	return &Server{opt: opt, token: tok, sessions: map[string]time.Time{}}, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// LoginURL is the link that logs a browser in, once.
func (s *Server) LoginURL(addr string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	host := s.opt.Host
	if host == "" {
		host = addr
	}
	return fmt.Sprintf("https://%s/login?token=%s", host, s.token)
}

// Serve listens on ln until ctx ends.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: s.Handler(ln.Addr().String()), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	var err error
	if s.opt.CertFile != "" {
		err = srv.ServeTLS(ln, s.opt.CertFile, s.opt.KeyFile)
	} else {
		err = srv.Serve(ln)
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Handler is the HTTP handler. It answers only the Host of the options (or
// addr, the address it listens on, when that is empty): others are refused,
// against DNS rebinding.
func (s *Server) Handler(addr string) http.Handler {
	files := http.FileServerFS(s.opt.Assets)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", s.login)
	mux.Handle("GET /ws", s.authed(http.HandlerFunc(s.ws)))
	mux.Handle("GET /api/ui-language", s.authed(http.HandlerFunc(s.uiLanguage)))
	mux.Handle("GET /", s.authed(files))
	return s.hostCheck(addr, mux)
}

// hostCheck refuses a Host other than the one kisui is opened by, so that a
// page of another site cannot reach kisui through a name of its own that
// points at this machine.
func (s *Server) hostCheck(addr string, next http.Handler) http.Handler {
	want := s.opt.Host
	if want == "" {
		want = addr
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != want && r.Host != strings.TrimSuffix(want, ":443") {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	got := r.URL.Query().Get("token")
	s.mu.Lock()
	valid := s.token != "" && subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
	var id string
	if valid {
		s.token = "" // once
		var err error
		id, err = randomHex(32)
		if err == nil {
			s.sessions[id] = time.Now()
		} else {
			valid = false
		}
	}
	s.mu.Unlock()
	if !valid {
		http.Error(w, "this login link is not valid (it can be used once); restart kisui web for a new one", http.StatusForbidden)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: id, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil || s.opt.Host != "",
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) authed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		s.mu.Lock()
		_, ok := s.sessions[valueOf(c, err)]
		s.mu.Unlock()
		if !ok {
			http.Error(w, "not logged in: open the login link that kisui web printed", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func valueOf(c *http.Cookie, err error) string {
	if err != nil || c == nil {
		return ""
	}
	return c.Value
}

func (s *Server) uiLanguage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, uiLanguageOf(s.opt.Suffix))
}

func (s *Server) ws(w http.ResponseWriter, r *http.Request) {
	// Accept checks that Origin is the page's own host (no OriginPatterns).
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	c.SetReadLimit(4 << 20)
	sess := newSession(s.opt, c)
	err = sess.run(r.Context())
	if err != nil && !strings.Contains(err.Error(), "StatusGoingAway") {
		fmt.Fprintln(s.opt.Log, "web: connection ended:", err)
	}
}
