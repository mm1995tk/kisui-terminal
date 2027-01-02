package proxy_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
)

func TestFailureReasons(t *testing.T) {
	past := &x509.Certificate{NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: time.Now().Add(-24 * time.Hour)}
	future := &x509.Certificate{NotBefore: time.Now().Add(24 * time.Hour), NotAfter: time.Now().Add(48 * time.Hour)}
	verify := func(err error) error { return &tls.CertificateVerificationError{Err: err} }
	cases := []struct {
		err  error
		want string
	}{
		{verify(x509.CertificateInvalidError{Cert: past, Reason: x509.Expired}), "cert-expired"},
		{verify(x509.CertificateInvalidError{Cert: future, Reason: x509.Expired}), "cert-not-yet-valid"},
		{verify(x509.CertificateInvalidError{Cert: past, Reason: x509.NotAuthorizedToSign}), "cert-other"},
		{verify(x509.UnknownAuthorityError{}), "cert-untrusted"},
		{verify(x509.HostnameError{Certificate: past, Host: "example.test"}), "cert-name"},
		{verify(errors.New("x509: something else")), "cert-other"},
		{&net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "x.test", IsNotFound: true}}, "host-not-found"},
		{&net.OpError{Op: "dial", Err: &net.DNSError{Err: "i/o timeout", Name: "x.test", IsTimeout: true}}, "timed-out"},
		{&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}, "refused"},
		{&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ENETUNREACH)}, "offline"},
		{fmt.Errorf("round trip: %w", context.DeadlineExceeded), "timed-out"},
		{&net.OpError{Op: "read", Err: os.NewSyscallError("read", syscall.ECONNRESET)}, "lost"},
		{io.EOF, "lost"},
		{errors.New("something"), "other"},
	}
	var failure error
	_, _, ca, addr := startProxyWith(t, nil, func(context.Context, *net.Dialer, string, string) (net.Conn, error) { return nil, failure })
	client := clientVia(t, addr, ca.Pool())
	for _, c := range cases {
		failure = c.err
		if got := get(t, client, "http://example.test/", nil).Header.Get(proxy.FailureHeader); got != c.want {
			t.Errorf("the reason of %v = %q, want %q", c.err, got, c.want)
		}
	}
}

// 理由の文は、ヘッダーに書ける字だけにして、長ければ切る。
func TestFailureDetailIsSafeInAHeader(t *testing.T) {
	var failure error
	_, _, ca, addr := startProxyWith(t, nil, func(context.Context, *net.Dialer, string, string) (net.Conn, error) { return nil, failure })
	c := clientVia(t, addr, ca.Pool())
	for _, tc := range []struct{ err, want string }{
		{"a\r\nb\x00c—d", "a  b c   d"},
		{strings.Repeat("x", 500), strings.Repeat("x", 300)},
	} {
		failure = errors.New(tc.err)
		if got := get(t, c, "http://example.test/", nil).Header.Get(proxy.FailureDetailHeader); got != tc.want {
			t.Errorf("the detail of %.20q = %q, want %q", tc.err, got, tc.want)
		}
	}
}

// 行き先の証明書を信じられないときの 502 に、理由のヘッダーが付く。
func TestMarksAnUntrustedUpstream(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "secret")
	}))
	defer up.Close()
	_, _, ca, addr := startProxy(t, x509.NewCertPool())
	resp, err := clientVia(t, addr, ca.Pool()).Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get(proxy.FailureHeader); resp.StatusCode != http.StatusBadGateway || got != "cert-untrusted" {
		t.Errorf("response = %d %s=%q, want 502 cert-untrusted", resp.StatusCode, proxy.FailureHeader, got)
	}
	if d := resp.Header.Get(proxy.FailureDetailHeader); !strings.Contains(d, "x509") {
		t.Errorf("%s = %q, want the error", proxy.FailureDetailHeader, d)
	}
}

// つながらない行き先（誰も待っていないポート）の 502 に、理由のヘッダーが付く。
func TestMarksARefusedUpstream(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	target := ln.Addr().String()
	ln.Close()
	_, _, ca, addr := startProxy(t, x509.NewCertPool())
	resp, err := clientVia(t, addr, ca.Pool()).Get("http://" + target + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get(proxy.FailureHeader); resp.StatusCode != http.StatusBadGateway || got != "refused" {
		t.Errorf("response = %d %s=%q, want 502 refused", resp.StatusCode, proxy.FailureHeader, got)
	}
}

// 行き先が、プロキシの失敗のヘッダーを名乗っても、クライアントには渡さない。
func TestUpstreamCannotForgeTheFailure(t *testing.T) {
	up := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(proxy.FailureHeader, "cert-expired")
		w.Header().Set(proxy.FailureDetailHeader, "forged")
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer up.Close()
	_, _, ca, addr := startProxy(t, upstreamPool(up))
	resp, err := clientVia(t, addr, ca.Pool()).Get(up.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get(proxy.FailureHeader) != "" || resp.Header.Get(proxy.FailureDetailHeader) != "" {
		t.Errorf("the upstream's failure headers reached the client: %v", resp.Header)
	}
}
