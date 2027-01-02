package proxy_test

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
)

// startProxy は、テスト用の認証局とプロキシを動かす。upstream は行き先の証明書を確かめる認証局（nil なら OS のもの）。
func startProxy(t *testing.T, upstream *x509.CertPool) (*proxy.Proxy, *proxy.Store, *proxy.CA, string) {
	t.Helper()
	return startProxyWith(t, upstream, nil)
}

// connectFunc は Options.Connect。
type connectFunc = func(ctx context.Context, d *net.Dialer, network, addr string) (net.Conn, error)

// hostsOnly は、行き先の名前を hosts（名前 → IP アドレス）のとおりに引いてつなぐ。hosts に無い名前は、localhost のほかは引けない。
func hostsOnly(hosts map[string]string) connectFunc {
	return func(ctx context.Context, d *net.Dialer, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if ip := hosts[host]; ip != "" {
			addr = net.JoinHostPort(ip, port)
		} else if host != "localhost" && net.ParseIP(host) == nil {
			return nil, &net.OpError{Op: "dial", Net: network, Source: nil, Addr: nil, Err: &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}}
		}
		return d.DialContext(ctx, network, addr)
	}
}

// startProxyWith は、startProxy の、行き先に connect でつなぐもの（nil なら OS に名前を引かせる）。
func startProxyWith(t *testing.T, upstream *x509.CertPool, connect connectFunc) (*proxy.Proxy, *proxy.Store, *proxy.CA, string) {
	t.Helper()
	ca, err := proxy.LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := proxy.NewStore(nil)
	p := proxy.New(proxy.Options{
		CA:      ca,
		Store:   store,
		RootCAs: upstream,
		Connect: connect,
		Log:     nil,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = p.Serve(ln) }()
	t.Cleanup(p.Close)
	return p, store, ca, ln.Addr().String()
}

// get は、c で u を読み終え、応答を返す（Body はもう閉じてある）。
func get(t *testing.T, c *http.Client, u string, header http.Header) *http.Response {
	t.Helper()
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		t.Fatal(err)
	}
	if header != nil {
		req.Header = header
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp
}

// clientVia は、addr のプロキシに通し、roots の認証局を信じるクライアント。
func clientVia(t *testing.T, addr string, roots *x509.CertPool) *http.Client {
	t.Helper()
	tr := &http.Transport{
		Proxy:              http.ProxyURL(&url.URL{Scheme: "http", Host: addr}),
		TLSClientConfig:    &tls.Config{RootCAs: roots},
		ForceAttemptHTTP2:  true,
		DisableCompression: true,
	}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 10 * time.Second}
}

func gz(s string) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write([]byte(s))
	_ = w.Close()
	return b.Bytes()
}

