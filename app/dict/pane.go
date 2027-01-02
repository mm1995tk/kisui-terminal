package dict

// This file has the strings about panes, and what `kisui open` shows in them.

import "fmt"

// HelpOpen is the line of "kisui open" in the list of commands of "kisui
// --help".
func (d Dict) HelpOpen() string {
	return d.pick({
		ja: "画像をこのペインに、動画・PDF・Web のページを別のペインに出す（kisui-terminal のペインの中で）",
		en: "Show an image in this pane, or a video, a PDF or a web page in another pane (in a pane of kisui-terminal)",
	})
}

// OpenUsage is how to write "kisui open": on stdout for "kisui open --help",
// and on stderr when its arguments are wrong.
func (d Dict) OpenUsage() string {
	return d.usage({
		cmd:  "open",
		args: {opt(same("--pane")), arg(same("file|url"))},
		note: {
			ja: "動画・画像・PDF か、http・https の URL。画像はこのペインに出す。--pane で別のペインに出す",
			en: "a video, an image, a PDF, or an http or https URL; an image shows in this pane, or in a pane of its own with --pane",
		},
	})
}

// OpenFailed is on stderr when "kisui open" could not show the file or the
// URL.
func (d Dict) OpenFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui open: %s", err),
		en: fmt.Sprintf("kisui open: %s", err),
	})
}

// AppUnknown is on stderr of "kisui app <name>" when this kisui has no app
// name. "kisui serve" starts that command, not a person; the window shows the
// sentence in the pane of the app.
func (d Dict) AppUnknown(name string) string {
	return d.pick({
		ja: fmt.Sprintf("この版の kisui には %s がありません", name),
		en: fmt.Sprintf("this version of kisui has no %s", name),
	})
}

// HelpPaneSplit is the line of "kisui pane split" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneSplit() string {
	return d.pick({
		ja: "このペインを右・下・左・上に分け、新しいペインでコマンドを動かす",
		en: "Split this pane to the right, down, left or up, and run a command in the new pane",
	})
}

// HelpPaneTitle is the line of "kisui pane title" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneTitle() string {
	return d.pick({
		ja: "このペインに名前を付ける",
		en: "Give this pane a name",
	})
}

// PaneSplitUsage is how to write "kisui pane split": on stdout for "kisui
// pane split --help", and on stderr when its arguments are wrong.
func (d Dict) PaneSplitUsage() string {
	return d.usage({
		cmd: "pane split",
		args: {
			direction,
			opt(value("--name", {ja: "名前", en: "name"})),
			opt({ja: "コマンド ...", en: "command ..."}),
		},
		note: none,
	})
}

// PaneSplitFailed is on stderr when "kisui pane split" was refused.
func (d Dict) PaneSplitFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane split: %s", err),
		en: fmt.Sprintf("kisui pane split: %s", err),
	})
}

// PaneSplitNotFound is on stderr when the command given to "kisui pane
// split" is not found.
func (d Dict) PaneSplitNotFound(command string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane split: コマンドが見つかりません: %s", command),
		en: fmt.Sprintf("kisui pane split: command not found: %s", command),
	})
}

// PaneTitleUsage is how to write "kisui pane title": on stdout for "kisui
// pane title --help", and on stderr when its arguments are wrong.
func (d Dict) PaneTitleUsage() string {
	return d.usage({
		cmd:  "pane title",
		args: {argName},
		note: {
			ja: "空の名前なら名前を外す。このマシンのほかのペインが使っている名前は断る",
			en: "an empty name takes the name away; a name that another pane of this machine has is refused",
		},
	})
}

// PaneTitleFailed is on stderr when "kisui pane title" was refused.
func (d Dict) PaneTitleFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane title: %s", err),
		en: fmt.Sprintf("kisui pane title: %s", err),
	})
}

// HelpPaneRead is the line of "kisui pane read" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneRead() string {
	return d.pick({
		ja: "このマシン（--machine なら、そのマシン）のペイン（名前か id で指す）の画面の字を出す",
		en: "Print the text on the screen of a pane of this machine, or of another one with --machine (by its name or id)",
	})
}

// PaneReadUsage is how to write "kisui pane read": on stdout for "kisui pane
// read --help", and on stderr when its arguments are wrong.
func (d Dict) PaneReadUsage() string {
	return d.usage({
		cmd:  "pane read",
		args: {optMachine, argPane, opt(value("--lines", {ja: "数", en: "n"}))},
		note: {
			ja: "--lines で、画面の上の scrollback もその行数だけ出す。5000 行まで",
			en: "--lines also prints n lines of the scrollback above the screen, up to 5000",
		},
	})
}

