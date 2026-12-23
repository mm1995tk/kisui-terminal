package i18n

// This file has the strings about the proxy.

import "fmt"

// HelpProxy is the line of "kisui proxy" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpProxy() string {
	return d.pick({
		ja: "HTTP・HTTPS を記録するプロキシを単独で動かし、通った通信を出す",
		en: "Run the proxy that records HTTP and HTTPS by itself, and print the exchanges that pass through it",
	})
}

// ProxyUsage is how to write "kisui proxy": on stdout for "kisui proxy
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) ProxyUsage() string {
	// a sentence goes on after the parentheses, so this is not a note of usage
	return d.usage({
		cmd:  "proxy",
		args: {opt(value("--listen", same("host:port"))), opt(same("-v"))},
		note: none,
	}) + d.pick({
		ja: "  (何も書かなければ 127.0.0.1 の空いているポートで待ち受ける。ほかの端末で使う環境変数を標準エラー出力に、通信 1 つにつき 1 行を標準出力に出す。-v でヘッダーと本文も出す。Ctrl+C で止める)。ウィンドウの Tab をウィンドウのプロキシに通すのは kisui proxy panel|close|stop|hold <tab>（使い方は kisui proxy panel --help）",
		en: "  (listens on 127.0.0.1 and a free port by default; writes the environment variables for another terminal to stderr and a line for each exchange to stdout; -v also prints the headers and the bodies; Ctrl+C stops it). To send a tab of the window through the proxy of the window, use kisui proxy panel|close|stop|hold <tab> (kisui proxy panel --help).",
	})
}

// ProxyFailed is on stderr when "kisui proxy" could not start, or stopped
// with an error.
func (d Dictionary) ProxyFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui proxy: %s", err),
		en: fmt.Sprintf("kisui proxy: %s", err),
	})
}

// ProxyListening is the first line that "kisui proxy" writes to stderr,
// after "# ", above the lines to paste into another terminal. addr is where
// it listens.
func (d Dictionary) ProxyListening(addr string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui proxy は %s で待ち受けています。ほかの端末の HTTP・HTTPS を通すには、その端末で次の行を実行してください:", addr),
		en: fmt.Sprintf("kisui proxy is listening on %s. To send the HTTP and HTTPS of another terminal through it, run these lines there:", addr),
	})
}

// ProxyCA is on stderr, after "# ", under the lines to paste that "kisui
// proxy" writes. path is the certificate of its certificate authority.
func (d Dictionary) ProxyCA(path string) string {
	return d.pick({
		ja: fmt.Sprintf("このプロキシの認証局は %s です。OS には入れていません。上の変数を読むプログラムだけが信じます。", path),
		en: fmt.Sprintf("The certificate authority of this proxy is %s. It is not installed in the OS: only programs that read the variables above trust it.", path),
	})
}

// ProxyOpen is the warning that "kisui proxy" writes to stderr, after "# ",
// when --listen lets other machines reach it. addr is where it listens.
func (d Dictionary) ProxyOpen(addr string) string {
	return d.pick({
		ja: fmt.Sprintf("注意: %s は loopback のアドレスではありません。ここに届く人は誰でも、このプロキシを使えます。", addr),
		en: fmt.Sprintf("Warning: %s is not a loopback address. Anyone who can reach it can use this proxy.", addr),
	})
}

// ProxyFlowFailed is in the line of an exchange that "kisui proxy" writes to
// stdout, in front of the reason why the exchange failed.
func (d Dictionary) ProxyFlowFailed() string {
	return d.pick({
		ja: "失敗",
		en: "failed",
	})
}

// ProxyBodyTruncated is on stdout after a body that "kisui proxy -v" shows,
// when only the start of the body is kept.
func (d Dictionary) ProxyBodyTruncated() string {
	return d.pick({
		ja: "（本文の続きは残していません）",
		en: "(the rest of the body is not kept)",
	})
}

