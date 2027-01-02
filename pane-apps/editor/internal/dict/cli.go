package dict

// This file has the strings about the shj command: its arguments, its help and its subcommands.

import "fmt"

func (d Dict) ShjAppLost() string {
	return d.pick({
		ja: "エディタを閉じる前に、kisui-terminal との接続が切れました",
		en: "Lost the connection to kisui-terminal before the editor was closed",
	})
}

func (d Dict) ShjArgUnknown(arg string) string {
	return d.pick({
		ja: fmt.Sprintf("不明なオプション %s です。\"-\" で始まるファイル名は \"--\" の後ろに書いてください（shj -- <ファイル>）。", arg),
		en: fmt.Sprintf("Unknown option %s. Put a file name that begins with \"-\" after \"--\" (shj -- <file>).", arg),
	})
}

func (d Dict) ShjArgPreviewFile() string {
	return d.pick({
		ja: "--preview にはファイルが必要です: shj --preview <ファイル>",
		en: "--preview needs a file: shj --preview <file>",
	})
}

func (d Dict) ShjArgPreviewDir(path string) string {
	return d.pick({
		ja: fmt.Sprintf("--preview が開くのはファイルです（ディレクトリは開けません）: %s", path),
		en: fmt.Sprintf("--preview opens a file, not a directory: %s", path),
	})
}

func (d Dict) ControlAmbiguous(env string, n int) string {
	return d.pick({
		ja: fmt.Sprintf("%s が設定されておらず、shijimi が %d つ起動しています。使う方のソケットを %s に設定してください", env, n, env),
		en: fmt.Sprintf("%s is not set and %d shijimi are running. Set %s to the socket of the one to use", env, n, env),
	})
}

func (d Dict) ControlBadRequest() string {
	return d.pick({
		ja: "リクエストを解釈できません: ",
		en: "Cannot parse the request: ",
	})
}

func (d Dict) ControlCantOpen() string {
	return d.pick({
		ja: "開けませんでした: ",
		en: "Could not open: ",
	})
}

func (d Dict) ControlConnect(socket string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("shijimi に接続できません (%s): %s", socket, err),
		en: fmt.Sprintf("Cannot connect to shijimi (%s): %s", socket, err),
	})
}

func (d Dict) ControlEmptyCmd() string {
	return d.pick({
		ja: "コマンドが空です",
		en: "The command is empty",
	})
}

func (d Dict) ControlNeedArg() string {
	return d.pick({
		ja: " は引数なしだと人が選ぶ画面になります。引数を付けてください",
		en: " opens a screen for a human to choose from when run without arguments. Add an argument",
	})
}

func (d Dict) ControlNeedHuman() string {
	return d.pick({
		ja: " は人の入力待ちになるため実行できません",
		en: " cannot be run because it waits for human input",
	})
}

func (d Dict) ControlNoAgent() string {
	return d.pick({
		ja: " はエージェントからは実行できません",
		en: " cannot be run from the agent",
	})
}

func (d Dict) ControlNoSocket(env string) string {
	return d.pick({
		ja: fmt.Sprintf("%s が設定されておらず、起動中の shijimi も見つかりません。shijimi のターミナルパネル内で実行してください", env),
		en: fmt.Sprintf("%s is not set and no running shijimi was found. Run this inside shijimi's terminal panel", env),
	})
}

func (d Dict) SocketDirSymlink(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではなくシンボリックリンクです。消してからやり直してください（ディレクトリは shj が作ります）", dir),
		en: fmt.Sprintf("shj does not use %s, where its sockets go: it is a symbolic link, not a directory. Remove it and try again (shj makes the directory itself)", dir),
	})
}

func (d Dict) SocketDirNotDir(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではありません。消してからやり直してください（ディレクトリは shj が作ります）", dir),
		en: fmt.Sprintf("shj does not use %s, where its sockets go: it is not a directory. Remove it and try again (shj makes the directory itself)", dir),
	})
}

func (d Dict) SocketDirOwner(dir string, owner, self int) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ほかのユーザーのものです（uid %d。自分は %d）。持ち主か管理者に消してもらうか、XDG_RUNTIME_DIR を自分だけが書けるディレクトリにしてから、やり直してください", dir, owner, self),
		en: fmt.Sprintf("shj does not use %s, where its sockets go: it belongs to another user (uid %d, yours is %d). Have its owner or an administrator remove it, or set XDG_RUNTIME_DIR to a directory that only you can write to, and try again", dir, owner, self),
	})
}

