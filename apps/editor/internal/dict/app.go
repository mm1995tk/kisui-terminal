package dict

// app is the strings about the editor as a whole: its files, tabs and window, the bars,
// the questions on the status line, and the panel of the terminal.
var app = table{
	"app.cantopen": {
		ja: "ファイルを開けません",
		en: "Cannot open the file",
	},
	"app.cdcontrol": {
		ja: "cd しませんでした。パスに制御文字が入っていて、シェルがキーとして受け取るためです: %s",
		en: "Did not cd: the path has control characters, which a shell would run as keys: %s",
	},
	"app.closeask": {
		ja: "未保存のファイル %d 個を破棄して閉じますか？",
		en: "Discard %d unsaved files and close?",
	},
	"app.closeunsavedn": {
		ja: "未保存のファイルが %d 個あるため、何も閉じませんでした。保存する（Space b S）か、Space b d で 1 つずつ破棄して閉じます",
		en: "%d files have unsaved changes, so nothing was closed. Save them (Space b S), or close each with Space b d to discard it",
	},
	"app.closeunsaved": {
		ja: "%s の未保存の変更を破棄して閉じますか？",
		en: "Discard the unsaved changes of %s and close it?",
	},
	"app.confirmdelete": {
		ja: "%s を削除しますか？",
		en: "Delete %s?",
	},
	"app.copied": {
		ja: "コピーしました",
		en: "Copied",
	},
	"app.cursors": {
		ja: "%d カーソル ",
		en: "%d cursors ",
	},
	"app.deleted": {
		ja: "削除しました: %s",
		en: "Deleted: %s",
	},
	"app.exists": {
		ja: "既に存在します: %s",
		en: "Already exists: %s",
	},
	"app.find":      same("Search"),
	"app.findlabel": same(" Search: "),
	"app.formatted": {
		ja: "整形しました",
		en: "Formatted",
	},
	"app.fullpreview": {
		ja: "全幅プレビュー中は編集できません",
		en: "Cannot edit while the preview is full width",
	},
	"app.hovercopied": {
		ja: "ホバーをコピーしました",
		en: "Copied the hover",
	},
	"app.hoverselcopied": {
		ja: "ホバーから %d 文字をコピーしました",
		en: "Copied %d characters from the hover",
	},
	"app.newfile":   same("New file"),
	"app.newfolder": same("New folder"),
	"app.newname":   same("New name"),
	"app.nohover": {
		ja: "ホバー情報はありません",
		en: "No hover information",
	},
	"app.nopathfile": {
		ja: "パスをコピーできるファイルがありません",
		en: "No file to copy the path of",
	},
	"app.notfound": {
		ja: "見つかりません: ",
		en: "Not found: ",
	},
	"app.opened": {
		ja: "開きました: %s",
		en: "Opened: %s",
	},
	"app.pane.changes":  same("Changes"),
	"app.pane.terminal": same("Terminal"),
	"app.pane.tree":     same("File tree"),
	"app.nodegone": {
		ja: "もうファイルツリーにありません: %s",
		en: "Not in the file tree any more: %s",
	},
	"app.pathcopied": {
		ja: "パスをコピーしました: %s",
		en: "Copied the path: %s",
	},
	"buffer.readonly": {
		ja: "読み取り専用です",
		en: "This is read-only",
	},
	"title.copy":   same(" copy "),
	"title.copied": same(" copied "),
	"toast.copied": {
		ja: "コピーしました",
		en: "Copied",
	},
	"app.pendingcomments": {
		ja: "未送信コメント %d 件   ",
		en: "%d unsent comments   ",
	},
	"app.restartunsaved": {
		ja: "未保存のファイルが %d 個あるため、始め直しませんでした。先に保存してください（Space b S）",
		en: "%d files have unsaved changes, so the editor did not restart. Save them first (Space b S)",
	},
	"app.restartunsent": {
		ja: "まだ送っていないレビューのコメントがあるため、始め直しませんでした。先に送るか、消してください",
		en: "Review comments are not sent yet, so the editor did not restart. Send or delete them first",
	},
	"app.quitunsaved": {
		ja: "未保存のファイル %d 個を破棄して終了しますか？",
		en: "Discard %d unsaved files and quit?",
	},
	"app.renamed": {
		ja: "名前を変更しました: %s",
		en: "Renamed: %s",
	},
	"app.reviewhint": same(" Space v  Review"),
	"app.saveas":     same("Save to"),
	"app.saved": {
		ja: "保存しました: %s",
		en: "Saved: %s",
	},
	"app.savedmany": {
		ja: "%d 個のファイルを保存しました",
		en: "Saved %d files",
	},
	"app.selected": {
		ja: " (%d 文字選択)",
		en: " (%d chars selected)",
	},
	"app.spaces": {
		ja: "スペース: %d",
		en: "Spaces: %d",
	},
	"app.tab": {
		ja: "タブ",
		en: "Tab",
	},
	"app.termcopied": {
		ja: "ターミナルから %d 文字をコピーしました",
		en: "Copied %d characters from the terminal",
	},
	"app.termcopybig": {
		ja: "ターミナルからのコピーが大きすぎるため、コピーしませんでした",
		en: "The copy from the terminal is too large, so it was not copied",
	},
	"app.notregular": {
		ja: "通常のファイルではありません: %s",
		en: "Not a regular file: %s",
	},
	"image.toolarge": {
		ja: "画像が大きすぎて表示できません (%d x %d 画素)",
		en: "The image is too large to show (%d x %d pixels)",
	},
	"app.toolarge": {
		ja: "ファイルが大きすぎます (10MB 超): %s",
		en: "File is too large (over 10MB): %s",
	},
	"app.toosmall": {
		ja: "ウィンドウが小さすぎます",
		en: "The window is too small",
	},
	"app.treerefreshed": {
		ja: "ファイルツリーを更新しました",
		en: "Refreshed the file tree",
	},
	"buffer.binary": {
		ja: "バイナリファイルは開けません",
		en: "Cannot open a binary file",
	},
	"buffer.nomatch": {
		ja: "一致する箇所がありません",
		en: "No matches",
	},
	"buffer.noname": {
		ja: "ファイル名がありません",
		en: "The file has no name",
	},
	"app.nolast": {
		ja: "戻れる別のファイルがありません",
		en: "No other file to go back to",
	},
	"confirm.close":  same("Discard and close"),
	"confirm.delete": same("Delete"),
	"confirm.edit":   same("Keep editing"),
	"confirm.keep":   same("Keep"),
	"confirm.open":   same("Discard and open"),
	"confirm.quit":   same("Discard and quit"),
	"confirm.stash":  same("Stash and switch"),
	"confirm.stay":   same("Don't switch"),
	"fmt.stale": {
		ja: "整形中にバッファが変わったため、整形結果を捨てました",
		en: "Discarded the formatting result because the buffer changed while formatting",
	},
	"fmt.timeout": {
		ja: "%s が %d 秒で終わりませんでした",
		en: "%s did not finish in %d seconds",
	},
	"readonly.tour": {
		ja: "ツアー中は編集できません。q でツアーを終えると編集できます",
		en: "Files cannot be edited during a tour. q ends the tour",
	},
	"image.cantload": {
		ja: "画像を読み込めません: ",
		en: "Cannot load the image: ",
	},
	"open.badurl": {
		ja: "http:// または https:// で始まる URL を 1 つだけ指定してください: %s",
		en: "Specify exactly one URL starting with http:// or https://: %s",
	},
	"open.failed": {
		ja: "%s が失敗しました: %s",
		en: "%s failed: %s",
	},
	"open.failedv": {
		ja: "%s が失敗しました: %v",
		en: "%s failed: %v",
	},
	"open.remote": {
		ja: "SSH 越しではブラウザを開きません（手元の画面に出ないため）",
		en: "Not opening a browser over SSH: it would not appear on your screen",
	},
	"open.noopener": {
		ja: "URL を開くコマンドが見つかりません（%s をインストールしてください）",
		en: "No command to open URLs was found (install %s)",
	},
	"open.unsupportedos": {
		ja: "この OS には対応していません: %s",
		en: "This OS is not supported: %s",
	},
	"resize.hint": same("Resize: ←→↑↓ borders of the focused pane / < > preview / = defaults / Esc to finish"),
	"term.busy": {
		ja: "ターミナルでプログラムが動いています。先に終了してください",
		en: "a program is running in the terminal; quit it first",
	},
	"theme.current": {
		ja: "現在のテーマ",
		en: "Current theme",
	},
	"theme.title": same("Theme"),
	"watch.changed1": {
		ja: "ディスク上で変更されました（未保存の編集あり）: ",
		en: "Changed on disk (with unsaved edits): ",
	},
	"watch.changed2": {
		ja: " — Space b r でディスクの内容を読み込みます。保存すると上書きします",
		en: " — Space b r loads the disk contents. Saving overwrites them",
	},
	"watch.reflected": {
		ja: "外部の変更を反映しました: %s（Space g h で差分モード）",
		en: "Reflected an external change: %s (Space g h for diff mode)",
	},
}