// ProxyBodyBinary is on stdout in place of a body that "kisui proxy -v"
// cannot show as text. size is the size of the body, such as "1.5kB".
func (d Dictionary) ProxyBodyBinary(size string) string {
	return d.pick({
		ja: fmt.Sprintf("（字でない本文: %s）", size),
		en: fmt.Sprintf("(a body that is not text: %s)", size),
	})
}

// HelpProxyPanel is the line of "kisui proxy panel" in the list of commands
// of "kisui --help".
func (d Dictionary) HelpProxyPanel() string {
	return d.pick({
		ja: "ウィンドウの Tab のプロキシのパネルを開き、その Tab をプロキシに通す（id か名前で指す）",
		en: "Open the proxy panel of a tab of the window, and send the tab through the proxy (by its id or name)",
	})
}

// ProxyPanelUsage is how to write "kisui proxy panel": on stdout for "kisui
// proxy panel --help", and on stderr when its arguments are wrong.
func (d Dictionary) ProxyPanelUsage() string {
	return d.usage({
		cmd:  "proxy panel",
		args: {argTab},
		note: {
			ja: "<tab> は Terminal tab か Browser tab。kisui tab list に出る id か名前で指す。まだ通していなければ通し始める。キーをパネルに向けるのは、その Tab を出しているときだけ",
			en: "<tab> is a terminal tab or a browser tab, by the id kisui tab list prints or its name; a tab that is not yet on the proxy starts; the keys go to the panel only when the tab is shown",
		},
	})
}

// HelpProxyClose is the line of "kisui proxy close" in the list of commands
// of "kisui --help".
func (d Dictionary) HelpProxyClose() string {
	return d.pick({
		ja: "ウィンドウの Tab のプロキシのパネルを閉じる（Tab はプロキシに通したまま）",
		en: "Close the proxy panel of a tab of the window (the tab stays on the proxy)",
	})
}

// ProxyCloseUsage is how to write "kisui proxy close": on stdout for "kisui
// proxy close --help", and on stderr when its arguments are wrong.
func (d Dictionary) ProxyCloseUsage() string {
	return d.usage({
		cmd:  "proxy close",
		args: {argTab},
		note: {
			ja: "Tab はプロキシに通したまま。止めた要求がパネルに残っている間は断る",
			en: "the tab stays on the proxy; refused while held requests wait in the panel",
		},
	})
}

// HelpProxyStop is the line of "kisui proxy stop" in the list of commands of
// "kisui --help".
func (d Dictionary) HelpProxyStop() string {
	return d.pick({
		ja: "ウィンドウの Tab をプロキシに通すのをやめる",
		en: "Stop sending a tab of the window through the proxy",
	})
}

// ProxyStopUsage is how to write "kisui proxy stop": on stdout for "kisui
// proxy stop --help", and on stderr when its arguments are wrong.
func (d Dictionary) ProxyStopUsage() string {
	return d.usage({
		cmd:  "proxy stop",
		args: {argTab},
		note: none,
	})
}

// HelpProxyHold is the line of "kisui proxy hold" in the list of commands of
// "kisui --help".
func (d Dictionary) HelpProxyHold() string {
	return d.pick({
		ja: "ウィンドウの Tab の要求を、行き先に送る前に止める（--off で止めるのをやめる）",
		en: "Hold the requests of a tab of the window before they go out (--off: stop holding)",
	})
}

// ProxyHoldUsage is how to write "kisui proxy hold": on stdout for "kisui
// proxy hold --help", and on stderr when its arguments are wrong.
func (d Dictionary) ProxyHoldUsage() string {
	return d.usage({
		cmd:  "proxy hold",
		args: {opt(same("--off")), argTab},
		note: {
			ja: "プロキシに通している Tab だけ。止めた要求を流す・捨てるために、パネルが開く。--off で止めるのをやめる。止めた要求がパネルに残っている間は断る",
			en: "the tab must be on the proxy; the panel opens to forward or drop the held requests; --off stops holding, and is refused while held requests wait in the panel",
		},
	})
}