// waitDone は、通信が 1 つ終わるまで待って、その一覧を返す。
func waitDone(t *testing.T, s *proxy.Store, n int) []proxy.Summary {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		list := s.Summaries()
		done := 0
		for _, f := range list {
			if f.State == proxy.StateDone || f.State == proxy.StateFailed {
				done++
			}
		}
		if done >= n {
			return list
		}
		if time.Now().After(deadline) {
			t.Fatalf("flows did not finish: %+v", list)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func upstreamPool(srv *httptest.Server) *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(srv.Certificate())
	return p
}

func TestRecordsHTTPSThroughTheProxy(t *testing.T) {
	var gotAE, gotFwd string
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAE, gotFwd = r.Header.Get("Accept-Encoding"), r.Header.Get("X-Forwarded-For")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(gz(`{"hello":"世界"}`))
	}))
	up.EnableHTTP2 = true
	up.StartTLS()
	defer up.Close()
	_, store, ca, addr := startProxy(t, upstreamPool(up))
	c := clientVia(t, addr, ca.Pool())

	req, _ := http.NewRequest("GET", up.URL+"/api/items?x=1", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.ProtoMajor != 2 {
		t.Errorf("the client spoke HTTP/%d to the proxy, want 2", resp.ProtoMajor)
	}
	// 応答は書き換えずに返す（gzip のまま）
	if resp.Header.Get("Content-Encoding") != "gzip" || !bytes.Equal(body, gz(`{"hello":"世界"}`)) {
		t.Errorf("the response was changed: encoding %q, %d bytes", resp.Header.Get("Content-Encoding"), len(body))
	}
	if gotAE != "gzip" {
		t.Errorf("Accept-Encoding sent upstream = %q, want gzip", gotAE)
	}
	if gotFwd != "203.0.113.9" {
		t.Errorf("X-Forwarded-For sent upstream = %q, want the client's", gotFwd)
	}

	list := waitDone(t, store, 1)
	if len(list) != 1 {
		t.Fatalf("flows = %+v, want 1", list)
	}
	f := list[0]
	host := strings.TrimPrefix(up.URL, "https://")
	if f.Method != "GET" || f.Scheme != "https" || f.Host != host || f.Path != "/api/items?x=1" || f.Status != 200 || f.State != proxy.StateDone || f.MIME != "application/json" {
		t.Errorf("summary = %+v", f)
	}
	d, ok := store.Detail(f.ID)
	if !ok {
		t.Fatal("no detail")
	}
	if d.RespBody.Text == nil || *d.RespBody.Text != `{"hello":"世界"}` {
		t.Errorf("response body = %+v, want the decoded text", d.RespBody)
	}
	// 記録には、クライアントが送ったままのヘッダーを残す
	if !hasHeader(d.ReqHeaders, "Accept-Encoding", "gzip, deflate, br, zstd") {
		t.Errorf("request headers = %v", d.ReqHeaders)
	}
}

func hasHeader(list [][2]string, name, value string) bool {
	for _, h := range list {
		if h[0] == name && h[1] == value {
			return true
		}
	}
	return false
}

func TestRecordsPlainHTTPWithABody(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(append([]byte("got "), b...))
	}))
	defer up.Close()
	_, store, _, addr := startProxy(t, nil)
	// httptest のサーバーは 127.0.0.1 で待つ。Go のクライアントは loopback をプロキシに通さないので、プロキシに直接送る
	req, _ := http.NewRequest("POST", up.URL+"/submit", strings.NewReader("name=kisui"))
	tr := &http.Transport{Proxy: func(*http.Request) (*url.URL, error) { return &url.URL{Scheme: "http", Host: addr}, nil }}
	defer tr.CloseIdleConnections()
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 || string(body) != "got name=kisui" {
		t.Fatalf("response = %d %q", resp.StatusCode, body)
	}
	list := waitDone(t, store, 1)
	d, _ := store.Detail(list[0].ID)
	if d.Scheme != "http" || d.Status != 201 || d.ReqBody.Text == nil || *d.ReqBody.Text != "name=kisui" || *d.RespBody.Text != "got name=kisui" {
		t.Errorf("detail = %+v", d)
	}
	if d.ReqSize != 10 || d.RespSize != 14 {
		t.Errorf("sizes = %d, %d", d.ReqSize, d.RespSize)
	}
}

func TestRelaysWithoutRecordingWhenNotIntercepting(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "direct")
	}))
	defer up.Close()
	p, store, _, addr := startProxy(t, nil)
	p.SetIntercept(false)
	// 間に入らないので、クライアントは行き先の証明書そのものを見る（プロキシの認証局は要らない）
	c := clientVia(t, addr, upstreamPool(up))
	resp, err := c.Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "direct" {
		t.Errorf("body = %q", body)
	}
	if n := len(store.Summaries()); n != 0 {
		t.Errorf("recorded %d flows while not intercepting", n)
	}
}

func TestRefusesAnUntrustedUpstream(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "secret")
	}))
	defer up.Close()
	// 行き先の証明書（httptest の自己署名）を、プロキシは信じない
	_, store, ca, addr := startProxy(t, x509.NewCertPool())
	c := clientVia(t, addr, ca.Pool())
	resp, err := c.Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway || strings.Contains(string(body), "secret") {
		t.Errorf("response = %d %q, want 502 without the page", resp.StatusCode, body)
	}
	list := waitDone(t, store, 1)
	if list[0].State != proxy.StateFailed || list[0].Error == "" {
		t.Errorf("flow = %+v, want failed with the reason", list[0])
	}
}

