package dict

// This file has the strings about the editor as a whole: its files, tabs and window, the bars,
// the questions on the status line, and the panel of the terminal.

import "fmt"

func (d Dict) CantOpenFile() string {
	return d.pick({
		ja: "ファイルを開けません",
		en: "Cannot open the file",
	})
}

func (d Dict) TermCDControl(path string) string {
	return d.pick({
		ja: fmt.Sprintf("cd しませんでした。パスに制御文字が入っていて、シェルがキーとして受け取るためです: %s", path),
		en: fmt.Sprintf("Did not cd: the path has control characters, which a shell would run as keys: %s", path),
	})
}

func (d Dict) CloseAsk(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイル %d 個を破棄して閉じますか？", n),
		en: fmt.Sprintf("Discard %d unsaved files and close?", n),
	})
}

func (d Dict) CloseUnsavedMany(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイルが %d 個あるため、何も閉じませんでした。保存する（Space b S）か、Space b d で 1 つずつ破棄して閉じます", n),
		en: fmt.Sprintf("%d files have unsaved changes, so nothing was closed. Save them (Space b S), or close each with Space b d to discard it", n),
	})
}

func (d Dict) CloseUnsaved(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s の未保存の変更を破棄して閉じますか？", path),
		en: fmt.Sprintf("Discard the unsaved changes of %s and close it?", path),
	})
}

func (d Dict) DeleteAsk(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s を削除しますか？", path),
		en: fmt.Sprintf("Delete %s?", path),
	})
}

func (d Dict) Copied() string {
	return d.pick({
		ja: "コピーしました",
		en: "Copied",
	})
}

func (d Dict) Cursors(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d カーソル ", n),
		en: fmt.Sprintf("%d cursors ", n),
	})
}

func (d Dict) Deleted(path string) string {
	return d.pick({
		ja: fmt.Sprintf("削除しました: %s", path),
		en: fmt.Sprintf("Deleted: %s", path),
	})
}

func (d Dict) Exists(path string) string {
	return d.pick({
		ja: fmt.Sprintf("既に存在します: %s", path),
		en: fmt.Sprintf("Already exists: %s", path),
	})
}

func (d Dict) FindTitle() string { return d.pick(same("Search")) }
func (d Dict) FindLabel() string { return d.pick(same(" Search: ")) }

func (d Dict) Formatted() string {
	return d.pick({
		ja: "整形しました",
		en: "Formatted",
	})
}

func (d Dict) FullPreview() string {
	return d.pick({
		ja: "全幅プレビュー中は編集できません",
		en: "Cannot edit while the preview is full width",
	})
}

func (d Dict) CopiedHover() string {
	return d.pick({
		ja: "ホバーをコピーしました",
		en: "Copied the hover",
	})
}

func (d Dict) CopiedHoverSelection(chars int) string {
	return d.pick({
		ja: fmt.Sprintf("ホバーから %d 文字をコピーしました", chars),
		en: fmt.Sprintf("Copied %d characters from the hover", chars),
	})
}

func (d Dict) NewFile() string   { return d.pick(same("New file")) }
func (d Dict) NewFolder() string { return d.pick(same("New folder")) }
func (d Dict) NewName() string   { return d.pick(same("New name")) }

func (d Dict) NoHover() string {
	return d.pick({
		ja: "ホバー情報はありません",
		en: "No hover information",
	})
}

func (d Dict) NoPathFile() string {
	return d.pick({
		ja: "パスをコピーできるファイルがありません",
		en: "No file to copy the path of",
	})
}

func (d Dict) NotFound() string {
	return d.pick({
		ja: "見つかりません: ",
		en: "Not found: ",
	})
}

func (d Dict) Opened(url string) string {
	return d.pick({
		ja: fmt.Sprintf("開きました: %s", url),
		en: fmt.Sprintf("Opened: %s", url),
	})
}

func (d Dict) PaneChanges() string  { return d.pick(same("Changes")) }
func (d Dict) PaneTerminal() string { return d.pick(same("Terminal")) }
func (d Dict) PaneTree() string     { return d.pick(same("File tree")) }

func (d Dict) TreeNodeGone(path string) string {
	return d.pick({
		ja: fmt.Sprintf("もうファイルツリーにありません: %s", path),
		en: fmt.Sprintf("Not in the file tree any more: %s", path),
	})
}

func (d Dict) PathCopied(path string) string {
	return d.pick({
		ja: fmt.Sprintf("パスをコピーしました: %s", path),
		en: fmt.Sprintf("Copied the path: %s", path),
	})
}

func (d Dict) BufferReadOnly() string {
	return d.pick({
		ja: "読み取り専用です",
		en: "This is read-only",
	})
}

