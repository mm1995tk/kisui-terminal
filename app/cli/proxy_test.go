package cli_test

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestProxyWindow(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{}`)
	sh.CheckAsks(`{"cmd":"window","command":"proxy.panel","args":{"tab":"t"}}`, "proxy", "panel", "t")
	sh.CheckAsks(`{"cmd":"window","command":"proxy.close","args":{"tab":"t"}}`, "proxy", "close", "t")
	sh.CheckAsks(`{"cmd":"window","command":"proxy.stop","args":{"tab":"t"}}`, "proxy", "stop", "t")
	sh.CheckAsks(`{"cmd":"window","command":"proxy.hold","args":{"tab":"t"}}`, "proxy", "hold", "t")
	sh.CheckAsks(`{"cmd":"window","command":"proxy.hold","args":{"tab":"t","off":true}}`, "proxy", "hold", "--off", "t")
	d := dict.Current()
	clitest.CheckUsage(t, "proxy panel", d.ProxyPanelUsage(), nil, []string{"a", "b"})
	clitest.CheckUsage(t, "proxy close", d.ProxyCloseUsage(), []string{"--off", "a"})
	clitest.CheckUsage(t, "proxy stop", d.ProxyStopUsage(), []string{""})
	clitest.CheckUsage(t, "proxy hold", d.ProxyHoldUsage(), []string{"--off"}, []string{"--on", "a"})
}

func TestProxyUsage(t *testing.T) {
	t.Parallel()
	clitest.CheckUsage(
		t, "proxy", dict.Current().ProxyUsage(),
		[]string{"--listen"}, []string{"--listen", "8080"}, []string{"--listen", "127.0.0.1:0", "--listen", "127.0.0.1:0"}, []string{"extra"},
	)
}

// startProxy runs "kisui proxy <args>" and waits until it has written its
// introduction. end stops it with Ctrl+C and gives what it printed.
func startProxy(t *testing.T, sh *clitest.Shell, args ...string) (intro string, end func() string) {
	t.Helper()
	cmd := sh.Command(append([]string{"proxy"}, args...)...)
	var out bytes.Buffer
	cmd.Stdout = &out
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	r := bufio.NewReader(stderr)
	for !strings.Contains(intro, "\n# ") || !strings.HasSuffix(intro, "\n") { // the last line is a comment too
		l, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("the introduction: %q %v", intro, err)
		}
		intro += l
	}
	return intro, func() string {
		t.Helper()
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		if rest, _ := io.ReadAll(r); len(rest) > 0 {
			t.Errorf("after the introduction: %q", rest)
		}
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
		return out.String()
	}
}

// The introduction is lines that a shell runs: they send its HTTP and HTTPS
// through the proxy. The path of the certificate authority may have any character.
func TestProxyIntroduction(t *testing.T) {
	t.Parallel()
	sh := clitest.Outside(t)
	state := filepath.Join(sh.Home, "it's a $HOME")
	sh.Env = append(sh.Env, "XDG_STATE_HOME="+state)
	intro, end := startProxy(t, sh)
	defer end()
	vars, err := exec.Command("/bin/sh", "-c", intro+`printf '%s\n' "$HTTPS_PROXY" "$SSL_CERT_FILE" "$NODE_EXTRA_CA_CERTS"`).CombinedOutput()
	got := strings.Split(strings.TrimSuffix(string(vars), "\n"), "\n")
	if err != nil || len(got) != 3 {
		t.Fatalf("%v %q\n%s", err, vars, intro)
	}
	if !strings.HasPrefix(got[0], "http://127.0.0.1:") || !strings.HasPrefix(intro, "# "+dict.Current().ProxyListening(strings.TrimPrefix(got[0], "http://"))+"\n") {
		t.Errorf("the proxy is %q:\n%s", got[0], intro)
	}
	for _, file := range got[1:] {
		if _, err := os.Stat(file); err != nil || !strings.HasPrefix(file, state) {
			t.Errorf("the certificates: %q %v", file, err)
		}
	}
	if !strings.HasSuffix(intro, "# "+dict.Current().ProxyCA(got[2])+"\n") {
		t.Errorf("the certificate authority is not named:\n%s", intro)
	}
}

// The proxy listens on the address of --listen: it cannot start on one that is taken.
func TestProxyListen(t *testing.T) {
	t.Parallel()
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	cmd := clitest.Outside(t).Command("proxy", "--listen", taken.Addr().String())
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	said, err := bufio.NewReader(stderr).ReadString('\n')
	if want := "listen tcp " + taken.Addr().String() + ": "; err != nil || !strings.Contains(said, want) {
		_ = cmd.Process.Kill() // it listens on another address
		t.Errorf("stderr: %q %v, want %q in it", said, err, want)
	}
	if _ = cmd.Wait(); cmd.ProcessState.ExitCode() != 1 {
		t.Errorf("exit code: %v", cmd.ProcessState)
	}
}

// send sends a request with body through the proxy of intro, and reads the response.
func send(t *testing.T, intro, method, target string, body io.Reader) {
	t.Helper()
	m := regexp.MustCompile(`HTTP_PROXY='(.*)'`).FindStringSubmatch(intro)
	if m == nil {
		t.Fatalf("no proxy:\n%s", intro)
	}
	proxy, err := url.Parse(m[1])
	if err != nil {
		t.Fatal(err)
	}
	rq, err := http.NewRequest(method, target, body)
	if err != nil {
		t.Fatal(err)
	}
	rq.Header.Set("Accept", "*/*")
	tr := new(http.Transport)
	tr.Proxy, tr.DisableKeepAlives = http.ProxyURL(proxy), true
	resp, err := tr.RoundTrip(rq)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		t.Fatal(err)
	}
}

// A line is printed for each exchange when it ends, also for one that failed.
func TestProxyPrintsExchanges(t *testing.T) {
	t.Parallel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(make([]byte, 1536)) }))
	intro, end := startProxy(t, clitest.Outside(t), "--listen", "127.0.0.1:0")
	t.Cleanup(site.Close)
	// Another address: the proxy may still hold a connection to site.
	gone := httptest.NewServer(nil)
	gone.Close()
	send(t, intro, http.MethodGet, site.URL+"/a?b=1", nil)
	send(t, intro, http.MethodGet, gone.URL+"/", nil)
	got := strings.Split(strings.TrimSuffix(end(), "\n"), "\n")
	if len(got) != 2 {
		t.Fatalf("lines = %q", got)
	}
	at := `^\d\d:\d\d:\d\d GET `
	if !regexp.MustCompile(at + regexp.QuoteMeta(site.URL) + `/a\?b=1 -> 200 1\.5kB \d+ms$`).MatchString(got[0]) {
		t.Errorf("line of a finished exchange: %q", got[0])
	}
	if !regexp.MustCompile(at + regexp.QuoteMeta(gone.URL) + `/ -> ` + dict.Current().ProxyFlowFailed() + `: .*refused`).MatchString(got[1]) {
		t.Errorf("line of a failed exchange: %q", got[1])
	}
}

// An exchange has one line, also when the response ends before the body of the request.
func TestProxyPrintsEarlyResponseOnce(t *testing.T) {
	t.Parallel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := http.NewResponseController(w).EnableFullDuplex(); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, "early")
	}))
	t.Cleanup(site.Close)
	intro, end := startProxy(t, clitest.Outside(t))
	body, rest := io.Pipe()
	send(t, intro, http.MethodPost, site.URL+"/", body)
	rest.Close()
	if got := end(); strings.Count(got, "\n") != 1 || !strings.Contains(got, " POST "+site.URL+"/ -> 200 5B ") {
		t.Errorf("lines = %q", got)
	}
}

// -v prints the headers and the bodies too: "> " for the request, "< " for the
// response, and the size of a body that is not text.
func TestProxyVerbose(t *testing.T) {
	t.Parallel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header()["Date"] = nil
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "{\"ok\":true}\n")
	}))
	t.Cleanup(site.Close)
	for _, flag := range []string{"-v", "--verbose"} {
		intro, end := startProxy(t, clitest.Outside(t), flag)
		send(t, intro, http.MethodGet, site.URL+"/", bytes.NewReader(bytes.Repeat([]byte{0, 255}, 1024)))
		got := end()
		for _, want := range []string{"\n> Accept: */*\n", "\n> " + dict.Current().ProxyBodyBinary("2.0kB") + "\n>\n< ", "\n< Content-Type: application/json\n", "\n< {\"ok\":true}\n<\n"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: no %q in\n%s", flag, want, got)
			}
		}
	}
}
