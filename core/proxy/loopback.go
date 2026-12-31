package proxy

// このマシンのループバック（localhost・127.0.0.1 など）の別名。
//
// macOS の WebView は、データストアにプロキシを当てても、ループバック宛ての通信をプロキシに渡さず、直接つなぐ（変える設定は
// 無い。docs/design/browser-and-proxy.md の「localhost のページ」）。そこで、内蔵ブラウザのページは、このプロキシだけが知っている
// 別名のホスト（`<でたらめな字>.localhost`）で開く。別名はループバックの名前ではないので、プロキシに届く。プロキシは、行き先・
// Host・Origin・Referer などを元の名前に戻して送り（記録にも元の名前が出る）、応答のヘッダーに入った元の名前を、別名に替えて返す。
//
//	元のホスト          別名（base は "k0123….localhost"）
//	localhost           <base>
//	app.localhost       app.<base>
//	127.0.0.1           ip4--127-0-0-1.<base>
//	[::1]               ip6--1.<base>
//
// 同じ対応を、画面（apps/browser/ui/gui/frontend/features/loopback.ts）と、ページに入れるスクリプト（apps/browser/ui/gui/shell/src/browser_loopback.js）も
// 持つ。testdata/loopback.json の例で、Go と TypeScript の両方を確かめる。
//
// 名前の終わりを `.localhost` にするのは、WebKit がこの名前のページを、localhost と同じく安全な文脈（secure context）として
// 扱うため（crypto.subtle・Service Worker などが、別名でも使える）。

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// loopback は、プロキシ 1 つの別名。
type loopback struct {
	base string
	// find は、字の中の別名（IP アドレスの頭を含む）
	find *regexp.Regexp

	mu sync.Mutex
	// remote は、別名の指す先が、このマシンではなくリモートのマシンのループバック（Window が、ポートごとに手元の待ち受けへ
	// 中継している）。中継の無いポートへは送らない（このマシンの同じポートの、別のサービスに届くため）。別名でない書き方でも、
	// このマシンへは、中継の待ち受け口のほかにつながない（guard）
	remote bool
	relays map[string]string // リモートのポート → 中継の手元の待ち受け口（host:port）
}

// localhostV4 は、localhost の IPv4 のアドレス。
var localhostV4 = netip.AddrFrom4([4]byte{127, 0, 0, 1})

// newLoopback は、base を土台にした、このマシンのループバックの別名。
func newLoopback(base string) *loopback {
	return &loopback{
		base:   base,
		find:   regexp.MustCompile(`(?:ip4--(\d{1,3}-\d{1,3}-\d{1,3}-\d{1,3})\.|(ip6--1)\.)?` + regexp.QuoteMeta(base)),
		mu:     sync.Mutex{},
		remote: false,
		relays: map[string]string{},
	}
}

// EnableLoopback は、ループバックの別名を使い始め、別名の土台の名前を返す（もう使っていれば、同じ名前）。
// remote は、別名の指す先がリモートのマシンのループバックか（RelayLoopback で、ポートごとの中継を知らせる）。
func (p *Proxy) EnableLoopback(remote bool) string {
	if p.loop.Load() == nil {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		base := "k" + hex.EncodeToString(b) + ".localhost"
		p.loop.CompareAndSwap(nil, newLoopback(base))
	}
	l := p.loop.Load()
	l.mu.Lock()
	l.remote = remote
	l.mu.Unlock()
	return l.base
}

// RelayLoopback は、リモートのマシンのポート port が、このマシンの 127.0.0.1 の local に中継されていることを覚える。
// 別名を使っていなければ何もせず false。
func (p *Proxy) RelayLoopback(port, local int) bool {
	l := p.loop.Load()
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.relays[strconv.Itoa(port)] = net.JoinHostPort("127.0.0.1", strconv.Itoa(local))
	return true
}

