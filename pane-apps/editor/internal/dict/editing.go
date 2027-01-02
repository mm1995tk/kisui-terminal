package dict

// This file has the strings about editing in a buffer.

import "fmt"

func (d Dict) EditingBuffers() string { return d.pick(same("Buffers")) }

func (d Dict) EditingCopied() string {
	return d.pick({
		ja: "クリップボードにコピーしました",
		en: "Copied to the clipboard",
	})
}

func (d Dict) ClipboardUnreadable() string {
	return d.pick({
		ja: "クリップボードを読めませんでした",
		en: "Could not read the clipboard",
	})
}

func (d Dict) ClipboardEmpty() string {
	return d.pick({
		ja: "クリップボードに文字がありません",
		en: "There is no text on the clipboard",
	})
}

// PasteDropped is shown in the status line when something other than the person (an agent,
// another process) moved the keyboard while the clipboard was read for a paste. What happened comes first: the
// status line cuts off the end.
func (d Dict) PasteDropped() string {
	return d.pick({
		ja: "貼り付けと、その後のキーを取りやめました（待つ間に入力先が変わったため）",
		en: "Dropped the paste and the keys after it (the keyboard moved elsewhere meanwhile)",
	})
}

// SaveWithoutPaste is shown in the status line when the pane is closed while the clipboard is
// read for a paste, and a key to save the file was waiting for it: the paste is given up.
func (d Dict) SaveWithoutPaste() string {
	return d.pick({
		ja: "保存していません（閉じるときに、貼り付けを取りやめたため）",
		en: "Not saved (closing gave up the paste before it)",
	})
}

func (d Dict) EditingCursors(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 個のカーソル", n),
		en: fmt.Sprintf("%d cursors", n),
	})
}

func (d Dict) EditingNotFoundC(char rune) string {
	return d.pick({
		ja: fmt.Sprintf("見つかりません: %c", char),
		en: fmt.Sprintf("Not found: %c", char),
	})
}

func (d Dict) EditingFound(text string, at, n int) string {
	return d.pick({
		ja: fmt.Sprintf("検索: %s  (%d / %d)", text, at, n),
		en: fmt.Sprintf("Search: %s  (%d / %d)", text, at, n),
	})
}

func (d Dict) EditingSearch(text string) string {
	return d.pick({
		ja: fmt.Sprintf("検索: %s", text),
		en: fmt.Sprintf("Search: %s", text),
	})
}

func (d Dict) EditingSelectFirst() string {
	return d.pick({
		ja: "範囲を選択してから s を押してください",
		en: "Select a range, then press s",
	})
}

func (d Dict) EditingYanked(chars int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 文字をヤンクしました", chars),
		en: fmt.Sprintf("Yanked %d characters", chars),
	})
}

func (d Dict) JumpNoBack() string {
	return d.pick({
		ja: "これ以上戻れません",
		en: "Cannot go back any further",
	})
}

func (d Dict) JumpNoForward() string {
	return d.pick({
		ja: "これ以上進めません",
		en: "Cannot go forward any further",
	})
}

func (d Dict) YankKeys() string {
	return d.pick(same("Enter:paste after  Shift+Enter:paste before  Ctrl+Y:copy  Esc:cancel"))
}
func (d Dict) YankKeysScroll() string { return d.pick(same("PgUp/PgDn:scroll")) }

func (d Dict) YankMore(n int) string {
	return d.pick({
		ja: fmt.Sprintf("+%d 行", n),
		en: fmt.Sprintf("+%d lines", n),
	})
}

func (d Dict) YankMoreOne() string {
	return d.pick({
		ja: "+1 行",
		en: "+1 line",
	})
}

func (d Dict) YankNone() string {
	return d.pick({
		ja: "まだ何もヤンクしていません",
		en: "Nothing has been yanked yet",
	})
}

func (d Dict) YankTitle() string { return d.pick(same("Yank history")) }
