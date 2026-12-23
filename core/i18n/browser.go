package i18n

// This file has the strings about browser tabs.

// HelpBrowserNew is the line of "kisui browser new" in the list of commands
// of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserNew() string {
	return d.pick({
		ja: "この Pane の Workspace に Browser tab を足し（新しいタブのページか URL で）、その id を出す",
		en: "Add a browser tab to the workspace of this pane (at the new tab page, or at a URL) and print its id",
	})
}

// BrowserNewUsage is how to write "kisui browser new": on stdout for "kisui
// browser new --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserNewUsage() string {
	return d.pick({
		ja: "usage: kisui browser new [--private] [<url>]（この Pane の Workspace に Browser tab を足し、その id を出す。--private ならシークレットのタブ。http か https の URL があればそのページを開き、無ければ新しいタブのページを出す。Window がそのタブを表示する。内蔵ブラウザが有効なときだけ）",
		en: "usage: kisui browser new [--private] [<url>]  (adds a browser tab to the workspace of this pane and prints its id; --private makes a private tab; with an http or https URL the tab opens that page, without one it shows the new tab page; the window shows the tab; the built-in browser must be on)",
	})
}

// HelpBrowserURL is the line of "kisui browser url" in the list of commands
// of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserURL() string {
	return d.pick({
		ja: "Browser tab（id か名前で指す）で URL を開く",
		en: "Open a URL in a browser tab (by its id or name)",
	})
}

// BrowserURLUsage is how to write "kisui browser url": on stdout for "kisui
// browser url --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserURLUsage() string {
	return d.pick({
		ja: "usage: kisui browser url <tab> <url>（Tab で http か https の URL を開く。<tab> は、kisui tab list に出る Tab の id か名前）",
		en: "usage: kisui browser url <tab> <url>  (opens the http or https URL in the tab; <tab> is the id of the tab, the one kisui tab list prints, or its name)",
	})
}

// HelpBrowserBack is the line of "kisui browser back" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserBack() string {
	return d.pick({
		ja: "Browser tab で戻る",
		en: "Go back in a browser tab",
	})
}

// BrowserBackUsage is how to write "kisui browser back": on stdout for
// "kisui browser back --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserBackUsage() string {
	return d.pick({
		ja: "usage: kisui browser back <tab>（戻る先が無ければ断る）",
		en: "usage: kisui browser back <tab>  (refused when there is nothing to go back to)",
	})
}

// HelpBrowserForward is the line of "kisui browser forward" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserForward() string {
	return d.pick({
		ja: "Browser tab で進む",
		en: "Go forward in a browser tab",
	})
}

// BrowserForwardUsage is how to write "kisui browser forward": on stdout for
// "kisui browser forward --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) BrowserForwardUsage() string {
	return d.pick({
		ja: "usage: kisui browser forward <tab>（進む先が無ければ断る）",
		en: "usage: kisui browser forward <tab>  (refused when there is nothing to go forward to)",
	})
}

// HelpBrowserReload is the line of "kisui browser reload" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserReload() string {
	return d.pick({
		ja: "Browser tab のページを読み込み直す",
		en: "Reload the page of a browser tab",
	})
}

// BrowserReloadUsage is how to write "kisui browser reload": on stdout for
// "kisui browser reload --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserReloadUsage() string {
	return d.pick({
		ja: "usage: kisui browser reload <tab>",
		en: "usage: kisui browser reload <tab>",
	})
}

// HelpBrowserStop is the line of "kisui browser stop" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserStop() string {
	return d.pick({
		ja: "Browser tab のページの読み込みを止める",
		en: "Stop loading the page of a browser tab",
	})
}

// BrowserStopUsage is how to write "kisui browser stop": on stdout for
// "kisui browser stop --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserStopUsage() string {
	return d.pick({
		ja: "usage: kisui browser stop <tab>（読み込み中でなければ断る）",
		en: "usage: kisui browser stop <tab>  (refused when the page is not loading)",
	})
}

// HelpBrowserClose is the line of "kisui browser close" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserClose() string {
	return d.pick({
		ja: "Browser tab を閉じる（kisui tab close と同じ）",
		en: "Close a browser tab (like kisui tab close)",
	})
}

// BrowserCloseUsage is how to write "kisui browser close": on stdout for
// "kisui browser close --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserCloseUsage() string {
	return d.pick({
		ja: "usage: kisui browser close <tab>",
		en: "usage: kisui browser close <tab>",
	})
}

// HelpBrowserRename is the line of "kisui browser rename" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserRename() string {
	return d.pick({
		ja: "Browser tab に名前を付ける（kisui tab rename と同じ）",
		en: "Give a browser tab a name (like kisui tab rename)",
	})
}

// BrowserRenameUsage is how to write "kisui browser rename": on stdout for
// "kisui browser rename --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserRenameUsage() string {
	return d.pick({
		ja: "usage: kisui browser rename <tab> <名前>（空の名前 \"\" で、ページの題に戻す。- で始まる名前は、前に -- を書く）",
		en: "usage: kisui browser rename <tab> <name>  (an empty name, \"\", gives back the title of the page; write -- before a name that starts with -)",
	})
}

// HelpBrowserExternal is the line of "kisui browser external" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserExternal() string {
	return d.pick({
		ja: "Browser tab のページを、人の既定のブラウザで開く",
		en: "Open the page of a browser tab in the default browser of the user",
	})
}

// BrowserExternalUsage is how to write "kisui browser external": on stdout
// for "kisui browser external --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) BrowserExternalUsage() string {
	return d.pick({
		ja: "usage: kisui browser external <tab>（ページの URL を、Window が動いている PC の既定のブラウザで開く）",
		en: "usage: kisui browser external <tab>  (opens the URL of the page in the default browser of the computer the window runs on)",
	})
}