// alias は、ループバックのホスト host（ポートは付けない。IPv6 は [] で囲んでも囲まなくてもよい）の別名。
// ループバックでない・もう別名なら false。
func (l *loopback) alias(host string) (string, bool) {
	h := strings.TrimSuffix(strings.ToLower(strings.Trim(host, "[]")), ".")
	switch {
	case h == l.base || strings.HasSuffix(h, "."+l.base):
		return "", false
	case h == "localhost":
		return l.base, true
	case strings.HasSuffix(h, ".localhost"):
		return strings.TrimSuffix(h, "localhost") + l.base, true
	}
	ip, err := netip.ParseAddr(h)
	switch {
	case err != nil:
		return "", false
	case ip.Is4() && (ip.IsLoopback() || ip.IsUnspecified()):
		return "ip4--" + strings.ReplaceAll(ip.String(), ".", "-") + "." + l.base, true
	case ip == netip.IPv6Loopback():
		return "ip6--1." + l.base, true
	}
	return "", false
}

// original は、字 s の中の別名を、元のホストに戻す（URL・ヘッダーの値・クエリのどれでもよい。別名は推測できない字を含むので、
// ほかの字と取り違えない）。
func (l *loopback) original(s string) string {
	if !strings.Contains(s, l.base) {
		return s
	}
	return l.find.ReplaceAllStringFunc(s, func(m string) string {
		sub := l.find.FindStringSubmatch(m)
		if sub[2] != "" {
			return "[::1]"
		}
		if sub[1] == "" {
			return "localhost"
		}
		ip, err := netip.ParseAddr(strings.ReplaceAll(sub[1], "-", "."))
		if err != nil || (!ip.IsLoopback() && !ip.IsUnspecified()) {
			return strings.TrimSuffix(m, l.base) + "localhost"
		}
		return ip.String()
	})
}

// covers は、host（ポートは省ける）が別名か。
func (l *loopback) covers(host string) bool {
	h, _ := splitHost(host)
	return h == l.base || strings.HasSuffix(h, "."+l.base)
}

// splitHost は host（ポートは省ける）を、小文字のホスト（末尾の点は落とす。`localhost.` も localhost と同じ所を指す）と、":ポート"
// （無ければ ""）に分ける。
func splitHost(host string) (string, string) {
	name := func(h string) string { return strings.TrimSuffix(strings.ToLower(h), ".") }
	if h, port, err := net.SplitHostPort(host); err == nil {
		return name(h), ":" + port
	}
	return name(host), ""
}

// restore は、要求 r の中の別名（Host・ヘッダーの値・クエリ）を元のホストに戻す。行き先が別名でない要求（ページが外のサイトに
// 出す要求の Origin・Referer・クエリに入った戻り先の URL など）も戻す：プロキシを通さないときと同じものを、行き先に見せる。
// aliased は、行き先が別名か。本文は書き換えない。返すのは、別名のページの要求として、応答を直すか（rename の fromAlias）。
//
// リモートのマシンのページが、別名でない行き先に出す要求だけは、Origin と Referer を別名のまま送り、応答も直さない。
// `http://localhost:…` を名乗らせると、このマシンのコンテナーや VM・LAN のほかのマシンの、開発中のページだけを許すサービスの応答を、
// 読めてしまう（自分のアドレスを持つので、guard では見分けられない）。
func (l *loopback) restore(r *http.Request, aliased bool) bool {
	fromAlias := aliased || strings.Contains(r.Header.Get("Origin"), l.base) || strings.Contains(r.Header.Get("Referer"), l.base)
	outward := !aliased && l.isRemote()
	r.Host = l.original(r.Host)
	r.URL.RawQuery = l.original(r.URL.RawQuery)
	for name, vs := range r.Header {
		if outward && (name == "Origin" || name == "Referer") {
			continue
		}
		for i, v := range vs {
			vs[i] = l.original(v)
		}
	}
	return fromAlias && !outward
}

// isRemote は、別名の指す先が、リモートのマシンのループバックか。
func (l *loopback) isRemote() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.remote
}

// relay は、別名で頼まれた行き先（元のホスト host と、その scheme）に、実際につなぐ先。"" なら host にそのままつなぐ。
// リモートのマシンのループバックで、中継していないポートなら、エラー。中継の先はリモートの localhost なので、127.0.0.2 のような
// ほかのループバックのアドレスも、エラー（同じポートの別のサービスに届かないように。URL バーから開くときの
// ui/gui/shell/src/open_url.rs の reaches_localhost と同じ）。
func (l *loopback) relay(host, scheme string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.remote {
		return "", nil
	}
	h, port, err := net.SplitHostPort(withPortOf(host, scheme))
	if err != nil {
		return "", err
	}
	if ip, err := netip.ParseAddr(strings.TrimSuffix(h, ".")); err == nil && ip.Is4() && ip.IsLoopback() && ip != localhostV4 {
		return "", fmt.Errorf("%s of the remote machine is not relayed; only its localhost is", ip)
	}
	if to := l.relays[port]; to != "" {
		return to, nil
	}
	return "", fmt.Errorf("port %s of the remote machine is not relayed; open it in the URL bar first", port)
}