// BufferNotUTF8 is the status line when a file that is not UTF-8 is opened, and when
// an edit of it or saving it is refused.
func (d Dict) BufferNotUTF8() string {
	return d.pick({
		ja: "UTF-8 のファイルではないため、表示だけします。編集と保存はできません",
		en: "This file is not UTF-8, so it is only shown. It cannot be edited or saved",
	})
}

func (d Dict) TitleCopy() string   { return d.pick(same(" copy ")) }
func (d Dict) TitleCopied() string { return d.pick(same(" copied ")) }

func (d Dict) ToastCopied() string {
	return d.pick({
		ja: "コピーしました",
		en: "Copied",
	})
}

func (d Dict) PendingComments(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未送信コメント %d 件   ", n),
		en: fmt.Sprintf("%d unsent comments   ", n),
	})
}

func (d Dict) RestartUnsaved(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイルが %d 個あるため、始め直しませんでした。先に保存してください（Space b S）", n),
		en: fmt.Sprintf("%d files have unsaved changes, so the editor did not restart. Save them first (Space b S)", n),
	})
}

func (d Dict) RestartUnsent() string {
	return d.pick({
		ja: "まだ送っていないレビューのコメントがあるため、始め直しませんでした。先に送るか、消してください",
		en: "Review comments are not sent yet, so the editor did not restart. Send or delete them first",
	})
}

func (d Dict) QuitUnsaved(n int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイル %d 個を破棄して終了しますか？", n),
		en: fmt.Sprintf("Discard %d unsaved files and quit?", n),
	})
}

func (d Dict) Renamed(path string) string {
	return d.pick({
		ja: fmt.Sprintf("名前を変更しました: %s", path),
		en: fmt.Sprintf("Renamed: %s", path),
	})
}

func (d Dict) ReviewHint() string { return d.pick(same(" Space v  Review")) }
func (d Dict) SaveAs() string     { return d.pick(same("Save to")) }

func (d Dict) Saved(path string) string {
	return d.pick({
		ja: fmt.Sprintf("保存しました: %s", path),
		en: fmt.Sprintf("Saved: %s", path),
	})
}

func (d Dict) SavedMany(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 個のファイルを保存しました", n),
		en: fmt.Sprintf("Saved %d files", n),
	})
}

func (d Dict) Selected(chars int) string {
	return d.pick({
		ja: fmt.Sprintf(" (%d 文字選択)", chars),
		en: fmt.Sprintf(" (%d chars selected)", chars),
	})
}

func (d Dict) IndentSpaces(n int) string {
	return d.pick({
		ja: fmt.Sprintf("スペース: %d", n),
		en: fmt.Sprintf("Spaces: %d", n),
	})
}

func (d Dict) IndentTab() string {
	return d.pick({
		ja: "タブ",
		en: "Tab",
	})
}

func (d Dict) TermCopied(chars int) string {
	return d.pick({
		ja: fmt.Sprintf("ターミナルから %d 文字をコピーしました", chars),
		en: fmt.Sprintf("Copied %d characters from the terminal", chars),
	})
}

func (d Dict) TermCopyTooBig() string {
	return d.pick({
		ja: "ターミナルからのコピーが大きすぎるため、コピーしませんでした",
		en: "The copy from the terminal is too large, so it was not copied",
	})
}

func (d Dict) NotRegular(path string) string {
	return d.pick({
		ja: fmt.Sprintf("通常のファイルではありません: %s", path),
		en: fmt.Sprintf("Not a regular file: %s", path),
	})
}

func (d Dict) ImageTooLarge(width, height int) string {
	return d.pick({
		ja: fmt.Sprintf("画像が大きすぎて表示できません (%d x %d 画素)", width, height),
		en: fmt.Sprintf("The image is too large to show (%d x %d pixels)", width, height),
	})
}

func (d Dict) FileTooLarge(path string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルが大きすぎます (10MB 超): %s", path),
		en: fmt.Sprintf("File is too large (over 10MB): %s", path),
	})
}

func (d Dict) WindowTooSmall() string {
	return d.pick({
		ja: "ウィンドウが小さすぎます",
		en: "The window is too small",
	})
}

func (d Dict) TreeRefreshed() string {
	return d.pick({
		ja: "ファイルツリーを更新しました",
		en: "Refreshed the file tree",
	})
}

func (d Dict) BufferBinary() string {
	return d.pick({
		ja: "バイナリファイルは開けません",
		en: "Cannot open a binary file",
	})
}

func (d Dict) BufferNoMatch() string {
	return d.pick({
		ja: "一致する箇所がありません",
		en: "No matches",
	})
}

