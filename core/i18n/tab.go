package i18n

// This file has the strings about tabs.

// HelpTabList is the line of "kisui tab list" in the list of commands of
// "kisui --help" and "kisui tab --help".
func (d Dictionary) HelpTabList() string {
	return d.pick({
		ja: "この Pane から届く、Window の Tab を（どの Workspace のものも）一覧にする",
		en: "List the tabs of the window that this pane may reach (of every workspace)",
	})
}

// TabListUsage is how to write "kisui tab list": on stdout for "kisui tab
// list --help", and on stderr when its arguments are wrong.
func (d Dictionary) TabListUsage() string {
	return d.pick({
		ja: "usage: kisui tab list [--json] [--workspace <名前|id>]（Window の Terminal tab・Browser tab・Database tab。どの Workspace のものも出す。--workspace なら、その Workspace のものだけ。リモートの Machine の Pane からは、その Machine から届く Tab だけ）",
		en: "usage: kisui tab list [--json] [--workspace <name|id>]  (the terminal, browser and database tabs of the window, of every workspace, or of that one; from a pane of a remote machine, only the tabs that machine may reach)",
	})
}

// TabListHeader is the heading row of the table that "kisui tab list" writes
// to stdout, without the first column (the mark of the Tab it runs in).
func (d Dictionary) TabListHeader() []string {
	return d.columns(
		same("ID"),
		{ja: "名前", en: "NAME"},
		{ja: "種類", en: "KIND"},
		same("WORKSPACE"),
		same("MACHINE"),
		{ja: "備考", en: "NOTE"},
	)
}

// TabListShown is in the column NOTE of the table of "kisui tab list", for
// the Tab that its Workspace shows.
func (d Dictionary) TabListShown() string {
	return d.pick({
		ja: "表示中",
		en: "shown",
	})
}

// HelpTabRename is the line of "kisui tab rename" in the list of commands of
// "kisui --help" and "kisui tab --help".
func (d Dictionary) HelpTabRename() string {
	return d.pick({
		ja: "Window の Tab（id か名前で指す）に名前を付ける（空の名前で、自動の名前に戻す）",
		en: "Give a tab of the window a name (by its id or name; an empty name gives back the automatic one)",
	})
}

// TabRenameUsage is how to write "kisui tab rename": on stdout for "kisui
// tab rename --help", and on stderr when its arguments are wrong.
func (d Dictionary) TabRenameUsage() string {
	return d.pick({
		ja: "usage: kisui tab rename <tab> <名前>（<tab> は、kisui tab list に出る Tab の id か、Tab の名前。空の名前 \"\" で、自動の名前に戻す。- で始まる名前は、前に -- を書く）",
		en: "usage: kisui tab rename <tab> <name>  (<tab> is the id of the tab, the one kisui tab list prints, or its name; an empty name, \"\", gives back the automatic name; write -- before a name that starts with -)",
	})
}

// HelpTabClose is the line of "kisui tab close" in the list of commands of
// "kisui --help" and "kisui tab --help".
func (d Dictionary) HelpTabClose() string {
	return d.pick({
		ja: "Window の Tab（id か名前で指す）を閉じる",
		en: "Close a tab of the window (by its id or name)",
	})
}

// TabCloseUsage is how to write "kisui tab close": on stdout for "kisui tab
// close --help", and on stderr when its arguments are wrong.
func (d Dictionary) TabCloseUsage() string {
	return d.pick({
		ja: "usage: kisui tab close [--force] <tab>（プログラムが動いている Terminal tab は断る。--force で、プログラムを終わらせて閉じる）",
		en: "usage: kisui tab close [--force] <tab>  (a terminal tab with a running program is refused; --force ends the program and closes it)",
	})
}

// HelpTabMove is the line of "kisui tab move" in the list of commands of
// "kisui --help" and "kisui tab --help".
func (d Dictionary) HelpTabMove() string {
	return d.pick({
		ja: "Window の Tab を、Workspace の中で上下に動かす。または別の Workspace へ移す",
		en: "Move a tab of the window up or down in its workspace, or to another workspace",
	})
}

// TabMoveUsage is how to write "kisui tab move": on stdout for "kisui tab
// move --help", and on stderr when its arguments are wrong.
func (d Dictionary) TabMoveUsage() string {
	return d.pick({
		ja: "usage: kisui tab move <tab> --up|--down  または  kisui tab move <tab> --workspace <名前|id>（--up・--down は、Workspace の中で 1 つ動かす。--workspace は、その Workspace の最後へ移し、Window はそこへ移ってその Tab を表示する）",
		en: "usage: kisui tab move <tab> --up|--down  or  kisui tab move <tab> --workspace <name|id>  (--up and --down move the tab one place in its workspace; --workspace moves it to the end of that workspace, and the window goes there and shows it)",
	})
}

// TabMoveEdge is on stderr when "kisui tab move --up" or "--down" moved
// nothing, because the Tab is already at that end of its Workspace.
func (d Dictionary) TabMoveEdge() string {
	return d.pick({
		ja: "kisui tab move: Tab はもう Workspace のその端にあるので、動かしませんでした",
		en: "kisui tab move: the tab is already at that end of its workspace, so nothing moved",
	})
}

// HelpTabShow is the line of "kisui tab show" in the list of commands of
// "kisui --help" and "kisui tab --help".
func (d Dictionary) HelpTabShow() string {
	return d.pick({
		ja: "Window の Tab（id か名前で指す）を表示する",
		en: "Show a tab of the window (by its id or name)",
	})
}

// TabShowUsage is how to write "kisui tab show": on stdout for "kisui tab
// show --help", and on stderr when its arguments are wrong.
func (d Dictionary) TabShowUsage() string {
	return d.pick({
		ja: "usage: kisui tab show <tab>（Window は、その Tab の Workspace へ移り、その Tab を表示して、キーをその Tab に向ける）",
		en: "usage: kisui tab show <tab>  (the window goes to the workspace of the tab, shows the tab and turns the keys to it)",
	})
}