// PaneReadFailed is on stderr when "kisui pane read" was refused, or its
// answer could not be written.
func (d Dict) PaneReadFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane read: %s", err),
		en: fmt.Sprintf("kisui pane read: %s", err),
	})
}

// HelpPaneList is the line of "kisui pane list" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneList() string {
	return d.pick({
		ja: "このマシン（--machine なら、そのマシン）のペインを（どのワークスペース・タブのものも）一覧にする",
		en: "List the panes of this machine, or of another one with --machine (of every workspace and tab)",
	})
}

// PaneListUsage is how to write "kisui pane list": on stdout for "kisui pane
// list --help", and on stderr when its arguments are wrong.
func (d Dict) PaneListUsage() string {
	return d.usage({
		cmd:  "pane list",
		args: {optJSON, optMachine},
		note: {
			ja: "--machine で、そのマシンのペイン。マシンは [[gui.machines]] の名前。local は GUI の動く手元の PC",
			en: "--machine: the panes of that machine, a name of [[gui.machines]]; local is the PC the window runs on",
		},
	})
}

// PaneListFailed is on stderr when "kisui pane list" was refused, or its
// answer could not be written.
func (d Dict) PaneListFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane list: %s", err),
		en: fmt.Sprintf("kisui pane list: %s", err),
	})
}

// PaneListHeader is the heading row of the table that "kisui pane list"
// writes to stdout, without the first column (the mark of the Pane it runs
// in).
func (d Dict) PaneListHeader() []string {
	return d.columns(
		same("ID"),
		{ja: "名前", en: "NAME"},
		{ja: "種類", en: "KIND"},
		{ja: "ワークスペース", en: "WORKSPACE"},
		{ja: "タブ", en: "TAB"},
		same("CWD"),
		{ja: "タイトル", en: "TITLE"},
		{ja: "備考", en: "NOTE"},
	)
}

// PaneListEnded is in the column NOTE of the table of "kisui pane list", for
// a Pane whose program has ended.
func (d Dict) PaneListEnded() string {
	return d.pick({
		ja: "終了",
		en: "ended",
	})
}

// HelpPaneSend is the line of "kisui pane send" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneSend() string {
	return d.pick({
		ja: "このマシン（--machine なら、そのマシン）のペイン（名前か id で指す）に文字を打ち、Enter を押す",
		en: "Type text in a pane of this machine, or of another one with --machine (by its name or id) and press Enter",
	})
}

// HelpPaneKeys is the line of "kisui pane keys" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneKeys() string {
	return d.pick({
		ja: "このマシン（--machine なら、そのマシン）のペイン（名前か id で指す）でキー（esc・ctrl+c・up など）を押す",
		en: "Press keys (esc, ctrl+c, up, ...) in a pane of this machine, or of another one with --machine (by its name or id)",
	})
}

// HelpPaneClose is the line of "kisui pane close" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneClose() string {
	return d.pick({
		ja: "このマシン（--machine なら、そのマシン）のペイン（名前か id で指す）を閉じる",
		en: "Close a pane of this machine, or of another one with --machine (by its name or id)",
	})
}

// PaneSendUsage is how to write "kisui pane send": on stdout for "kisui pane
// send --help", and on stderr when its arguments are wrong.
func (d Dict) PaneSendUsage() string {
	return d.usage({
		cmd:  "pane send",
		args: {optMachine, argPane, arg({ja: "文字", en: "text"})},
		note: {
			ja: "ペインに文字を打ち、Enter を押す。フォーカスは移らない",
			en: "types the text in the pane and presses Enter; the focus does not move",
		},
	})
}

// PaneSendFailed is on stderr when "kisui pane send" was refused.
func (d Dict) PaneSendFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane send: %s", err),
		en: fmt.Sprintf("kisui pane send: %s", err),
	})
}

// PaneKeysUsage is how to write "kisui pane keys": on stdout for "kisui pane
// keys --help", and on stderr when its arguments are wrong.
func (d Dict) PaneKeysUsage() string {
	return d.usage({
		cmd:  "pane keys",
		args: {optMachine, argPane, repeated(arg({ja: "キー", en: "key"}))},
		note: {
			ja: "キー: enter, tab, shift+tab, esc, backspace, delete, insert, space, up, down, left, right, home, end, pageup, pagedown, f1-f12, ctrl+a-ctrl+z, ctrl+space, ctrl+\\, ctrl+]",
			en: "keys: enter, tab, shift+tab, esc, backspace, delete, insert, space, up, down, left, right, home, end, pageup, pagedown, f1-f12, ctrl+a-ctrl+z, ctrl+space, ctrl+\\, ctrl+]",
		},
	})
}