func (d Dict) BufferNoName() string {
	return d.pick({
		ja: "ファイル名がありません",
		en: "The file has no name",
	})
}

func (d Dict) NoLast() string {
	return d.pick({
		ja: "戻れる別のファイルがありません",
		en: "No other file to go back to",
	})
}

func (d Dict) ConfirmClose() string  { return d.pick(same("Discard and close")) }
func (d Dict) ConfirmDelete() string { return d.pick(same("Delete")) }
func (d Dict) ConfirmEdit() string   { return d.pick(same("Keep editing")) }
func (d Dict) ConfirmKeep() string   { return d.pick(same("Keep")) }
func (d Dict) ConfirmOpen() string   { return d.pick(same("Discard and open")) }
func (d Dict) ConfirmQuit() string   { return d.pick(same("Discard and quit")) }
func (d Dict) ConfirmStash() string  { return d.pick(same("Stash and switch")) }
func (d Dict) ConfirmStay() string   { return d.pick(same("Don't switch")) }

func (d Dict) FormatterStale() string {
	return d.pick({
		ja: "整形中にバッファが変わったため、整形結果を捨てました",
		en: "Discarded the formatting result because the buffer changed while formatting",
	})
}

func (d Dict) FormatterTimeout(command string, seconds int) string {
	return d.pick({
		ja: fmt.Sprintf("%s が %d 秒で終わりませんでした", command, seconds),
		en: fmt.Sprintf("%s did not finish in %d seconds", command, seconds),
	})
}

func (d Dict) ReadOnlyInTour() string {
	return d.pick({
		ja: "ツアー中は編集できません。q でツアーを終えると編集できます",
		en: "Files cannot be edited during a tour. q ends the tour",
	})
}

func (d Dict) ImageCantLoad() string {
	return d.pick({
		ja: "画像を読み込めません: ",
		en: "Cannot load the image: ",
	})
}

func (d Dict) OpenBadURL(url string) string {
	return d.pick({
		ja: fmt.Sprintf("http:// または https:// で始まる URL を 1 つだけ指定してください: %s", url),
		en: fmt.Sprintf("Specify exactly one URL starting with http:// or https://: %s", url),
	})
}

func (d Dict) OpenFailed(command, output string) string {
	return d.pick({
		ja: fmt.Sprintf("%s が失敗しました: %s", command, output),
		en: fmt.Sprintf("%s failed: %s", command, output),
	})
}

func (d Dict) OpenFailedErr(command string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("%s が失敗しました: %v", command, err),
		en: fmt.Sprintf("%s failed: %v", command, err),
	})
}

func (d Dict) OpenRemote() string {
	return d.pick({
		ja: "SSH 越しではブラウザを開きません（手元の画面に出ないため）",
		en: "Not opening a browser over SSH: it would not appear on your screen",
	})
}

func (d Dict) OpenNoOpener(commands string) string {
	return d.pick({
		ja: fmt.Sprintf("URL を開くコマンドが見つかりません（%s をインストールしてください）", commands),
		en: fmt.Sprintf("No command to open URLs was found (install %s)", commands),
	})
}

func (d Dict) OpenUnsupportedOS(os string) string {
	return d.pick({
		ja: fmt.Sprintf("この OS には対応していません: %s", os),
		en: fmt.Sprintf("This OS is not supported: %s", os),
	})
}

func (d Dict) ResizeHint() string {
	return d.pick(same("Resize: ←→↑↓ borders of the focused pane / < > preview / = defaults / Esc to finish"))
}

func (d Dict) TerminalBusy() string {
	return d.pick({
		ja: "ターミナルでプログラムが動いています。先に終了してください",
		en: "a program is running in the terminal; quit it first",
	})
}

func (d Dict) ThemeCurrent() string {
	return d.pick({
		ja: "現在のテーマ",
		en: "Current theme",
	})
}

func (d Dict) ThemeTitle() string { return d.pick(same("Theme")) }

func (d Dict) WatchChanged() string {
	return d.pick({
		ja: "ディスク上で変更されました（未保存の編集あり）: ",
		en: "Changed on disk (with unsaved edits): ",
	})
}

func (d Dict) WatchChangedHow() string {
	return d.pick({
		ja: " — Space b r でディスクの内容を読み込みます。保存すると上書きします",
		en: " — Space b r loads the disk contents. Saving overwrites them",
	})
}

func (d Dict) WatchReflected(path string) string {
	return d.pick({
		ja: fmt.Sprintf("外部の変更を反映しました: %s（Space g h で差分モード）", path),
		en: fmt.Sprintf("Reflected an external change: %s (Space g h for diff mode)", path),
	})
}