func TestClientWithoutTheCAIsNotServed(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer up.Close()
	_, _, _, addr := startProxy(t, upstreamPool(up))
	c := clientVia(t, addr, x509.NewCertPool())
	if resp, err := c.Get(up.URL); err == nil {
		resp.Body.Close()
		t.Fatal("a client that does not trust the CA got a response")
	}
}

func TestCAIsCreatedOnceAndPrivate(t *testing.T) {
	dir := t.TempDir()
	a, err := proxy.LoadOrCreateCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(dir, "proxy-ca-key.pem"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("key file: %v, mode %v, want 0600", err, fi.Mode().Perm())
	}
	b, err := proxy.LoadOrCreateCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.CertPEM(), b.CertPEM()) {
		t.Error("the second load made another CA")
	}
	block, _ := pem.Decode(a.CertPEM())
	if block == nil {
		t.Fatal("the certificate of the CA is not in PEM")
	}
	if c, err := x509.ParseCertificate(block.Bytes); err != nil || !c.IsCA || !c.MaxPathLenZero {
		t.Errorf("CA constraints: %+v %v", c, err)
	}
	bundle, err := os.ReadFile(a.BundlePath())
	if err != nil || !bytes.HasSuffix(bundle, a.CertPEM()) {
		t.Errorf("the bundle does not end with the CA: %v", err)
	}
	cert, _ := os.ReadFile(a.CertPath())
	if !bytes.Equal(cert, a.CertPEM()) || bytes.Contains(cert, []byte("PRIVATE KEY")) {
		t.Error("the certificate file is not the certificate alone")
	}
	// 秘密鍵がほかの人に読める権限なら、使わない
	if err := os.Chmod(filepath.Join(dir, "proxy-ca-key.pem"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := proxy.LoadOrCreateCA(dir); err == nil {
		t.Error("a key readable by others was accepted")
	}
}

// 間に入った接続には、行き先の名前の証明書を見せる。同じ名前には、同じ証明書を使う。
func TestLeafIsForTheNameAndReused(t *testing.T) {
	_, _, ca, addr := startProxy(t, nil)
	leafOf := func(name string) *x509.Certificate {
		t.Helper()
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := fmt.Fprintf(c, "CONNECT %s:443 HTTP/1.1\r\nHost: %[1]s:443\r\n\r\n", name); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("CONNECT %s: %v %v", name, resp, err)
		}
		tc := tls.Client(c, &tls.Config{RootCAs: ca.Pool(), ServerName: name}) // 名前に合わない証明書なら、Handshake が断る
		if err := tc.Handshake(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return tc.ConnectionState().PeerCertificates[0]
	}
	if a, b := leafOf("example.com"), leafOf("example.com"); !a.Equal(b) {
		t.Error("the leaf was made again")
	}
	if ip := leafOf("127.0.0.1"); len(ip.IPAddresses) != 1 {
		t.Errorf("leaf for an IP address: %v", ip.IPAddresses)
	}
}

// 覚える通信は MaxFlows まで。止めている通信は、上限を超えても捨てない（パネルから流せなくならないように）。
func TestStoreDropsTheOldest(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer up.Close()
	ca, err := proxy.LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var p *proxy.Proxy
	const held = 3 // 止めたままにする通信の id
	var mu sync.Mutex
	seen := map[int64]bool{}
	release := make(chan int64, proxy.MaxFlows)
	store := proxy.NewStore(func(sum proxy.Summary) {
		mu.Lock()
		defer mu.Unlock()
		seen[sum.ID] = true
		if sum.State == proxy.StateHeld && sum.ID != held {
			release <- sum.ID
		}
	})
	p = proxy.New(proxy.Options{CA: ca, Store: store, RootCAs: nil, Connect: nil, Log: nil})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = p.Serve(ln) }()
	defer p.Close()
	go func() {
		for id := range release {
			_ = p.Release(proxy.Release{ID: id, Drop: false, Edit: nil})
		}
	}()
	c := clientVia(t, ln.Addr().String(), ca.Pool())
	p.SetHold(true)
	for range held - 1 {
		get(t, c, up.URL, nil)
	}
	req, err := http.NewRequest("GET", up.URL+"/held", nil)
	if err != nil {
		t.Fatal(err)
	}
	waiting := send(c, req)
	waitHeld(t, store, 1)
	for range proxy.MaxFlows + 5 - held {
		get(t, c, up.URL, nil)
	}
	list := store.Summaries()
	if len(list) != proxy.MaxFlows || list[0].ID != held || list[0].State != proxy.StateHeld || list[1].ID != 7 || list[len(list)-1].ID != proxy.MaxFlows+5 {
		t.Errorf("kept %d flows, %d %d..%d", len(list), list[0].ID, list[1].ID, list[len(list)-1].ID)
	}
	mu.Lock()
	if len(seen) != proxy.MaxFlows+5 {
		t.Errorf("onChange told of %d flows", len(seen))
	}
	mu.Unlock()
	if _, ok := store.Detail(1); ok {
		t.Error("a dropped flow still has its detail")
	}
	p.SetHold(false)
	if a := recv(t, waiting); a.err != nil || a.status != http.StatusOK {
		t.Errorf("the client of the held request got %+v", a)
	}
}