// HelpBrowserCopyURL is the line of "kisui browser copy-url" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserCopyURL() string {
	return d.pick({
		ja: "Browser tab のページの URL を出す",
		en: "Print the URL of the page of a browser tab",
	})
}

// BrowserCopyURLUsage is how to write "kisui browser copy-url": on stdout
// for "kisui browser copy-url --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) BrowserCopyURLUsage() string {
	return d.pick({
		ja: "usage: kisui browser copy-url <tab>（URL を出す。クリップボードには書かない）",
		en: "usage: kisui browser copy-url <tab>  (prints the URL; it does not write the clipboard)",
	})
}

// HelpBrowserBookmarkAdd is the line of "kisui browser bookmark add" in the
// list of commands of "kisui --help", "kisui browser --help" and "kisui
// browser bookmark --help".
func (d Dictionary) HelpBrowserBookmarkAdd() string {
	return d.pick({
		ja: "Browser tab のページをブックマークに足す",
		en: "Add the page of a browser tab to the bookmarks",
	})
}

// BrowserBookmarkAddUsage is how to write "kisui browser bookmark add": on
// stdout for "kisui browser bookmark add --help", and on stderr when its
// arguments are wrong.
func (d Dictionary) BrowserBookmarkAddUsage() string {
	return d.pick({
		ja: "usage: kisui browser bookmark add <tab>",
		en: "usage: kisui browser bookmark add <tab>",
	})
}

// HelpBrowserBookmarkList is the line of "kisui browser bookmark list" in
// the list of commands of "kisui --help", "kisui browser --help" and "kisui
// browser bookmark --help".
func (d Dictionary) HelpBrowserBookmarkList() string {
	return d.pick({
		ja: "内蔵ブラウザのブックマークを一覧にする",
		en: "List the bookmarks of the built-in browser",
	})
}

// BrowserBookmarkListUsage is how to write "kisui browser bookmark list": on
// stdout for "kisui browser bookmark list --help", and on stderr when its
// arguments are wrong.
func (d Dictionary) BrowserBookmarkListUsage() string {
	return d.pick({
		ja: "usage: kisui browser bookmark list [--json]（内蔵ブラウザのブックマークを、新しい順に出す。Firefox のブックマークは出さない）",
		en: "usage: kisui browser bookmark list [--json]  (the bookmarks of the built-in browser, newest first; the bookmarks of Firefox are not listed)",
	})
}

// BrowserBookmarkListHeader is the heading row of the table that "kisui
// browser bookmark list" writes to stdout.
func (d Dictionary) BrowserBookmarkListHeader() []string {
	return d.columns(
		same("URL"),
		{ja: "題", en: "TITLE"},
	)
}

// HelpBrowserFind is the line of "kisui browser find" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserFind() string {
	return d.pick({
		ja: "Browser tab のページの中で字を探す",
		en: "Find text in the page of a browser tab",
	})
}

// BrowserFindUsage is how to write "kisui browser find": on stdout for
// "kisui browser find --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserFindUsage() string {
	return d.pick({
		ja: "usage: kisui browser find <tab> <字>（ページの中の最初に見つかった所を選択し、found か not found を出す。- で始まる字は、前に -- を書く）",
		en: "usage: kisui browser find <tab> <text>  (selects the first match in the page and prints found or not found; write -- before a text that starts with -)",
	})
}

// BrowserFindFound is what "kisui browser find" writes to stdout when the
// text is in the page.
func (d Dictionary) BrowserFindFound() string {
	return d.pick({
		ja: "found",
		en: "found",
	})
}

// BrowserFindNotFound is what "kisui browser find" writes to stdout when the
// text is not in the page.
func (d Dictionary) BrowserFindNotFound() string {
	return d.pick({
		ja: "not found",
		en: "not found",
	})
}

// HelpBrowserDevtools is the line of "kisui browser devtools" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserDevtools() string {
	return d.pick({
		ja: "Browser tab の DevTools を、人が続きを行えるように開く",
		en: "Open DevTools of a browser tab, for the user to continue",
	})
}

// BrowserDevtoolsUsage is how to write "kisui browser devtools": on stdout
// for "kisui browser devtools --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) BrowserDevtoolsUsage() string {
	return d.pick({
		ja: "usage: kisui browser devtools <tab>（ページの DevTools の画面を開く。続きは人が行う）",
		en: "usage: kisui browser devtools <tab>  (opens the DevTools window of the page; the user works in it)",
	})
}

// HelpBrowserLogin is the line of "kisui browser login" in the list of
// commands of "kisui --help" and "kisui browser --help".
func (d Dictionary) HelpBrowserLogin() string {
	return d.pick({
		ja: "Browser tab のサイトを、人がログインできるように外のブラウザで開く",
		en: "Open the site of a browser tab in the external browser for the user to log in",
	})
}

// BrowserLoginUsage is how to write "kisui browser login": on stdout for
// "kisui browser login --help", and on stderr when its arguments are wrong.
func (d Dictionary) BrowserLoginUsage() string {
	return d.pick({
		ja: "usage: kisui browser login <tab>（Browser tab の Dialog の s と同じに、ページを人の外のブラウザで開き、そこでのログインを待つ。passkey_sites にあるサイトだけで、シークレットのタブでは使えない。ログインは人が行う）",
		en: "usage: kisui browser login <tab>  (opens the page in the external browser of the user and waits for the login there, as s of the dialog of a browser tab does; only for a site in passkey_sites, and not in a private tab; the user logs in)",
	})
}