func (d Dict) SocketDirMode(dir string, perm uint32) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: 権限が %04o で、0700（自分だけ）ではありません。中身を確かめ、消してからやり直してください（ディレクトリは shj が作ります）", dir, perm),
		en: fmt.Sprintf("shj does not use %s, where its sockets go: its permission is %04o, not 0700 (only you). Look at what is in it, remove it, and try again (shj makes the directory itself)", dir, perm),
	})
}

func (d Dict) ControlPointBadLine(lines string) string {
	return d.pick({
		ja: fmt.Sprintf("行の番号か範囲（35 や 35-37）ではありません: %s", lines),
		en: fmt.Sprintf("Not a line or a range of lines (35 or 35-37): %s", lines),
	})
}

func (d Dict) ControlPointNoFile(path string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルがありません: %s", path),
		en: fmt.Sprintf("No such file: %s", path),
	})
}

func (d Dict) ControlPointOutside(line int, path string, lines int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行目は %s の外です（全 %d 行）", line, path, lines),
		en: fmt.Sprintf("Line %d is outside %s (%d lines)", line, path, lines),
	})
}

func (d Dict) ControlMarkBadLine(line string) string {
	return d.pick({
		ja: fmt.Sprintf("行の番号ではありません: %s", line),
		en: fmt.Sprintf("Not a line number: %s", line),
	})
}

func (d Dict) ControlMarkNoNote() string {
	return d.pick({
		ja: "印の一言がありません",
		en: "The mark has no words",
	})
}

func (d Dict) ControlMarkSingle() string {
	return d.pick({
		ja: "単体編集モードでは印を使いません",
		en: "Marks are not used in single-file mode",
	})
}

func (d Dict) ControlTourBadJSON(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("ツアーを読めません（{\"path\", \"line\", \"text\"} の JSON の配列）: %s", reason),
		en: fmt.Sprintf("Cannot read the tour (a JSON array of {\"path\", \"line\", \"text\"}): %s", reason),
	})
}

func (d Dict) ControlTourEmpty() string {
	return d.pick({
		ja: "ツアーに止まる所がありません",
		en: "The tour has no stops",
	})
}

func (d Dict) ControlTourStop(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 番目の所: ", n),
		en: fmt.Sprintf("Stop %d: ", n),
	})
}

func (d Dict) ControlUnknownCmd() string {
	return d.pick({
		ja: "不明なコマンド: ",
		en: "Unknown command: ",
	})
}

func (d Dict) ControlUnknownSub() string {
	return d.pick({
		ja: "不明なサブコマンド: ",
		en: "Unknown subcommand: ",
	})
}

func (d Dict) ControlUnsavedBefore() string {
	return d.pick({
		ja: "未保存の変更があるため :",
		en: "Cannot run :",
	})
}

func (d Dict) ControlUnsavedAfter() string {
	return d.pick({
		ja: " は実行できません（先に Space b s で保存）",
		en: " because there are unsaved changes (save first with Space b s)",
	})
}

func (d Dict) ControlUsageExec() string {
	return d.pick({
		ja: "usage: shj exec \":コマンド\"",
		en: "usage: shj exec \":command\"",
	})
}

func (d Dict) ControlUsagePoint() string {
	return d.pick({
		ja: "usage: shj point <パス> <行>[-<終わりの行>] [一言]",
		en: "usage: shj point <path> <line>[-<last line>] [text]",
	})
}

func (d Dict) ControlUsageTour() string {
	return d.pick({
		ja: "usage: shj tour <ファイル.json>  （- なら標準入力）",
		en: "usage: shj tour <file.json>  (- reads standard input)",
	})
}

func (d Dict) ControlUsageMark() string {
	return d.pick({
		ja: "usage: shj mark add <パス> <行> <一言> | shj mark list | shj mark clear [パス]",
		en: "usage: shj mark add <path> <line> <text> | shj mark list | shj mark clear [path]",
	})
}

func (d Dict) HelpDashDash() string {
	return d.pick({
		ja: "       \"--\" の後ろは、すべてファイル名として扱います（\"-\" で始まる名前用）。知らないオプションはエラーです。",
		en: "       After \"--\", every argument is a file name (for names that begin with \"-\"). An unknown option is an error.",
	})
}

func (d Dict) HelpExec() string {
	return d.pick({
		ja: "       shj exec \":コマンド\"",
		en: "       shj exec \":command\"",
	})
}

func (d Dict) HelpPoint() string {
	return d.pick({
		ja: "       shj point <パス> <行>[-<終わりの行>] [一言]",
		en: "       shj point <path> <line>[-<last line>] [text]",
	})
}

func (d Dict) HelpTour() string {
	return d.pick({
		ja: "       shj tour <ファイル.json>",
		en: "       shj tour <file.json>",
	})
}

