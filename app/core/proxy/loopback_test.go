package proxy_test

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
)

// 別名の付け方は、画面（pane-apps/browser/ui/features/loopback.ts）と同じ例で確かめる。
func TestLoopbackAliasesMatchTheWindow(t *testing.T) {
	data, err := os.ReadFile("testdata/loopback.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Base    string      `json:"base"`
		Aliases [][2]string `json:"aliases"`
		Others  []string    `json:"others"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	// 行き先は、受け取った X-Alias を X-Original にし、links を Link にして返す
	var links []string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header()["X-Original"] = r.Header["X-Alias"]
		w.Header()["X-Query"] = []string{r.URL.RawQuery}
		w.Header()["Link"] = links
	}))
	defer up.Close()
	p, _, ca, addr := startProxy(t, nil)
	base := p.EnableLoopback(false)
	here := func(s string) string { return strings.ReplaceAll(s, c.Base, base) }
	header := http.Header{}
	for _, u := range c.Others {
		links = append(links, here(u))
	}
	for _, a := range c.Aliases {
		header.Add("X-Alias", here(a[1]))
		links = append(links, a[0])
	}
	header.Add("X-Alias", here("ip4--192-0-2-1.k0123.localhost")) // ループバックでないアドレスには戻さない
	// クエリの中（百分率で書かれた URL）の別名も戻す
	resp := get(t, clientVia(t, addr, ca.Pool()), up.URL+"/?"+here("to=http%3A%2F%2Fapp.k0123.localhost%3A8000%2F&n=ip4--127-0-0-1.k0123.localhost"), header)
	if got := resp.Header.Get("X-Query"); got != "to=http%3A%2F%2Fapp.localhost%3A8000%2F&n=127.0.0.1" {
		t.Errorf("query = %s", got)
	}
	originals, aliased := resp.Header["X-Original"], resp.Header["Link"]
	if len(originals) != len(c.Aliases)+1 || len(aliased) != len(links) {
		t.Fatalf("%d originals, %d links", len(originals), len(aliased))
	}
	for i, u := range c.Others {
		if aliased[i] != here(u) {
			t.Errorf("%s was changed to %s", u, aliased[i])
		}
	}
	for i, a := range c.Aliases {
		if got := aliased[len(c.Others)+i]; got != here(a[1]) {
			t.Errorf("alias of %s = %s, want %s", a[0], got, here(a[1]))
		}
		if originals[i] != a[0] {
			t.Errorf("original of %s = %s, want %s", a[1], originals[i], a[0])
		}
	}
	if got := originals[len(c.Aliases)]; got != "ip4--192-0-2-1.localhost" {
		t.Errorf("not a loopback = %s", got)
	}
}

// 応答のヘッダーの、ループバックを指す名前は、別名に替えてページに返す。
func TestLoopbackRenamesResponseHeaders(t *testing.T) {
	sent := http.Header{}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { maps.Copy(w.Header(), sent) }))
	defer up.Close()
	p, _, ca, addr := startProxyWith(t, nil, hostsOnly(nil))
	base := p.EnableLoopback(false)
	c := clientVia(t, addr, ca.Pool())
	sent = http.Header{
		"Location":                    {"http://localhost:8000/next?u=http://localhost:9"},
		"Access-Control-Allow-Origin": {"http://localhost:8000"},
		"Content-Security-Policy":     {"default-src 'self'; connect-src ws://localhost:* https://example.com"},
		"Link":                        {"<http://localhost:8000/a.css>; rel=preload, <http://127.0.0.1:9/b.js>; rel=preload"},
		"Set-Cookie": {
			"a=1; Path=/; Domain=localhost; HttpOnly",
			"b=domain=localhost; Path=/",
			"c=1; Domain=example.com",
		},
	}
	want := http.Header{
		"Location":                    {"http://" + base + ":8000/next?u=http://localhost:9"},
		"Access-Control-Allow-Origin": {"http://" + base + ":8000"},
		"Content-Security-Policy":     {"default-src 'self'; connect-src ws://localhost:* ws://" + base + ":* https://example.com"},
		"Link":                        {"<http://" + base + ":8000/a.css>; rel=preload, <http://ip4--127-0-0-1." + base + ":9/b.js>; rel=preload"},
		"Set-Cookie":                  {"a=1; Path=/; HttpOnly", "b=domain=localhost; Path=/", "c=1; Domain=example.com"},
	}
	got := get(t, c, aliasOf(t, up.URL, base).String(), nil).Header
	for name, vs := range want {
		if !slices.Equal(got[name], vs) {
			t.Errorf("%s = %q, want %q", name, got[name], vs)
		}
	}
	sent = http.Header{"Set-Cookie": {"a=1; Domain=.app.localhost"}}
	got = get(t, c, aliasOf(t, up.URL, "x.app."+base).String(), nil).Header
	if want := []string{"a=1; Domain=app." + base}; !slices.Equal(got["Set-Cookie"], want) {
		t.Errorf("cookie of a parent = %q, want %q", got["Set-Cookie"], want)
	}
}

// aliasOf は、srvURL（http://127.0.0.1:<ポート>）と同じポートの、別名 base の URL。
func aliasOf(t *testing.T, srvURL, base string) *url.URL {
	t.Helper()
	u, err := url.Parse(srvURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Host = base + ":" + u.Port()
	return u
}

func portOf(t *testing.T, srvURL string) int {
	t.Helper()
	u, err := url.Parse(srvURL)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// 別名で開いたページは、行き先からも記録からも、localhost で開いたのと同じに見える。
func TestPageOnTheAliasReachesLocalhost(t *testing.T) {
	var mu sync.Mutex
	var got *http.Request
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = r
		mu.Unlock()
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
		w.Header().Set("Location", "http://"+r.Host+"/next")
		w.Header().Add("Set-Cookie", "s=1; Domain=localhost")
		w.WriteHeader(http.StatusFound)
	}))
	defer up.Close()
	p, store, ca, addr := startProxy(t, nil)
	base := p.EnableLoopback(false)
	if again := p.EnableLoopback(false); again != base {
		t.Fatalf("the alias changed: %s, %s", base, again)
	}
	c := clientVia(t, addr, ca.Pool())
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	u := aliasOf(t, up.URL, base)
	origin := u.String()
	want := "localhost:" + u.Port()

	req, _ := http.NewRequest("GET", origin+"/a?back="+url.QueryEscape(origin), nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Referer", origin+"/")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	mu.Lock()
	defer mu.Unlock()
	if got.Host != want || got.Header.Get("Origin") != "http://"+want || got.Header.Get("Referer") != "http://"+want+"/" || got.URL.Query().Get("back") != "http://"+want {
		t.Errorf("the server saw %s %s, headers %v", got.Host, got.URL, got.Header)
	}
	if resp.Header.Get("Location") != origin+"/next" || resp.Header.Get("Access-Control-Allow-Origin") != origin || resp.Header.Get("Set-Cookie") != "s=1" {
		t.Errorf("the page got %v", resp.Header)
	}
	f := waitDone(t, store, 1)[0]
	if f.Host != want || strings.Contains(f.Path, base) {
		t.Errorf("recorded %s%s", f.Host, f.Path)
	}
	d, _ := store.Detail(f.ID)
	for _, kv := range append(d.ReqHeaders, d.RespHeaders...) {
		if strings.Contains(kv[1], base) {
			t.Errorf("the record shows the alias: %v", kv)
		}
	}
	if !slices.Contains(d.RespHeaders, [2]string{"Location", "http://" + want + "/next"}) {
		t.Errorf("the record does not show the headers as sent: %v", d.RespHeaders)
	}
}

// https の別名には、プロキシの認証局の証明書を見せ、行き先の証明書は元の名前で確かめる。macOS の WebView と同じ CONNECT で届く。
func TestHTTPSPageOnTheAlias(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Host) }))
	defer up.Close()
	p, _, ca, addr := startProxy(t, upstreamPool(up))
	c := clientVia(t, addr, ca.Pool())
	// httptest の証明書は 127.0.0.1 のもの
	u := aliasOf(t, up.URL, "ip4--127-0-0-1."+p.EnableLoopback(false))
	resp, err := c.Get(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "127.0.0.1:"+u.Port() {
		t.Errorf("the server saw %q", body)
	}
}

// `*.localhost` は、OS の名前の引き方に頼らずに、このマシンにつなぐ。
func TestSubdomainOfLocalhostIsDialed(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Host) }))
	defer up.Close()
	p, _, ca, addr := startProxy(t, nil)
	u := aliasOf(t, up.URL, "app."+p.EnableLoopback(false))
	resp, err := clientVia(t, addr, ca.Pool()).Get(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "app.localhost:"+u.Port() {
		t.Errorf("the server saw %q", body)
	}
}

// リモートのマシンのループバックは、中継の待ち受け口につなぐ。中継していないポートは、このマシンの同じポートにつながずに断る。
func TestRemoteLoopbackGoesThroughTheRelay(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Host) }))
	defer up.Close()
	p, store, ca, addr := startProxy(t, nil)
	if p.RelayLoopback(3000, 1) {
		t.Error("a relay was kept without the alias")
	}
	base := p.EnableLoopback(true)
	p.RelayLoopback(3000, portOf(t, up.URL))
	c := clientVia(t, addr, ca.Pool())

	resp, err := c.Get("http://" + base + ":3000/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "localhost:3000" {
		t.Errorf("the server saw %q", body)
	}
	// このマシンの同じ番号のポート（up）に届いてはいけない
	resp, err = c.Get(aliasOf(t, up.URL, base).String())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway || resp.Header.Get(proxy.FailureHeader) == "" {
		t.Errorf("a port without a relay: %d %v", resp.StatusCode, resp.Header)
	}
	// localhost の中継には、localhost のほかの書き方だけを通す（127.0.0.2 の同じポートは、リモートの別のサービス）
	for host, want := range map[string]int{
		"app.":            http.StatusOK,
		"ip4--127-0-0-1.": http.StatusOK,
		"ip4--0-0-0-0.":   http.StatusOK,
		"ip6--1.":         http.StatusOK,
		"ip4--127-0-0-2.": http.StatusBadGateway,
	} {
		for _, dot := range []string{"", "."} {
			if host == "ip6--1." && dot != "" {
				continue // `[::1].` は、ホストとして正しくない
			}
			resp, err := c.Get("http://" + host + base + dot + ":3000/")
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != want {
				t.Errorf("%s%s = %d, want %d", host, dot, resp.StatusCode, want)
			}
		}
	}
	list := waitDone(t, store, 11)
	if list[0].Host != "localhost:3000" || list[1].State != proxy.StateFailed {
		t.Errorf("flows = %+v", list)
	}
	// 送り直しも、同じ
	send := func(u string) error {
		_, err := p.Resend(proxy.Resend{From: list[0].ID, Method: "GET", URL: u, Header: nil, ConnectTo: "", Body: nil})
		return err
	}
	if err := send("http://localhost:3000/again"); err != nil {
		t.Error(err)
	}
	if err := send("http://localhost:" + strconv.Itoa(portOf(t, up.URL)) + "/"); err == nil {
		t.Error("resent to the same port of this machine")
	}
	if err := send("http://127.0.0.2:3000/"); err == nil {
		t.Error("resent 127.0.0.2 to localhost")
	}
	if f := waitDone(t, store, 12)[11]; f.Status != http.StatusOK {
		t.Errorf("resent = %+v", f)
	}
}

// 別名を使っていないプロキシ（ターミナルの Pane）は、ヘッダーを書き換えない。
func TestWithoutTheAliasHeadersStay(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:8000")
	}))
	defer up.Close()
	_, _, ca, addr := startProxy(t, nil)
	resp, err := clientVia(t, addr, ca.Pool()).Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:8000" {
		t.Errorf("the header was changed to %q", got)
	}
}

// WebSocket は、macOS の WebView が使う CONNECT でも、WebKitGTK が使う ws: の絶対 URL でも通り、行き先には元の名前で届く。
func TestWebSocketOnTheAlias(t *testing.T) {
	seen := make(chan string, 2)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Host + " " + r.Header.Get("Origin")
		w.Header().Set("Upgrade", "websocket")
		w.Header().Set("Connection", "Upgrade")
		w.WriteHeader(http.StatusSwitchingProtocols)
	}))
	defer up.Close()
	p, _, _, addr := startProxy(t, nil)
	host := aliasOf(t, up.URL, p.EnableLoopback(false)).Host
	head := "Host: " + host + "\r\nOrigin: http://" + host + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"
	want := "localhost:" + strconv.Itoa(portOf(t, up.URL))
	for name, sent := range map[string]string{
		"CONNECT": "CONNECT " + host + " HTTP/1.1\r\nHost: " + host + "\r\n\r\nGET /ws HTTP/1.1\r\n" + head,
		"ws:":     "GET ws://" + host + "/ws HTTP/1.1\r\n" + head,
	} {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(c, sent)
		select {
		case got := <-seen:
			if got != want+" http://"+want {
				t.Errorf("%s: the server saw %q", name, got)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%s did not reach the server", name)
		}
		_ = c.Close()
	}
}

// listenOn は、IP アドレス ip の port（0 なら空いているポート）で、どの要求にも name を返すサーバーを動かす。待ち受けられなければ（macOS の
// 127.0.0.2 など）、テストを飛ばす。
func listenOn(t *testing.T, ip string, port int, name string) *httptest.Server {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, strconv.Itoa(port)))
	if err != nil {
		t.Skipf("cannot listen on %s: %v", ip, err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, name) }))
	_ = srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

// 引ける `*.localhost`（/etc/hosts に書いた VM の名前など）には、引いたアドレスにつなぐ。引けないときだけ、localhost につなぐ。
func TestSubdomainOfLocalhostIsDialedAsResolved(t *testing.T) {
	other := listenOn(t, "127.0.0.2", 0, "other")
	port := portOf(t, other.URL)
	listenOn(t, "127.0.0.1", port, "localhost")
	p, _, ca, addr := startProxyWith(t, nil, hostsOnly(map[string]string{"app.localhost": "127.0.0.2"}))
	c := clientVia(t, addr, ca.Pool())
	check := func(host, want string) {
		t.Helper()
		resp, err := c.Get("http://" + host + ":" + strconv.Itoa(port) + "/")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if body, _ := io.ReadAll(resp.Body); string(body) != want {
			t.Errorf("%s reached %q, want %q", host, body, want)
		}
	}
	check("app.localhost", "other")
	check("none.localhost", "localhost")
	base := p.EnableLoopback(false)
	check("app."+base, "other")
	check("none."+base, "localhost")
}

// 外のサイトが frame-ancestors で localhost を許していれば、別名のページにも埋め込める。別名のページが出したのでない要求の応答は、
// 書き換えない（外のページに、別名を教えない）。
func TestSiteAllowingLocalhostIsFramedByTheAlias(t *testing.T) {
	const policy = "default-src 'self'; frame-ancestors http://localhost:3000"
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("Set-Cookie", "a=1; Domain=example.test")
	}))
	defer site.Close()
	p, _, ca, addr := startProxyWith(t, nil, hostsOnly(map[string]string{"example.test": "127.0.0.1"}))
	base := p.EnableLoopback(false)
	c := clientVia(t, addr, ca.Pool())
	for referer, want := range map[string]string{
		"http://" + base + ":3000/": policy + " http://" + base + ":3000",
		"http://other.test/":        policy,
	} {
		req, err := http.NewRequest("GET", "http://example.test:"+strconv.Itoa(portOf(t, site.URL))+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Referer", referer)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if got := resp.Header.Get("Content-Security-Policy"); got != want {
			t.Errorf("framed by %s: %q, want %q", referer, got, want)
		}
		if got := resp.Header.Get("Set-Cookie"); got != "a=1; Domain=example.test" {
			t.Errorf("the cookie of the site was changed to %q", got)
		}
	}
}

// リモートのマシンのページは、どんな書き方でも、このマシンのサービスに届かない（行き先には `http://localhost:3000` の Origin を見せるので、
// 届くと、このマシンで開発中のページを許すサービスの応答を読めてしまう）。
func TestRemotePageCannotReachThisMachine(t *testing.T) {
	var reached atomic.Int32
	ln, err := net.Listen("tcp", ":0") // LAN のアドレスでも IPv6 でも待ち受ける
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
	}))
	_ = api.Listener.Close()
	api.Listener = ln
	api.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			reached.Add(1)
		}
	}
	api.Start()
	defer api.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Query().Get("to"), http.StatusFound)
	}))
	defer page.Close()

	connect := hostsOnly(map[string]string{
		"api.test":       "127.0.0.1",
		"app.localhost":  "127.0.0.1",
		"2130706433":     "127.0.0.1", // OS の名前の引き方は、10 進・16 進の書き方も IP アドレスとして読む
		"v6.test":        "::1",
		"mapped.test":    "::ffff:127.0.0.1",
		"any.test":       "0.0.0.0",
		"other.loopback": "127.0.0.2",
	})
	var guard func(ctx context.Context, network, address string, c syscall.RawConn) error // つなぐ直前の確かめ
	p, store, ca, addr := startProxyWith(t, nil, func(ctx context.Context, d *net.Dialer, network, addr string) (net.Conn, error) {
		if addr == "guard.test:80" {
			guard = d.ControlContext
		}
		return connect(ctx, d, network, addr)
	})
	base := p.EnableLoopback(true)
	p.RelayLoopback(3000, portOf(t, page.URL))
	hosts := []string{
		base, base + ".", "app." + base, "ip4--127-0-0-1." + base, "ip6--1." + base,
		"localhost", "localhost.", "app.localhost", "none.localhost", "127.0.0.1", "0.0.0.0", "[::1]", "[::]", "[::ffff:127.0.0.1]",
		"api.test", "2130706433", "v6.test", "mapped.test", "any.test", "other.loopback",
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLinkLocalUnicast() {
			hosts = append(hosts, strings.TrimSuffix(net.JoinHostPort(n.IP.String(), ""), ":"))
		}
	}
	c := clientVia(t, addr, ca.Pool())
	origin := "http://" + base + ":3000"
	refused := func(how, u string, header http.Header) {
		t.Helper()
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header = header
		req.Header.Set("Origin", origin)
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadGateway || resp.Header.Get("Access-Control-Allow-Origin") != "" || reached.Swap(0) != 0 {
			t.Errorf("%s %s reached this machine: %d %v", how, u, resp.StatusCode, resp.Header)
		}
	}
	// tunnel は、CONNECT のあとに first を送り、つながらずに閉じる（つなぐ前に断られる）ことを確かめる
	tunnel := func(how, host, first string) {
		t.Helper()
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		_, _ = io.WriteString(conn, "CONNECT "+host+":"+port+" HTTP/1.1\r\nHost: "+host+"\r\n\r\n"+first)
		got, err := io.ReadAll(conn)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(got), "Access-Control") || reached.Swap(0) != 0 {
			t.Errorf("%s %s reached this machine: %s", how, host, got)
		}
	}
	for _, h := range hosts {
		u := "http://" + h + ":" + port + "/"
		refused("fetch", u, http.Header{})
		refused("WebSocket", u, http.Header{"Connection": {"Upgrade"}, "Upgrade": {"websocket"}})
		refused("redirect", origin+"/?to="+url.QueryEscape(u), http.Header{})
		tunnel("CONNECT with HTTP", h, "GET / HTTP/1.1\r\nHost: "+h+"\r\nOrigin: "+origin+"\r\nConnection: close\r\n\r\n")
		tunnel("CONNECT with another protocol", h, "\x00not HTTP")
	}
	p.SetIntercept(false)
	for _, h := range hosts {
		tunnel("CONNECT without interception", h, "")
	}
	p.SetIntercept(true)
	// パネルからの送り直しも、同じ
	from := waitDone(t, store, 1)[0].ID
	if _, err := p.Resend(proxy.Resend{From: from, Method: "GET", URL: "http://api.test:" + port + "/resent", Header: nil, ConnectTo: "", Body: nil}); err != nil {
		t.Fatal(err)
	}
	waitDone(t, store, len(store.Summaries()))
	if n := reached.Load(); n != 0 {
		t.Errorf("a resent request reached this machine (%d)", n)
	}

	// 中継の待ち受け口と、ほかのマシンには、つなげる
	get(t, c, "http://guard.test/", nil)
	for _, to := range []string{strings.TrimPrefix(page.URL, "http://"), "192.0.2.1:443", "[2001:db8::1]:443"} {
		if err := guard(t.Context(), "tcp", to, nil); err != nil {
			t.Errorf("%s was refused: %v", to, err)
		}
	}
	// このマシンのページ（別名の指す先がこのマシン）は、プロキシを通さないときと同じに、つなげる
	p.EnableLoopback(false)
	resp, err := c.Get("http://api.test:" + port + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("a page of this machine got %d", resp.StatusCode)
	}
}

