package driver_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
)

// testCA makes a certificate authority and a certificate it signs for
// localhost. It returns the file of the authority (PEM) and the certificate.
func testCA(t *testing.T) (caFile string, cert tls.Certificate) {
	t.Helper()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "kisui test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, _ := x509.ParseCertificate(caDER)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		KeyUsage: x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caFile = filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return caFile, tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// dbServer listens on localhost like a PostgreSQL or a MySQL server that offers
// TLS with cert (none when nil), and lets nobody in. logins ends it and tells
// how each login went on: "tls" or "failed" for one that asked for TLS, by
// whether the handshake went through, and "plain" for one without TLS. A client
// that goes away because there is no TLS is not one of them.
func dbServer(t *testing.T, kind string, cert *tls.Certificate) (port int, logins func() string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	asksTLS := pgAsksTLS
	if kind == connection.DBMySQL {
		asksTLS = myAsksTLS
	}
	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if asked, err := asksTLS(conn, cert != nil); err != nil {
				if !errors.Is(err, io.EOF) {
					t.Error(err)
				}
			} else if !asked {
				got = append(got, "plain")
			} else if tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{*cert}}); tc.Handshake() != nil {
				got = append(got, "failed")
			} else {
				got = append(got, "tls")
				tc.Close()
			}
			conn.Close()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port, func() string {
		ln.Close()
		<-done
		return strings.Join(got, ", ")
	}
}

// pgAsksTLS reads what a client of PostgreSQL sends first, and answers a request
// for TLS. A client that is told there is no TLS goes on without it or goes away.
func pgAsksTLS(conn net.Conn, offer bool) (bool, error) {
	for {
		var head [8]byte
		if _, err := io.ReadFull(conn, head[:]); err != nil {
			return false, err
		}
		// The SSLRequest: length 8, code 80877103.
		if binary.BigEndian.Uint32(head[4:]) != 80877103 {
			return false, nil
		}
		if offer {
			_, err := conn.Write([]byte("S"))
			return true, err
		}
		if _, err := conn.Write([]byte("N")); err != nil {
			return false, err
		}
	}
}

// myAsksTLS greets a client of MySQL and reads what it answers: a login, or only
// the beginning of one when it goes on in TLS.
func myAsksTLS(conn net.Conn, offer bool) (bool, error) {
	const (
		protocol41 = 1 << 9
		ssl        = 1 << 11
		secure     = 1 << 15
		pluginAuth = 1 << 19
	)
	flags := uint32(protocol41 | secure | pluginAuth)
	if offer {
		flags |= ssl
	}
	// The handshake packet, version 10.
	hello := append([]byte{10}, "8.0.0\x00"...)
	hello = append(hello, 1, 0, 0, 0)                                 // the id of the connection
	hello = append(hello, "12345678\x00"...)                          // the beginning of the salt
	hello = append(hello, byte(flags), byte(flags>>8), 45, 2, 0)      // and the character set and the status
	hello = append(hello, byte(flags>>16), byte(flags>>24), 21)       // and the length of the salt
	hello = append(hello, make([]byte, 10)...)                        // reserved
	hello = append(hello, "123456789012\x00mysql_native_password"...) // the rest of the salt
	hello = append(hello, 0)
	if _, err := conn.Write(append([]byte{byte(len(hello)), 0, 0, 0}, hello...)); err != nil {
		return false, err
	}
	var head [8]byte // the header of the packet, and the flags of the client
	if _, err := io.ReadFull(conn, head[:]); err != nil {
		return false, err
	}
	if binary.LittleEndian.Uint32(head[4:])&ssl == 0 {
		return false, nil
	}
	_, err := io.ReadFull(conn, make([]byte, int(head[0])-4))
	return true, err
}

// What the key `tls` says is what a login does, also when the server has no TLS
// or a certificate of another authority or for another host. Neither the
// environment nor ~/.postgresql/root.crt changes it.
func TestTLS(t *testing.T) {
	caFile, cert := testCA(t)
	otherCA, _ := testCA(t)
	t.Setenv("PGSSLMODE", "disable")
	t.Setenv("PGSSLROOTCERT", otherCA)
	for _, kind := range []string{connection.DBPostgres, connection.DBMySQL} {
		prefers := "tls"
		if kind == connection.DBPostgres {
			prefers = "tls, plain" // it tries again without TLS when it is not let in
		}
		for _, c := range []struct {
			name, tls, ca, host string
			noTLS               bool // the server has none
			want                string
		}{
			{"verify", connection.DBTLSVerify, caFile, "localhost", false, "tls"},
			{"verify, another authority", connection.DBTLSVerify, otherCA, "localhost", false, "failed"},
			{"verify, the authorities of the OS", connection.DBTLSVerify, "", "localhost", false, "failed"},
			{"verify, another host name", connection.DBTLSVerify, caFile, "127.0.0.1", false, "failed"},
			{"verify, no TLS", connection.DBTLSVerify, caFile, "localhost", true, ""},
			{"require, another authority", connection.DBTLSRequire, "", "localhost", false, "tls"},
			{"require, no TLS", connection.DBTLSRequire, "", "localhost", true, ""},
			{"disable", connection.DBTLSDisable, "", "localhost", false, "plain"},
			{"prefer, another authority", connection.DBTLSPrefer, "", "localhost", false, prefers},
			{"prefer, no TLS", connection.DBTLSPrefer, "", "localhost", true, "plain"},
			{"not written, another authority", "", "", "localhost", false, prefers},
			{"not written, no TLS", "", "", "localhost", true, "plain"},
		} {
			t.Run(kind+"/"+c.name, func(t *testing.T) {
				offered := &cert
				if c.noTLS {
					offered = nil
				}
				port, logins := dbServer(t, kind, offered)
				_, err := driver.Open(context.Background(), connection.DBLogin{
					Kind:      kind,
					Host:      c.host,
					Port:      port,
					User:      "u",
					TLS:       c.tls,
					TLSCA:     c.ca,
					Name:      "",
					Variant:   "",
					Database:  "",
					ReadOnly:  false,
					AgentUser: false,
				}, "pw")
				if err == nil {
					t.Error("logged in to a server that is not one")
				}
				if got := logins(); got != c.want {
					t.Errorf("the server saw %q, want %q (%v)", got, c.want, err)
				}
			})
		}
	}
}

// A file of tls-ca that is not there, or has no certificate, is a failure to
// connect.
func TestTLSBadCA(t *testing.T) {
	notPEM := filepath.Join(t.TempDir(), "x.pem")
	if err := os.WriteFile(notPEM, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing.pem")
	for _, c := range []struct{ kind, ca, why string }{
		{connection.DBPostgres, missing, "CA"},
		{connection.DBMySQL, missing, "tls-ca"},
		{connection.DBMySQL, notPEM, "tls-ca"},
	} {
		_, err := driver.Open(context.Background(), connection.DBLogin{
			Kind:      c.kind,
			Host:      "127.0.0.1",
			Port:      1,
			User:      "u",
			TLS:       connection.DBTLSVerify,
			TLSCA:     c.ca,
			Name:      "",
			Variant:   "",
			Database:  "",
			ReadOnly:  false,
			AgentUser: false,
		}, "pw")
		if e, ok := errors.AsType[*driver.Error](err); !ok || e.Kind != driver.KindConnect || !strings.Contains(e.Message, c.why) {
			t.Errorf("%s with %s: %v", c.kind, filepath.Base(c.ca), err)
		}
	}
}
