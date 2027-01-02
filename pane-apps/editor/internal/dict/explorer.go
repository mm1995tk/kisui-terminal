package dict

// This file has the strings about the file tree.

import "fmt"

func (d Dict) ExConfigReloaded(files string) string {
	return d.pick({
		ja: fmt.Sprintf("設定を再読み込みしました: %s", files),
		en: fmt.Sprintf("Reloaded the config: %s", files),
	})
}

func (d Dict) ExLSPRestarted() string {
	return d.pick({
		ja: "言語サーバーを再起動しました",
		en: "Restarted the language server",
	})
}

func (d Dict) ExMoreUnsaved(n int) string {
	return d.pick({
		ja: fmt.Sprintf("他にも未保存のファイルが %d 個あります", n),
		en: fmt.Sprintf("There are %d more unsaved files", n),
	})
}

// ExUnnamedUnsaved is on the status line when :wqa does not quit: n texts have unsaved
// changes and no file name to save them under.
func (d Dict) ExUnnamedUnsaved(n int) string {
	return d.pick({
		ja: fmt.Sprintf("ファイル名の無い未保存の本文が %d 個あります（:w <パス> で保存、:q! で破棄して終了）", n),
		en: fmt.Sprintf("%d unsaved without a file name (:w <path> saves, :q! discards and quits)", n),
	})
}

func (d Dict) ExNewFileUsage() string {
	return d.pick({
		ja: "使い方: :new <パス>（ファイルには名前が必要です）",
		en: "Usage: :new <path> (a file needs a name)",
	})
}

func (d Dict) ExNoSubst(name string) string {
	return d.pick({
		ja: fmt.Sprintf("単体編集モードでは :%s を使えません", name),
		en: fmt.Sprintf(":%s is not available in single-file mode", name),
	})
}

func (d Dict) ExQuitUnsaved(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイルが %d 個あります（Space q Q で破棄して終了、Space q w で保存して終了）", n),
		en: fmt.Sprintf("There are %d unsaved files (Space q Q to discard and quit, Space q w to save and quit)", n),
	})
}

func (d Dict) ExReloaded() string {
	return d.pick({
		ja: "再読み込みしました",
		en: "Reloaded",
	})
}

func (d Dict) ExThemeIs(name string) string {
	return d.pick({
		ja: fmt.Sprintf("テーマ: %s", name),
		en: fmt.Sprintf("Theme: %s", name),
	})
}

func (d Dict) ExUnknownCmd(name string) string {
	return d.pick({
		ja: fmt.Sprintf("不明なコマンド: %s", name),
		en: fmt.Sprintf("Unknown command: %s", name),
	})
}

func (d Dict) ExUnknownTheme(name, themes string) string {
	return d.pick({
		ja: fmt.Sprintf("不明なテーマ: %s（選べるテーマ: %s）", name, themes),
		en: fmt.Sprintf("Unknown theme: %s (available themes: %s)", name, themes),
	})
}

func (d Dict) ExUnknownThemeDefault(name string) string {
	return d.pick({
		ja: fmt.Sprintf("不明なテーマ: %s（github-dark を使います）", name),
		en: fmt.Sprintf("Unknown theme: %s (using github-dark)", name),
	})
}
