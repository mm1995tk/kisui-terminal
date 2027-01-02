package cli

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/core/proxy"
	"github.com/mm1995tk/kisui-terminal/app/core/server"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// runProxy is "kisui proxy": it runs the recording proxy (package proxy) by
// itself, without the window. It writes the environment variables that send
// another terminal through it to stderr, and a line for each exchange to
// stdout, until it is interrupted. The certificate authority is the one
// "kisui serve" uses on this machine. It returns the process exit code.
func runProxy(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().ProxyUsage())
		return 0
	}
	o, ok := parseProxy(args)
	if !ok {
		fmt.Fprintln(os.Stderr, dict.Current().ProxyUsage())
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, dict.Current().ProxyFailed(err))
		return 1
	}
	dir, err := server.ProxyCADir()
	if err != nil {
		return fail(err)
	}
	ca, err := proxy.LoadOrCreateCA(dir)
	if err != nil {
		return fail(err)
	}
	ln, err := net.Listen("tcp", o.listen)
	if err != nil {
		return fail(err)
	}
	pr := &flowPrinter{
		out:     os.Stdout,
		verbose: o.verbose,
		printed: map[int64]bool{},
		store:   nil,
		mu:      sync.Mutex{},
	}
	store := proxy.NewStore(pr.changed)
	pr.store = store
	p := proxy.New(proxy.Options{
		CA:      ca,
		Store:   store,
		RootCAs: nil,
		Connect: nil,
		Log:     nil,
	})
	// Before the introduction: who reads it may stop the proxy at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok && !tcp.IP.IsLoopback() {
		fmt.Fprintln(os.Stderr, "# "+dict.Current().ProxyOpen(ln.Addr().String()))
	}
	fmt.Fprint(os.Stderr, proxyIntro(ln.Addr().String(), ca))
	go func() {
		<-ctx.Done()
		p.Close()
	}()
	if err := p.Serve(ln); err != nil {
		return fail(err)
	}
	return 0
}

// proxyOptions is what parseProxy reads.
type proxyOptions struct {
	listen  string
	verbose bool
}

// proxyArgs are the arguments of "kisui proxy": --listen <addr> (host:port),
// and -v or --verbose.
var proxyArgs = args.Of(
	args.Value("--listen", func(o *proxyOptions) *string { return &o.listen }, hostPort),
	args.Switch(func(o *proxyOptions) *bool { return &o.verbose }, "-v", "--verbose").Repeatable(),
)

// hostPort is s, which has to be host:port.
func hostPort(s string) (string, error) {
	_, _, err := net.SplitHostPort(s)
	return s, err
}

// parseProxy reads proxyArgs: 127.0.0.1 and a free port when no --listen is
// given. It reports false when they are wrong.
func parseProxy(argv []string) (proxyOptions, bool) {
	o := proxyOptions{listen: "127.0.0.1:0", verbose: false}
	err := proxyArgs.ParseInto(&o, argv)
	return o, err == nil
}

// proxyIntro is what "kisui proxy" writes first: where it listens, and the
// lines to paste into another terminal ("export NAME='value'").
func proxyIntro(addr string, ca *proxy.CA) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", dict.Current().ProxyListening(addr))
	for _, kv := range proxy.Env(addr, ca) {
		name, value, _ := strings.Cut(kv, "=")
		fmt.Fprintf(&b, "export %s=%s\n", name, shellQuote(value))
	}
	fmt.Fprintf(&b, "# %s\n", dict.Current().ProxyCA(ca.CertPath()))
	return b.String()
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// flowPrinter writes a line for each exchange when it ends (and its headers and
// bodies with verbose).
type flowPrinter struct {
	out     io.Writer
	verbose bool
	store   *proxy.Store

	mu      sync.Mutex
	printed map[int64]bool
}

func (pr *flowPrinter) changed(s proxy.Summary) {
	if s.State == proxy.StatePending {
		return
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	if pr.printed[s.ID] {
		return
	}
	pr.printed[s.ID] = true
	delete(pr.printed, s.ID-2*proxy.MaxFlows)
	fmt.Fprintln(pr.out, flowLine(s))
	if !pr.verbose {
		return
	}
	if d, ok := pr.store.Detail(s.ID); ok {
		fmt.Fprint(pr.out, flowDetail(d))
	}
}

// flowLine is the line of an exchange: the time it began, the request, and the
// status, the size of the response body and how long it took (or why it failed).
func flowLine(s proxy.Summary) string {
	head := fmt.Sprintf("%s %s %s://%s%s", time.UnixMilli(s.Time).Format("15:04:05"), s.Method, s.Scheme, s.Host, s.Path)
	if s.State == proxy.StateFailed && s.Status == 0 {
		return head + " -> " + dict.Current().ProxyFlowFailed() + ": " + s.Error
	}
	line := fmt.Sprintf("%s -> %d %s %dms", head, s.Status, byteSize(s.RespSize), s.DurationMs)
	if s.State == proxy.StateFailed {
		line += " (" + dict.Current().ProxyFlowFailed() + ": " + s.Error + ")"
	}
	return line
}

// byteSize is n bytes in a short form (512B, 1.5kB, 2.0MB).
func byteSize(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%dB", n)
	case n < 1000*1000:
		return fmt.Sprintf("%.1fkB", float64(n)/1000)
	}
	return fmt.Sprintf("%.1fMB", float64(n)/1000/1000)
}

// flowDetail is the headers and the bodies of an exchange: the lines of the
// request begin with "> ", those of the response with "< ".
func flowDetail(d proxy.Detail) string {
	var b strings.Builder
	side := func(mark string, headers [][2]string, body proxy.BodyView) {
		for _, h := range headers {
			fmt.Fprintf(&b, "%s %s: %s\n", mark, h[0], h[1])
		}
		switch {
		case body.Size == 0:
		case body.Text != nil:
			for l := range strings.SplitSeq(strings.TrimRight(*body.Text, "\n"), "\n") {
				fmt.Fprintf(&b, "%s %s\n", mark, l)
			}
			if body.Truncated {
				fmt.Fprintf(&b, "%s %s\n", mark, dict.Current().ProxyBodyTruncated())
			}
		default:
			fmt.Fprintf(&b, "%s %s\n", mark, dict.Current().ProxyBodyBinary(byteSize(body.Size)))
		}
		fmt.Fprintf(&b, "%s\n", mark)
	}
	side(">", d.ReqHeaders, d.ReqBody)
	side("<", d.RespHeaders, d.RespBody)
	return b.String()
}