// PaneKeysFailed is on stderr when "kisui pane keys" was refused.
func (d Dict) PaneKeysFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane keys: %s", err),
		en: fmt.Sprintf("kisui pane keys: %s", err),
	})
}

// PaneCloseUsage is how to write "kisui pane close": on stdout for "kisui
// pane close --help", and on stderr when its arguments are wrong.
func (d Dict) PaneCloseUsage() string {
	return d.usage({
		cmd:  "pane close",
		args: {optMachine, argPane},
		note: {
			ja: "タブの最後のペインを閉じると、タブも閉じる",
			en: "closing the last pane of a tab closes the tab",
		},
	})
}

// PaneCloseFailed is on stderr when "kisui pane close" was refused.
func (d Dict) PaneCloseFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane close: %s", err),
		en: fmt.Sprintf("kisui pane close: %s", err),
	})
}

// HelpPaneFocus is the line of "kisui pane focus" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneFocus() string {
	return d.pick({
		ja: "Window の Pane（名前か id で指す）の Tab を表示して、キーをその Pane に向ける",
		en: "Show the tab of a pane of the window and turn the keys to it (by its name or id)",
	})
}

// PaneFocusUsage is how to write "kisui pane focus": on stdout for "kisui
// pane focus --help", and on stderr when its arguments are wrong.
func (d Dict) PaneFocusUsage() string {
	return d.usage({
		cmd:  "pane focus",
		args: {optMachine, argPane},
		note: {
			ja: "Window は、その Pane の Tab を表示して、キーをその Pane に向ける",
			en: "the window shows the tab of the pane and turns the keys to the pane",
		},
	})
}

// HelpPaneSwap is the line of "kisui pane swap" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneSwap() string {
	return d.pick({
		ja: "Pane（名前か id で指す）を、ある向きの隣の Pane と入れ替える（キーは、今ある Pane に残る）",
		en: "Swap a pane with its neighbor in a direction (by its name or id; the keys stay in the pane they were in)",
	})
}

// PaneSwapUsage is how to write "kisui pane swap": on stdout for "kisui pane
// swap --help", and on stderr when its arguments are wrong.
func (d Dict) PaneSwapUsage() string {
	return d.usage({
		cmd:  "pane swap",
		args: {optMachine, argPane, direction},
		note: {
			ja: "その Pane と、その向きの隣の Pane の場所を入れ替える",
			en: "the pane and its neighbor in that direction change places",
		},
	})
}

// PaneSwapEdge is on stderr when "kisui pane swap" moved nothing, because
// the Pane has no neighbor in that direction.
func (d Dict) PaneSwapEdge() string {
	return d.pick({
		ja: "kisui pane swap: その向きに隣の Pane が無いので、動かしませんでした",
		en: "kisui pane swap: the pane has no neighbor in that direction, so nothing moved",
	})
}

// HelpPaneZoom is the line of "kisui pane zoom" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneZoom() string {
	return d.pick({
		ja: "Pane（名前か id で指す）の Tab で、フォーカスしている Pane だけを表示する。もう一度で、全部の Pane を戻す",
		en: "Show only the focused pane of the tab of a pane, or show all its panes again (by its name or id)",
	})
}

// PaneZoomUsage is how to write "kisui pane zoom": on stdout for "kisui pane
// zoom --help", and on stderr when its arguments are wrong.
func (d Dict) PaneZoomUsage() string {
	return d.usage({
		cmd:  "pane zoom",
		args: {optMachine, argPane},
		note: {
			ja: "切り替え。その Pane の Tab で、フォーカスしている Pane だけを表示するか、全部の Pane を表示に戻す",
			en: "toggles: shows only the focused pane of the tab of the pane, or shows all its panes again",
		},
	})
}

// HelpPaneResize is the line of "kisui pane resize" in the list of commands
// of "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneResize() string {
	return d.pick({
		ja: "Pane（名前か id で指す）の境界を、ある向きへ、リサイズモードの何回分か動かす",
		en: "Move the border of a pane in a direction by some steps of the resize mode (by its name or id)",
	})
}

// PaneResizeUsage is how to write "kisui pane resize": on stdout for "kisui
// pane resize --help", and on stderr when its arguments are wrong.
func (d Dict) PaneResizeUsage() string {
	return d.usage({
		cmd:  "pane resize",
		args: {optMachine, argPane, direction, arg(same("n"))},
		note: {
			ja: "その向きに面した、その Pane の境界を、その向きへ n 回分動かす。1 回分は、リサイズモードのキー 1 回で、分割の 2 パーセント。n は 1 から 50。その向きに境界が無い Pane は、反対側の境界をその向きへ動かす",
			en: "moves the Pane border that faces that direction n steps that way, a step being one key of the resize mode, 2 percent of the split; n is 1 to 50; a pane with no border that way moves its opposite border that way instead",
		},
	})
}

