package dict

// editing is the strings about editing in a buffer.
var editing = table{
	"editkeys.buffers": same("Buffers"),
	"editkeys.copied": {
		ja: "クリップボードにコピーしました",
		en: "Copied to the clipboard",
	},
	"editkeys.cursors": {
		ja: "%d 個のカーソル",
		en: "%d cursors",
	},
	"editkeys.notfoundc": {
		ja: "見つかりません: %c",
		en: "Not found: %c",
	},
	"editkeys.found": {
		ja: "検索: %s  (%d / %d)",
		en: "Search: %s  (%d / %d)",
	},
	"editkeys.search": {
		ja: "検索: %s",
		en: "Search: %s",
	},
	"editkeys.selectfirst": {
		ja: "範囲を選択してから s を押してください",
		en: "Select a range, then press s",
	},
	"editkeys.yanked": {
		ja: "%d 文字をヤンクしました",
		en: "Yanked %d characters",
	},
	"jump.noback": {
		ja: "これ以上戻れません",
		en: "Cannot go back any further",
	},
	"jump.noforward": {
		ja: "これ以上進めません",
		en: "Cannot go forward any further",
	},
	"yank.keys":        same("Enter:paste after  Shift+Enter:paste before  Ctrl+Y:copy  Esc:cancel"),
	"yank.keys.scroll": same("PgUp/PgDn:scroll"),
	"yank.more": {
		ja: "+%d 行",
		en: "+%d lines",
	},
	"yank.more.one": {
		ja: "+1 行",
		en: "+1 line",
	},
	"yank.none": {
		ja: "まだ何もヤンクしていません",
		en: "Nothing has been yanked yet",
	},
	"yank.title": same("Yank history"),
}
