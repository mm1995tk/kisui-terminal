package i18n

// This file has the strings about the parts of the window outside its tabs (mascot, notices, sidebar, scale).

func (d Dictionary) HelpSidebarToggle() string {
	return d.pick({
		ja: "ウィンドウの Sidebar を出す・隠す",
		en: "Show or hide the sidebar of the window",
	})
}

func (d Dictionary) SidebarToggleUsage() string {
	return d.pick({
		ja: "usage: kisui sidebar toggle（隠れていれば出し、出ていれば隠す）",
		en: "usage: kisui sidebar toggle  (shows the sidebar when it is hidden, and hides it when it is shown)",
	})
}

func (d Dictionary) HelpScale() string {
	return d.pick({
		ja: "ウィンドウの表示を大きく・小さく・元の大きさにする（Browser tab を出している間は、そのページ）",
		en: "Make the display of the window larger, smaller, or the original size (the page while a browser tab is shown)",
	})
}

func (d Dictionary) ScaleUsage() string {
	return d.pick({
		ja: "usage: kisui scale in|out|reset（in は大きく、out は小さく、reset は元の大きさ。Browser tab を出している間は、そのページの大きさ）",
		en: "usage: kisui scale in|out|reset  (in: larger, out: smaller, reset: the original size; while a browser tab is shown, the size of its page)",
	})
}

func (d Dictionary) HelpNoticeUpdate() string {
	return d.pick({
		ja: "Notice が知らせている新しい版に更新し、kisui-terminal を起動し直す",
		en: "Update to the new version that a notice offers, and restart kisui-terminal",
	})
}

func (d Dictionary) NoticeUpdateUsage() string {
	return d.pick({
		ja: "usage: kisui notice update（新しい版の Notice が出ている間だけ）",
		en: "usage: kisui notice update  (only while a notice offers a new version)",
	})
}

func (d Dictionary) HelpNoticeDismiss() string {
	return d.pick({
		ja: "ウィンドウのいちばん新しい Notice を閉じる",
		en: "Dismiss the newest notice of the window",
	})
}

func (d Dictionary) NoticeDismissUsage() string {
	return d.pick({
		ja: "usage: kisui notice dismiss",
		en: "usage: kisui notice dismiss",
	})
}

func (d Dictionary) HelpNoticeFocusNotified() string {
	return d.pick({
		ja: "最後に通知を出した Pane へ移る",
		en: "Go to the pane that showed the last notification",
	})
}

func (d Dictionary) NoticeFocusNotifiedUsage() string {
	return d.pick({
		ja: "usage: kisui notice focus-notified",
		en: "usage: kisui notice focus-notified",
	})
}

func (d Dictionary) HelpNoticeOpenDownload() string {
	return d.pick({
		ja: "内蔵ブラウザが最後にダウンロードしたファイルを、名前が <name> のときだけ開く",
		en: "Open the file the built-in browser downloaded last, when its name is <name>",
	})
}

func (d Dictionary) NoticeOpenDownloadUsage() string {
	return d.pick({
		ja: "usage: kisui notice open-download <name>（<name> は Notice に出ているファイルの名前。最後のダウンロードの名前が違えば開かない。ページはどんなファイルでも最後のダウンロードにできるため。開いたファイルの名前を出す）",
		en: "usage: kisui notice open-download <name>  (<name> is the name of the file in the notice; when the last download has another name, nothing is opened, because a page can make any file the last download; prints the name of the file it opened)",
	})
}

func (d Dictionary) HelpNoticeRevealDownload() string {
	return d.pick({
		ja: "内蔵ブラウザが最後にダウンロードしたファイルのフォルダを出す",
		en: "Show the folder of the file the built-in browser downloaded last",
	})
}

func (d Dictionary) NoticeRevealDownloadUsage() string {
	return d.pick({
		ja: "usage: kisui notice reveal-download",
		en: "usage: kisui notice reveal-download",
	})
}

func (d Dictionary) HelpMascotList() string {
	return d.pick({
		ja: "選べるキャラクターの一覧を出す（* が使っているもの）",
		en: "List the characters that can be chosen (* is the one in use)",
	})
}

func (d Dictionary) MascotListUsage() string {
	return d.pick({
		ja: "usage: kisui mascot list [--json]",
		en: "usage: kisui mascot list [--json]",
	})
}

func (d Dictionary) HelpMascotSelect() string {
	return d.pick({
		ja: "キャラクターを名前で選んで使う（名前は kisui mascot list に出る）",
		en: "Use a character, by its name (as kisui mascot list prints it)",
	})
}

func (d Dictionary) MascotSelectUsage() string {
	return d.pick({
		ja: "usage: kisui mascot select <name>（キーと同じく config.local.toml に書いて読み込む。Dialog は開かない）",
		en: "usage: kisui mascot select <name>  (writes it to config.local.toml and reads it, as the key does; no dialog opens)",
	})
}

func (d Dictionary) HelpMascotReload() string {
	return d.pick({
		ja: "使っているキャラクターを読み直す",
		en: "Read the character in use again",
	})
}

func (d Dictionary) MascotReloadUsage() string {
	return d.pick({
		ja: "usage: kisui mascot reload",
		en: "usage: kisui mascot reload",
	})
}