// リモートのマシンのページは、このマシンのコンテナーや VM・LAN のほかのマシンに、`http://localhost:…` を名乗らない（このマシンで開発中の
// ページだけを許すサービスの応答を、読めないように）。
func TestRemotePageDoesNotPoseAsLocalhost(t *testing.T) {
	const policy = "frame-ancestors http://localhost:3000"
	seen := make(chan [2]string, 1)
	container := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- [2]string{r.Header.Get("Origin"), r.Header.Get("Referer")}
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Content-Security-Policy", policy)
	}))
	defer container.Close()
	// 172.17.0.2 は、自分のアドレスを持つコンテナー（このマシンのアドレスでないので、つなぐ直前の確かめは通る）
	p, _, ca, addr := startProxyWith(t, nil, func(ctx context.Context, _ *net.Dialer, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, strings.TrimPrefix(container.URL, "http://"))
	})
	c := clientVia(t, addr, ca.Pool())
	for remote, want := range map[bool]string{true: "", false: "http://localhost:3000"} {
		base := p.EnableLoopback(remote)
		origin := "http://" + base + ":3000"
		if want == "" {
			want = origin
		}
		req, err := http.NewRequest("GET", "http://172.17.0.2:8000/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", origin)
		req.Header.Set("Referer", origin+"/")
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if got := <-seen; got != [2]string{want, want + "/"} {
			t.Errorf("remote %v: the container saw %q", remote, got)
		}
		readable := resp.Header.Get("Access-Control-Allow-Origin") == origin
		framed := strings.Contains(resp.Header.Get("Content-Security-Policy"), base)
		if readable == remote || framed == remote {
			t.Errorf("remote %v: readable %v, framed %v", remote, readable, framed)
		}
	}
}

func TestProxyRefusesItselfByAnyLoopbackName(t *testing.T) {
	p, _, ca, addr := startProxy(t, nil)
	_, port, _ := net.SplitHostPort(addr)
	base := p.EnableLoopback(false)
	c := clientVia(t, addr, ca.Pool())
	for _, h := range []string{base, "app." + base, "ip4--0-0-0-0." + base, "app.localhost"} {
		resp, err := c.Get("http://" + h + ":" + port + "/")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", h, resp.StatusCode)
		}
	}
}