// guard は、行き先につなぐ直前の確かめ（net.Dialer の ControlContext）。別名の指す先がリモートのマシンのとき、このマシン自身へは、
// 中継の待ち受け口のほかにつながない。別名の行き先には `http://localhost:…` の Origin を見せるので、つなぐと、リモートの
// マシンのページが、このマシンのサービスから、このマシンで開発中のページに見え、応答を読めてしまう。
// 名前の書き方（127.0.0.1 を引く名前・末尾の点・10 進の IP アドレスなど）で見分けると漏れるので、名前を引いたあとの、本当につなぐ
// アドレスを見る。
func (l *loopback) guard(_ context.Context, _, address string, _ syscall.RawConn) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.remote {
		return nil
	}
	for _, to := range l.relays {
		if address == to {
			return nil
		}
	}
	to, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	own, err := ownAddr(to.Addr())
	if err != nil {
		return err
	}
	if own {
		return fmt.Errorf("a page of a remote machine cannot connect to this machine (%s)", address)
	}
	return nil
}

// ownAddr は、ip につなぐと、このマシン自身に届くか：ループバック・未指定のアドレス（0.0.0.0 など。OS がループバックにつなぐ）・
// このマシンのネットワークのアドレス（LAN・VPN など。すべてのアドレスで待ち受けているサービスに届く）。
func ownAddr(ip netip.Addr) (bool, error) {
	ip = ip.Unmap().WithZone("")
	if ip.IsLoopback() || ip.IsUnspecified() {
		return true, nil
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false, err
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			if own, ok := netip.AddrFromSlice(n.IP); ok && own.Unmap() == ip {
				return true, nil
			}
		}
	}
	return false, nil
}

// dialFor は、パネルで書いた行き先 target（元のホストの host:port）に、実際につなぐ先（relay）。ループバックでなければ ""。
func (l *loopback) dialFor(target string) (string, error) {
	h, _ := splitHost(target)
	if _, ok := l.alias(h); !ok {
		return "", nil
	}
	return l.relay(target, "")
}

// urlHosts は、字の中の http・https・ws・wss の URL の、頭からポートの前まで。
var urlHosts = regexp.MustCompile(`(?i)\b((?:https?|wss?)://)([a-z0-9.-]+|\[[0-9a-f:.]+\])(:\d+)?($|[/?#\s,;"'<>])`)

// aliasURLs は、字 s の中の、ループバックを指す URL のホストを、別名に替える。
func (l *loopback) aliasURLs(s string) string {
	return urlHosts.ReplaceAllStringFunc(s, func(m string) string {
		sub := urlHosts.FindStringSubmatch(m)
		if a, ok := l.alias(sub[2]); ok {
			return sub[1] + a + sub[3] + sub[4]
		}
		return m
	})
}

// aliasURL は、URL 1 つ（origin だけでもよい）が指す所がループバックなら、そのホストを別名に替える。クエリの中の URL は替えない。
func (l *loopback) aliasURL(s string) string {
	if at := urlHosts.FindStringIndex(s); at != nil && at[0] == 0 {
		return l.aliasURLs(s[:at[1]]) + s[at[1]:]
	}
	return s
}

// 応答のヘッダーのうち、WebView がその中の URL を開く・ページの origin と比べるもの（名前は http.Header のキーの形）。
var (
	// urlHeaders は、値が URL 1 つのもの。textHeaders は、値の途中に URL が入るもの。
	urlHeaders  = []string{"Location", "Content-Location", "Sourcemap"}
	textHeaders = []string{"Refresh", "Link"}
	// originHeaders は、ページの origin と比べるもの。別名のページが出した要求の応答でだけ替える。
	originHeaders = []string{"Access-Control-Allow-Origin", "Timing-Allow-Origin"}
)