// PaneResizeEdge is on stderr when "kisui pane resize" moved nothing,
// because the border cannot move that way.
func (d Dict) PaneResizeEdge() string {
	return d.pick({
		ja: "kisui pane resize: 境界はその向きに動かせない（Pane がもう最小の大きさか、その向きの分割が Tab に無い）ので、動かしませんでした",
		en: "kisui pane resize: the border cannot move that way (the panes are already as small as they can be, or the tab has no split in that direction), so nothing moved",
	})
}

// HelpPaneOpen is the line of "kisui pane open" in the list of commands of
// "kisui --help" and "kisui pane --help".
func (d Dict) HelpPaneOpen() string {
	return d.pick({
		ja: "ウィンドウのワークスペース（名前で指す）にターミナルのタブを足し、そこでコマンドを動かす",
		en: "Add a terminal tab to a workspace of the window (by its name), and run a command there",
	})
}

// PaneOpenUsage is how to write "kisui pane open": on stdout for "kisui pane
// open --help", and on stderr when its arguments are wrong.
func (d Dict) PaneOpenUsage() string {
	return d.usage({
		cmd: "pane open",
		args: {
			value("--workspace", {ja: "ワークスペース", en: "workspace"}),
			opt(same("--new")),
			value("--name", {ja: "名前", en: "name"}),
			opt(value("--cwd", {ja: "フォルダ", en: "folder"})),
			optMachine,
			opt(same("--"), {ja: "コマンド ...", en: "command ..."}),
		},
		note: {
			ja: "ワークスペースの最後にターミナルのタブを足し、コマンドか、無ければシェルを動かす。<ワークスペース> は、ワークスペースの名前か、kisui pane list に出る id。--new なら、その名前のワークスペースを新しく作る。タブのペインに名前を付ける。フォーカスは移らない。--machine なら、そのマシンのターミナルのタブで、フォルダとコマンドはそのマシンの絶対パスで書く",
			en: "adds a terminal tab at the end of the workspace and runs the command, or a shell, in it; <workspace> is the name of the workspace or its id, the one kisui pane list prints; --new makes a new workspace of that name; the pane of the tab gets the name; the focus does not move; with --machine, the tab is a terminal of that machine, and the folder and the command are absolute paths there",
		},
	})
}

// PaneOpenFailed is on stderr when "kisui pane open" was refused.
func (d Dict) PaneOpenFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane open: %s", err),
		en: fmt.Sprintf("kisui pane open: %s", err),
	})
}

// PaneOpenNotFound is on stderr when the command given to "kisui pane open"
// is not found on this machine.
func (d Dict) PaneOpenNotFound(command string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane open: コマンドが見つかりません: %s", command),
		en: fmt.Sprintf("kisui pane open: command not found: %s", command),
	})
}

// PaneOpenCwdAbs is on stderr when "kisui pane open --machine" is given a
// --cwd that is not an absolute path.
func (d Dict) PaneOpenCwdAbs(folder string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane open: --machine では、フォルダをそのマシンの絶対パスで書いてください: %s", folder),
		en: fmt.Sprintf("kisui pane open: with --machine, write the folder as an absolute path on that machine: %s", folder),
	})
}

// PaneOpenCmdAbs is on stderr when "kisui pane open --machine" is given a
// command that is not an absolute path.
func (d Dict) PaneOpenCmdAbs(command string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui pane open: --machine では、コマンドをそのマシンの絶対パスで書いてください（または、シェルを開いて kisui pane send でコマンドを始める）: %s", command),
		en: fmt.Sprintf("kisui pane open: with --machine, write the command as an absolute path on that machine (or open a shell and start the command with kisui pane send): %s", command),
	})
}

// PaneOutside is on stderr when a command that needs the Window or "kisui
// serve" (such as "kisui pane list" or "kisui open") runs outside a Pane of
// kisui-terminal.
func (d Dict) PaneOutside() string {
	return d.pick({
		ja: "このコマンドは kisui-terminal のペインの中でだけ使えます。このシェルはペインの中ではありません。",
		en: "This command works only in a pane of kisui-terminal. This shell is not in one.",
	})
}

// PaneNoServe is on stderr when a command that runs in a Pane cannot reach
// "kisui serve". err is why.
func (d Dict) PaneNoServe(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui-terminal（kisui serve）が動いていません: %s", err),
		en: fmt.Sprintf("kisui-terminal (kisui serve) is not running: %s", err),
	})
}