func TestStoreDropsByTotalBodySize(t *testing.T) {
	big := make([]byte, proxy.MaxBody)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(big) }))
	defer up.Close()
	_, store, ca, addr := startProxy(t, nil)
	c := clientVia(t, addr, ca.Pool())
	for range proxy.MaxStoreBytes/proxy.MaxBody + 3 {
		get(t, c, up.URL, nil)
	}
	if got := len(waitDone(t, store, proxy.MaxStoreBytes/proxy.MaxBody)); got != proxy.MaxStoreBytes/proxy.MaxBody {
		t.Errorf("kept %d flows, want %d", got, proxy.MaxStoreBytes/proxy.MaxBody)
	}
}

func TestViewBody(t *testing.T) {
	// 圧縮しても MaxBody より大きい字
	var lines strings.Builder
	rnd := rand.New(rand.NewPCG(1, 2))
	for i := range 60000 {
		fmt.Fprintf(&lines, "kisui line %d %x\n", i, rnd.Uint64())
	}
	bodies := map[string]struct {
		encoding string
		data     []byte
	}{
		"/binary":   {"", []byte{0xff, 0x00, 0x01}},
		"/br":       {"br", []byte("x")},
		"/cut-gzip": {"gzip", gz(lines.String())},
		"/cut-text": {"", []byte(strings.Repeat("あ", proxy.MaxBody/3+1))},
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := bodies[r.URL.Path]
		if b.encoding != "" {
			w.Header().Set("Content-Encoding", b.encoding)
		}
		_, _ = w.Write(b.data)
	}))
	defer up.Close()
	_, store, ca, addr := startProxy(t, nil)
	c := clientVia(t, addr, ca.Pool())
	n := 0
	view := func(path string) proxy.BodyView {
		t.Helper()
		get(t, c, up.URL+path, nil)
		n++
		d, _ := store.Detail(waitDone(t, store, n)[n-1].ID)
		return d.RespBody
	}
	if v := view("/binary"); !v.Binary || v.Text != nil || v.Size != 3 {
		t.Errorf("binary body = %+v", v)
	}
	if v := view("/br"); !v.Binary || v.Encoding != "br" {
		t.Errorf("br body = %+v", v)
	}
	// 途中で切れた gzip は、読めた所まで見せる
	if v := view("/cut-gzip"); v.Text == nil || !strings.HasPrefix(lines.String(), *v.Text) || len(*v.Text) < proxy.MaxBody || !v.Truncated {
		t.Errorf("cut gzip body: size %d, truncated %v, text %v", v.Size, v.Truncated, v.Text != nil)
	}
	// 切れた本文の最後の字が途中でも、字として見せる
	if v := view("/cut-text"); v.Text == nil || *v.Text != strings.Repeat("あ", proxy.MaxBody/3) || !v.Truncated {
		t.Errorf("cut text: size %d, truncated %v, text %v", v.Size, v.Truncated, v.Text != nil)
	}
}

