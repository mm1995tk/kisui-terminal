package i18n

// This file has the strings about the clipboard and notifications.

import "fmt"

// HelpNotify is the line of "kisui notify" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpNotify() string {
	return d.pick({
		ja: "ウィンドウの動くコンピュータにデスクトップ通知を出す（kisui-terminal のペインの中で）",
		en: "Show a desktop notification on the computer the window runs on (in a pane of kisui-terminal)",
	})
}

// HelpClipboardCopy is the line of "kisui clipboard copy" in the list of
// commands of "kisui --help" and "kisui clipboard --help".
func (d Dictionary) HelpClipboardCopy() string {
	return d.pick({
		ja: "標準入力の文を、ウィンドウの動くコンピュータのクリップボードに入れる",
		en: "Put the text of stdin on the clipboard of the computer the window runs on",
	})
}

// HelpClipboardPaste is the line of "kisui clipboard paste" in the list of
// commands of "kisui --help" and "kisui clipboard --help".
func (d Dictionary) HelpClipboardPaste() string {
	return d.pick({
		ja: "ウィンドウの動くコンピュータのクリップボードの文を出す（許したときだけ）",
		en: "Print the text on the clipboard of the computer the window runs on (when you allow it)",
	})
}

// NotifyUsage is how to write "kisui notify": on stdout for "kisui notify
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) NotifyUsage() string {
	return d.pick({
		ja: "usage: kisui notify <文>",
		en: "usage: kisui notify <text>",
	})
}

// ClipboardCopyUsage is how to write "kisui clipboard copy": on stdout for
// "kisui clipboard copy --help", and on stderr when its arguments are wrong.
func (d Dictionary) ClipboardCopyUsage() string {
	return d.pick({
		ja: "usage: kisui clipboard copy（標準入力の文をクリップボードに入れる。例: echo hello | kisui clipboard copy）",
		en: "usage: kisui clipboard copy  (puts the text of stdin on the clipboard: echo hello | kisui clipboard copy)",
	})
}

// ClipboardPasteUsage is how to write "kisui clipboard paste": on stdout for
// "kisui clipboard paste --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) ClipboardPasteUsage() string {
	return d.pick({
		ja: "usage: kisui clipboard paste（クリップボードの文を出す）",
		en: "usage: kisui clipboard paste  (prints the text on the clipboard)",
	})
}

// ClipboardDenied is on stderr when the person at the Window did not allow
// command ("kisui clipboard paste") to read the clipboard.
func (d Dictionary) ClipboardDenied(command string) string {
	return d.pick({
		ja: fmt.Sprintf("%s: kisui-terminal で許されなかったので、クリップボードを読みませんでした", command),
		en: fmt.Sprintf("%s: the clipboard was not read, because it was not allowed in kisui-terminal", command),
	})
}

// TTYNone is on stderr when command ("kisui notify", "kisui clipboard copy"
// or "kisui clipboard paste") has no terminal to talk to.
func (d Dictionary) TTYNone(command string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("%s: 話しかける端末がありません（%s）。kisui-terminal のペインの中で使ってください。", command, err),
		en: fmt.Sprintf("%s: there is no terminal to talk to (%s). Run it in a pane of kisui-terminal.", command, err),
	})
}

// TTYTimeout is on stderr when the terminal did not answer command (see
// TTYNone).
func (d Dictionary) TTYTimeout(command string) string {
	return d.pick({
		ja: fmt.Sprintf("%s: 端末が答えませんでした。kisui-terminal のペインの中（と、kitty のクリップボードの取り決めを話す端末）で使えます。", command),
		en: fmt.Sprintf("%s: the terminal did not answer. It works in the panes of kisui-terminal (and in terminals that speak kitty's clipboard protocol).", command),
	})
}

// TTYFailed is on stderr when command (see TTYNone) failed for another
// reason.
func (d Dictionary) TTYFailed(command string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("%s: %s", command, err),
		en: fmt.Sprintf("%s: %s", command, err),
	})
}

// HelpClipboardHistory is the line of "kisui clipboard history" in the list
// of commands of "kisui --help" and "kisui clipboard --help".
func (d Dictionary) HelpClipboardHistory() string {
	return d.pick({
		ja: "ウィンドウのクリップボードの履歴を出す（毎回、許したときだけ。ウィンドウの動くコンピュータの Pane からだけ）",
		en: "Print the clipboard history of the window (when you allow it, each time; only from a pane of the computer the window runs on)",
	})
}

// ClipboardHistoryUsage is how to write "kisui clipboard history": on stdout
// for "kisui clipboard history --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) ClipboardHistoryUsage() string {
	return d.pick({
		ja: "usage: kisui clipboard history [--json]（前にコピーした文を、新しい順に 1 行ずつ出す。長いものは切る。--json は全部を出す。ウィンドウが毎回、許すかを聞く）",
		en: "usage: kisui clipboard history [--json]  (prints the text copied before, newest first: one line each, cut when long; --json prints all of each; the window asks every time whether to allow it)",
	})
}
