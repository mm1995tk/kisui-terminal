package dict

// explorer is the strings about the file tree.
var explorer = table{
	"ex.configreloaded": {
		ja: "設定を再読み込みしました: %s",
		en: "Reloaded the config: %s",
	},
	"ex.lsprestarted": {
		ja: "言語サーバーを再起動しました",
		en: "Restarted the language server",
	},
	"ex.moreunsaved": {
		ja: "他にも未保存のファイルが %d 個あります",
		en: "There are %d more unsaved files",
	},
	"ex.newfile.usage": {
		ja: "使い方: :new <パス>（ファイルには名前が必要です）",
		en: "Usage: :new <path> (a file needs a name)",
	},
	"ex.nosubst": {
		ja: "単体編集モードでは :%s を使えません",
		en: ":%s is not available in single-file mode",
	},
	"ex.quitunsaved": {
		ja: "未保存のファイルが %d 個あります（Space q Q で破棄して終了、Space q w で保存して終了）",
		en: "There are %d unsaved files (Space q Q to discard and quit, Space q w to save and quit)",
	},
	"ex.reloaded": {
		ja: "再読み込みしました",
		en: "Reloaded",
	},
	"ex.themeis": {
		ja: "テーマ: %s",
		en: "Theme: %s",
	},
	"ex.unknowncmd": {
		ja: "不明なコマンド: %s",
		en: "Unknown command: %s",
	},
	"ex.unknowntheme": {
		ja: "不明なテーマ: %s（選べるテーマ: %s）",
		en: "Unknown theme: %s (available themes: %s)",
	},
	"ex.unknowntheme.default": {
		ja: "不明なテーマ: %s（github-dark を使います）",
		en: "Unknown theme: %s (using github-dark)",
	},
}