// 行き先には、プロキシが展開できる圧縮だけを頼む。
func TestNarrowEncoding(t *testing.T) {
	asked := make(chan string, 1)
	up := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { asked <- r.Header.Get("Accept-Encoding") }))
	defer up.Close()
	_, _, ca, addr := startProxy(t, nil)
	c := clientVia(t, addr, ca.Pool())
	for in, want := range map[string]string{
		"gzip, deflate, br":    "gzip",
		"br;q=1.0, GZIP;q=0.8": "gzip",
		"br, zstd":             "identity",
		"gzip;q=0, br":         "identity",
		"identity":             "identity",
	} {
		get(t, c, up.URL, http.Header{"Accept-Encoding": {in}})
		if got := <-asked; got != want {
			t.Errorf("Accept-Encoding %q reaches the upstream as %q, want %q", in, got, want)
		}
	}
}

func TestEnvPointsAtTheProxyAndTheCA(t *testing.T) {
	ca, err := proxy.LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	env := strings.Join(proxy.Env("127.0.0.1:4321", ca), "\n")
	for _, want := range []string{
		"HTTPS_PROXY=http://127.0.0.1:4321", "http_proxy=http://127.0.0.1:4321",
		"SSL_CERT_FILE=" + ca.BundlePath(), "NODE_EXTRA_CA_CERTS=" + ca.CertPath(), "REQUESTS_CA_BUNDLE=" + ca.BundlePath(),
	} {
		if !strings.Contains(env, want) {
			t.Errorf("env lacks %s", want)
		}
	}
}

// CONNECT の中に HTTP をそのまま書くクライアント（macOS の WebView の http://）も記録する。HTTP でないものは中継だけする。
func TestConnectWithPlainHTTPInside(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "plain inside")
	}))
	defer up.Close()
	_, store, _, addr := startProxy(t, nil)
	host := strings.TrimPrefix(up.URL, "http://")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", host, host)
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, nil)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("CONNECT: %v %v", resp, err)
	}
	fmt.Fprintf(conn, "GET /inside HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", host)
	resp, err = http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "plain inside" {
		t.Fatalf("body = %q", body)
	}
	list := waitDone(t, store, 1)
	if list[0].Scheme != "http" || list[0].Host != host || list[0].Path != "/inside" || list[0].Status != 200 {
		t.Errorf("flow = %+v", list[0])
	}
}

func TestConnectWithAnotherProtocolIsOnlyRelayed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 8)
		if _, err := io.ReadFull(c, buf); err == nil {
			_, _ = c.Write(append([]byte("echo:"), buf...))
		}
	}()
	_, store, _, addr := startProxy(t, nil)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", ln.Addr(), ln.Addr())
	br := bufio.NewReader(conn)
	if resp, err := http.ReadResponse(br, nil); err != nil || resp.StatusCode != 200 {
		t.Fatalf("CONNECT: %v %v", resp, err)
	}
	_, _ = conn.Write([]byte("SSH-2.0-"))
	got := make([]byte, 13)
	if _, err := io.ReadFull(br, got); err != nil || string(got) != "echo:SSH-2.0-" {
		t.Fatalf("relayed: %q %v", got, err)
	}
	if n := len(store.Summaries()); n != 0 {
		t.Errorf("recorded %d flows for a protocol that is not HTTP", n)
	}
}

// クエリは、解釈できない形（`;`・正しくない `%`）でも、クライアントが送ったまま行き先に届く。
// WebKitGTK は、ws:// の WebSocket を、CONNECT でなく `GET ws://…` で頼む。
func TestWebSocketAsAnAbsoluteURL(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Upgrade", "websocket")
		w.Header().Set("Connection", "Upgrade")
		w.WriteHeader(http.StatusSwitchingProtocols)
	}))
	defer up.Close()
	_, _, _, addr := startProxy(t, nil)
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	host := strings.TrimPrefix(up.URL, "http://")
	fmt.Fprintf(c, "GET ws://%s/ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n", host, host)
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("status = %d, want 101", resp.StatusCode)
	}
}