func (d Dict) HelpMark() string {
	return d.pick({
		ja: "       shj mark add <パス> <行> <一言> | list | clear [パス]",
		en: "       shj mark add <path> <line> <text> | list | clear [path]",
	})
}

func (d Dict) HelpPreview() string {
	return d.pick({
		ja: "       --preview を付けると、開いた直後に Markdown のプレビューを横に出します（Markdown 以外のファイルは普通に開きます）。",
		en: "       --preview shows the Markdown preview beside the file when it opens (a file that is not Markdown opens as usual).",
	})
}

func (d Dict) HelpSameName() string {
	return d.pick({
		ja: "同名のファイルを開くときは ./diff のようにパスで書いてください。",
		en: "To open a file named like a subcommand, write it as a path, e.g. ./diff.",
	})
}

func (d Dict) HelpSingleFile1() string {
	return d.pick({
		ja: "       ファイルを渡すと、そのファイルだけを編集する単体編集モードで開きます（$EDITOR 向け）。",
		en: "       Given a file, shj opens it in single-file mode and edits only that file (for use as $EDITOR).",
	})
}

func (d Dict) HelpSingleFile2() string {
	return d.pick({
		ja: "       ファイルツリー・LSP・ターミナル・差分モード・エージェントは起動せず、閉じる（Space q q, Ctrl+Q）と終了します。",
		en: "       It does not start the file tree, LSP, terminal, diff mode or agent, and exits when you close it (Space q q, Ctrl+Q).",
	})
}

func (d Dict) HelpSingleFile3() string {
	return d.pick({
		ja: "       存在しないパスは空のバッファで開き、保存したときに作ります。",
		en: "       A path that does not exist opens as an empty buffer and is created when you save.",
	})
}

func (d Dict) HelpSkill() string {
	return d.pick({
		ja: "       shj skill install [書き出し先]",
		en: "       shj skill install [destination]",
	})
}

func (d Dict) HelpSubcommandsBefore() string {
	return d.pick({
		ja: "サブコマンドは実行中の shijimi へ $",
		en: "Subcommands are sent to the running shijimi through $",
	})
}

func (d Dict) HelpSubcommandsAfter() string {
	return d.pick({
		ja: " 経由で送ります。無ければ、起動中の shijimi が 1 つだけのときにそれへ送ります。",
		en: ", or to the only running shijimi when it is not set.",
	})
}

func (d Dict) HelpTUI() string {
	return d.pick({
		ja: "       --tui を付けると、いつもターミナルの中で動きます。付けないと、kisui-terminal のペインでは、kisui-terminal の Window がエディタを描きます。",
		en: "       --tui keeps the editor in the terminal. In a pane of kisui-terminal, its window draws the editor otherwise.",
	})
}

func (d Dict) HelpUsage() string {
	return d.pick({
		ja: "usage: shj [--tui] [ディレクトリ | [--preview] [--] ファイル]",
		en: "usage: shj [--tui] [directory | [--preview] [--] file]",
	})
}

func (d Dict) WelcomeDiffHead() string {
	return d.pick({
		ja: "Space g h:HEAD との差分（変更を差分で見る）",
		en: "Space g h:Diff against HEAD (see changes as a diff)",
	})
}

func (d Dict) WelcomeDiffPR() string {
	return d.pick({
		ja: "Space g p:PR の base との差分",
		en: "Space g p:Diff against the PR base",
	})
}

func (d Dict) WelcomeOpenFile() string {
	return d.pick({
		ja: "Space f:ファイルを開く",
		en: "Space f:Open a file",
	})
}

func (d Dict) WelcomePalette() string {
	return d.pick({
		ja: "Space ?:コマンドパレット",
		en: "Space ?:Command palette",
	})
}

func (d Dict) WelcomeQuit() string {
	return d.pick({
		ja: "Space q q:終了",
		en: "Space q q:Quit",
	})
}

func (d Dict) WelcomeTerminal() string {
	return d.pick({
		ja: "Ctrl+`:ターミナル",
		en: "Ctrl+`:Terminal",
	})
}

func (d Dict) WelcomeTree() string {
	return d.pick({
		ja: "Space e:ファイルツリーへ移動",
		en: "Space e:Go to the file tree",
	})
}

func (d Dict) SkillUsage() string {
	return d.pick({
		ja: "usage: shj skill install [書き出し先ディレクトリ]",
		en: "usage: shj skill install [destination directory]",
	})
}

func (d Dict) SkillWritten(path string) string {
	return d.pick({
		ja: fmt.Sprintf("書き出しました: %s", path),
		en: fmt.Sprintf("Wrote: %s", path),
	})
}
