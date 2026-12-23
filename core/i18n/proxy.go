package i18n

// This file has the strings about the proxy.

import "fmt"

func (d Dictionary) HelpProxy() string {
	return d.pick({
		ja: "HTTP・HTTPS を記録するプロキシを単独で動かし、通った通信を出す",
		en: "Run the proxy that records HTTP and HTTPS by itself, and print the exchanges that pass through it",
	})
}

func (d Dictionary) ProxyUsage() string {
	return d.pick({
		ja: "usage: kisui proxy [--listen <host:port>] [-v]  (何も書かなければ 127.0.0.1 の空いているポートで待ち受ける。ほかの端末で使う環境変数を標準エラー出力に、通信 1 つにつき 1 行を標準出力に出す。-v でヘッダーと本文も出す。Ctrl+C で止める)。ウィンドウの Tab をウィンドウのプロキシに通すのは kisui proxy panel|close|stop|hold <tab>（使い方は kisui proxy panel --help）",
		en: "usage: kisui proxy [--listen <host:port>] [-v]  (listens on 127.0.0.1 and a free port by default; writes the environment variables for another terminal to stderr and a line for each exchange to stdout; -v also prints the headers and the bodies; Ctrl+C stops it). To send a tab of the window through the proxy of the window, use kisui proxy panel|close|stop|hold <tab> (kisui proxy panel --help).",
	})
}

func (d Dictionary) ProxyFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui proxy: %s", err),
		en: fmt.Sprintf("kisui proxy: %s", err),
	})
}

func (d Dictionary) ProxyListening(addr string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui proxy は %s で待ち受けています。ほかの端末の HTTP・HTTPS を通すには、その端末で次の行を実行してください:", addr),
		en: fmt.Sprintf("kisui proxy is listening on %s. To send the HTTP and HTTPS of another terminal through it, run these lines there:", addr),
	})
}

func (d Dictionary) ProxyCA(path string) string {
	return d.pick({
		ja: fmt.Sprintf("このプロキシの認証局は %s です。OS には入れていません。上の変数を読むプログラムだけが信じます。", path),
		en: fmt.Sprintf("The certificate authority of this proxy is %s. It is not installed in the OS: only programs that read the variables above trust it.", path),
	})
}

func (d Dictionary) ProxyOpen(addr string) string {
	return d.pick({
		ja: fmt.Sprintf("注意: %s は loopback のアドレスではありません。ここに届く人は誰でも、このプロキシを使えます。", addr),
		en: fmt.Sprintf("Warning: %s is not a loopback address. Anyone who can reach it can use this proxy.", addr),
	})
}

func (d Dictionary) ProxyFlowFailed() string {
	return d.pick({
		ja: "失敗",
		en: "failed",
	})
}

func (d Dictionary) ProxyBodyTruncated() string {
	return d.pick({
		ja: "（本文の続きは残していません）",
		en: "(the rest of the body is not kept)",
	})
}

func (d Dictionary) ProxyBodyBinary(size string) string {
	return d.pick({
		ja: fmt.Sprintf("（字でない本文: %s）", size),
		en: fmt.Sprintf("(a body that is not text: %s)", size),
	})
}

func (d Dictionary) HelpProxyPanel() string {
	return d.pick({
		ja: "ウィンドウの Tab のプロキシのパネルを開き、その Tab をプロキシに通す（id か名前で指す）",
		en: "Open the proxy panel of a tab of the window, and send the tab through the proxy (by its id or name)",
	})
}

func (d Dictionary) ProxyPanelUsage() string {
	return d.pick({
		ja: "usage: kisui proxy panel <tab>（<tab> は Terminal tab か Browser tab。kisui tab list に出る id か名前で指す。まだ通していなければ通し始める。キーをパネルに向けるのは、その Tab を出しているときだけ）",
		en: "usage: kisui proxy panel <tab>  (<tab> is a terminal tab or a browser tab, by the id kisui tab list prints or its name; a tab that is not yet on the proxy starts; the keys go to the panel only when the tab is shown)",
	})
}

func (d Dictionary) HelpProxyClose() string {
	return d.pick({
		ja: "ウィンドウの Tab のプロキシのパネルを閉じる（Tab はプロキシに通したまま）",
		en: "Close the proxy panel of a tab of the window (the tab stays on the proxy)",
	})
}

func (d Dictionary) ProxyCloseUsage() string {
	return d.pick({
		ja: "usage: kisui proxy close <tab>（Tab はプロキシに通したまま。止めた要求がパネルに残っている間は断る）",
		en: "usage: kisui proxy close <tab>  (the tab stays on the proxy; refused while held requests wait in the panel)",
	})
}

func (d Dictionary) HelpProxyStop() string {
	return d.pick({
		ja: "ウィンドウの Tab をプロキシに通すのをやめる",
		en: "Stop sending a tab of the window through the proxy",
	})
}

func (d Dictionary) ProxyStopUsage() string {
	return d.pick({
		ja: "usage: kisui proxy stop <tab>",
		en: "usage: kisui proxy stop <tab>",
	})
}

func (d Dictionary) HelpProxyHold() string {
	return d.pick({
		ja: "ウィンドウの Tab の要求を、行き先に送る前に止める（--off で止めるのをやめる）",
		en: "Hold the requests of a tab of the window before they go out (--off: stop holding)",
	})
}

func (d Dictionary) ProxyHoldUsage() string {
	return d.pick({
		ja: "usage: kisui proxy hold [--off] <tab>（プロキシに通している Tab だけ。止めた要求を流す・捨てるために、パネルが開く。--off で止めるのをやめる。止めた要求がパネルに残っている間は断る）",
		en: "usage: kisui proxy hold [--off] <tab>  (the tab must be on the proxy; the panel opens to forward or drop the held requests; --off stops holding, and is refused while held requests wait in the panel)",
	})
}