// rename は、WebView に返す応答のヘッダーの、ループバックを指す名前を別名に替える（記録には、行き先が返したままのものが残る）。
// 外のサイトの応答にも使う（ログインのあとに localhost へ戻すリダイレクトなど）。cookieHost は、別名で頼まれた要求の元の
// ホスト（別名でなければ ""）。fromAlias は、別名のページの要求として直すか（restore）。
func (l *loopback) rename(h http.Header, cookieHost string, fromAlias bool) {
	for _, name := range urlHeaders {
		for i, v := range h[name] {
			h[name][i] = l.aliasURL(v)
		}
	}
	texts := textHeaders
	if fromAlias {
		texts = slices.Concat(textHeaders, originHeaders)
		// 外のサイトの応答でも直す：frame-ancestors は、埋め込んだページ（別名）の origin と比べる
		for _, name := range []string{"Content-Security-Policy", "Content-Security-Policy-Report-Only"} {
			for i, v := range h[name] {
				h[name][i] = l.widenPolicy(v)
			}
		}
	}
	for _, name := range texts {
		for i, v := range h[name] {
			h[name][i] = l.aliasURLs(v)
		}
	}
	if cookieHost != "" {
		for i, v := range h["Set-Cookie"] {
			h["Set-Cookie"][i] = l.renameCookie(v, cookieHost)
		}
	}
}

// policySource は、CSP の行き先 1 つ（scheme と、ポート・パスは省ける）。
var policySource = regexp.MustCompile(`(?i)^((?:https?|wss?)://)?([a-z0-9.*-]+|\[[0-9a-f:.]+\])(:(?:\d+|\*))?(/.*)?$`)

// widenPolicy は、CSP の、ループバックを許している所に、別名も足す（元の名前も残す：ページの中の img などが、元の名前のまま
// 読むことがある）。
func (l *loopback) widenPolicy(policy string) string {
	changed := false
	directives := strings.Split(policy, ";")
	for i, d := range directives {
		tokens := strings.Fields(d)
		out := make([]string, 0, len(tokens))
		for _, t := range tokens {
			out = append(out, t)
			sub := policySource.FindStringSubmatch(t)
			if sub == nil {
				continue
			}
			if a, ok := l.alias(sub[2]); ok {
				out = append(out, sub[1]+a+sub[3]+sub[4])
				changed = true
			}
		}
		directives[i] = strings.Join(out, " ")
	}
	if !changed {
		return policy
	}
	return strings.Join(directives, "; ")
}

// renameCookie は、ホスト host の応答の Set-Cookie 1 つの Domain を、別名に合わせる。Domain が host そのもので、下の名前を
// 持てないもの（localhost・IP アドレス）なら、Domain を消す（そのホストだけの Cookie。ブラウザも同じに扱う）。
// host の親でない Domain は、そのまま渡す（ブラウザが断る）。
func (l *loopback) renameCookie(cookie, host string) string {
	parts := strings.Split(cookie, ";")
	out := parts[:0:0]
	for i, part := range parts {
		name, value, _ := strings.Cut(part, "=")
		d := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(value), "."))
		if i == 0 || !strings.EqualFold(strings.TrimSpace(name), "Domain") || d == "" {
			out = append(out, part)
			continue
		}
		switch {
		case d != host && !strings.HasSuffix(host, "."+d), d == "localhost" && host != d:
			out = append(out, part)
		case strings.HasSuffix(d, ".localhost"):
			a, _ := l.alias(d)
			out = append(out, " Domain="+a)
		}
	}
	return strings.Join(out, ";")
}

// tunnelTarget は、CONNECT で頼まれた行き先 target（host:port）の、中身を見ずに中継するときのつなぐ先。
func (p *Proxy) tunnelTarget(target string) (string, error) {
	l := p.loop.Load()
	if l == nil || !l.covers(target) {
		return target, nil
	}
	h, port, err := net.SplitHostPort(target)
	if err != nil {
		return "", err
	}
	orig := net.JoinHostPort(strings.Trim(l.original(h), "[]"), port)
	to, err := l.relay(orig, "")
	if err != nil {
		return "", err
	}
	if to != "" {
		return to, nil
	}
	return orig, nil
}