func TestQueryReachesTheUpstreamAsSent(t *testing.T) {
	var got string
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.RawQuery
	}))
	defer up.Close()
	_, store, ca, addr := startProxy(t, upstreamPool(up))
	c := clientVia(t, addr, ca.Pool())
	for i, q := range []string{"b=2&a=1", "b=2;a=1", "z=1&q=100%&a=2", "z=1&a=%zz"} {
		req, _ := http.NewRequest("GET", up.URL+"/x", nil)
		req.URL.RawQuery = q
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if got != q {
			t.Errorf("query %q reached the upstream as %q", q, got)
		}
		if list := waitDone(t, store, i+1); list[i].Path != "/x?"+q {
			t.Errorf("recorded path = %q, want %q", list[i].Path, "/x?"+q)
		}
	}
}

// CONNECT の中の HTTPS の要求は、Host が別の名前でも、CONNECT で頼まれた行き先につなぐ（curl --connect-to の形）。
// Host はそのまま行き先に届く。
func TestConnectTargetWinsOverTheHostHeader(t *testing.T) {
	var gotHost string
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		_, _ = io.WriteString(w, "from the target")
	}))
	up.StartTLS()
	defer up.Close()
	// 行き先の証明書（httptest。example.com 用でもある）を信じる
	_, store, ca, addr := startProxy(t, upstreamPool(up))
	target := strings.TrimPrefix(up.URL, "https://")
	tr := &http.Transport{
		Proxy:           http.ProxyURL(&url.URL{Scheme: "http", Host: addr}),
		TLSClientConfig: &tls.Config{RootCAs: ca.Pool(), ServerName: "example.com"},
	}
	defer tr.CloseIdleConnections()
	req, _ := http.NewRequest("GET", "https://"+target+"/pinned", nil)
	req.Host = "example.com"
	resp, err := (&http.Client{Transport: tr, Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "from the target" || gotHost != "example.com" {
		t.Fatalf("response = %d %q, upstream Host = %q", resp.StatusCode, body, gotHost)
	}
	if list := waitDone(t, store, 1); list[0].Host != "example.com" || list[0].Path != "/pinned" {
		t.Errorf("flow = %+v", list[0])
	}
}

// Close は、中身を見ずに中継している接続も切る。
func TestCloseEndsRelayedConnections(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { _, _ = io.Copy(c, c) }()
		}
	}()
	p, _, _, addr := startProxy(t, nil)
	p.SetIntercept(false)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", ln.Addr(), ln.Addr())
	br := bufio.NewReader(conn)
	if resp, err := http.ReadResponse(br, nil); err != nil || resp.StatusCode != 200 {
		t.Fatalf("CONNECT: %v %v", resp, err)
	}
	_, _ = conn.Write([]byte("ping"))
	got := make([]byte, 4)
	if _, err := io.ReadFull(br, got); err != nil || string(got) != "ping" {
		t.Fatalf("relayed: %q %v", got, err)
	}
	p.Close()
	if _, err := br.ReadByte(); err == nil {
		t.Fatal("the relayed connection is still open after Close")
	}
}

// クライアントが証明書を断ったとき、ログに理由が残る（macOS の内蔵ブラウザで、通したタブのページが出ないときに見分ける。#409）。
func TestLogsAClientThatRejectsTheCertificate(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer up.Close()
	ca, err := proxy.LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var buf syncBuffer
	p := proxy.New(proxy.Options{CA: ca, Store: proxy.NewStore(nil), RootCAs: upstreamPool(up), Connect: nil, Log: slog.New(slog.NewTextHandler(&buf, nil))})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = p.Serve(ln) }()
	t.Cleanup(p.Close)
	c := clientVia(t, ln.Addr().String(), x509.NewCertPool())
	if resp, err := c.Get(up.URL); err == nil {
		resp.Body.Close()
		t.Fatal("a client that does not trust the CA got a response")
	}
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(buf.String(), "TLS handshake with the client failed") {
		if time.Now().After(deadline) {
			t.Fatalf("no log of the failed handshake: %q", buf.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(buf.String(), "the first CONNECT") {
		t.Errorf("no log of the first CONNECT: %q", buf.String())
	}
}

// syncBuffer は、ほかの goroutine が書くログを読むための bytes.Buffer。
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
