package dict

// cli is the strings about the shj command: its arguments, its help and its subcommands.
var cli = table{
	"cli.app.lost": {
		ja: "エディタを閉じる前に、kisui-terminal との接続が切れました",
		en: "Lost the connection to kisui-terminal before the editor was closed",
	},
	"cli.arg.unknown": {
		ja: "不明なオプション %s です。\"-\" で始まるファイル名は \"--\" の後ろに書いてください（shj -- <ファイル>）。",
		en: "Unknown option %s. Put a file name that begins with \"-\" after \"--\" (shj -- <file>).",
	},
	"cli.arg.previewfile": {
		ja: "--preview にはファイルが必要です: shj --preview <ファイル>",
		en: "--preview needs a file: shj --preview <file>",
	},
	"cli.arg.previewdir": {
		ja: "--preview が開くのはファイルです（ディレクトリは開けません）: %s",
		en: "--preview opens a file, not a directory: %s",
	},
	"ctl.ambiguous": {
		ja: "%s が設定されておらず、shijimi が %d つ起動しています。使う方のソケットを %s に設定してください",
		en: "%s is not set and %d shijimi are running. Set %s to the socket of the one to use",
	},
	"ctl.badrequest": {
		ja: "リクエストを解釈できません: ",
		en: "Cannot parse the request: ",
	},
	"ctl.cantopen": {
		ja: "開けませんでした: ",
		en: "Could not open: ",
	},
	"ctl.connect": {
		ja: "shijimi に接続できません (%s): %w",
		en: "Cannot connect to shijimi (%s): %w",
	},
	"ctl.emptycmd": {
		ja: "コマンドが空です",
		en: "The command is empty",
	},
	"ctl.needarg": {
		ja: " は引数なしだと人が選ぶ画面になります。引数を付けてください",
		en: " opens a screen for a human to choose from when run without arguments. Add an argument",
	},
	"ctl.needhuman": {
		ja: " は人の入力待ちになるため実行できません",
		en: " cannot be run because it waits for human input",
	},
	"ctl.noagent": {
		ja: " はエージェントからは実行できません",
		en: " cannot be run from the agent",
	},
	"ctl.nosocket": {
		ja: "%s が設定されておらず、起動中の shijimi も見つかりません。shijimi のターミナルパネル内で実行してください",
		en: "%s is not set and no running shijimi was found. Run this inside shijimi's terminal panel",
	},
	"socketdir.symlink": {
		ja: "ソケットの置き場 %s を使いません: ディレクトリではなくシンボリックリンクです。消してからやり直してください（ディレクトリは shj が作ります）",
		en: "shj does not use %s, where its sockets go: it is a symbolic link, not a directory. Remove it and try again (shj makes the directory itself)",
	},
	"socketdir.notdir": {
		ja: "ソケットの置き場 %s を使いません: ディレクトリではありません。消してからやり直してください（ディレクトリは shj が作ります）",
		en: "shj does not use %s, where its sockets go: it is not a directory. Remove it and try again (shj makes the directory itself)",
	},
	"socketdir.owner": {
		ja: "ソケットの置き場 %s を使いません: ほかのユーザーのものです（uid %d。自分は %d）。持ち主か管理者に消してもらうか、XDG_RUNTIME_DIR を自分だけが書けるディレクトリにしてから、やり直してください",
		en: "shj does not use %s, where its sockets go: it belongs to another user (uid %d, yours is %d). Have its owner or an administrator remove it, or set XDG_RUNTIME_DIR to a directory that only you can write to, and try again",
	},
	"socketdir.mode": {
		ja: "ソケットの置き場 %s を使いません: 権限が %04o で、0700（自分だけ）ではありません。中身を確かめ、消してからやり直してください（ディレクトリは shj が作ります）",
		en: "shj does not use %s, where its sockets go: its permission is %04o, not 0700 (only you). Look at what is in it, remove it, and try again (shj makes the directory itself)",
	},
	"ctl.point.badline": {
		ja: "行の番号か範囲（35 や 35-37）ではありません: %s",
		en: "Not a line or a range of lines (35 or 35-37): %s",
	},
	"ctl.point.nofile": {
		ja: "ファイルがありません: %s",
		en: "No such file: %s",
	},
	"ctl.point.outside": {
		ja: "%d 行目は %s の外です（全 %d 行）",
		en: "Line %d is outside %s (%d lines)",
	},
	"ctl.mark.badline": {
		ja: "行の番号ではありません: %s",
		en: "Not a line number: %s",
	},
	"ctl.mark.nonote": {
		ja: "印の一言がありません",
		en: "The mark has no words",
	},
	"ctl.mark.single": {
		ja: "単体編集モードでは印を使いません",
		en: "Marks are not used in single-file mode",
	},
	"ctl.tour.badjson": {
		ja: "ツアーを読めません（{\"path\", \"line\", \"text\"} の JSON の配列）: %s",
		en: "Cannot read the tour (a JSON array of {\"path\", \"line\", \"text\"}): %s",
	},
	"ctl.tour.empty": {
		ja: "ツアーに止まる所がありません",
		en: "The tour has no stops",
	},
	"ctl.tour.stop": {
		ja: "%d 番目の所: ",
		en: "Stop %d: ",
	},
	"ctl.unknowncmd": {
		ja: "不明なコマンド: ",
		en: "Unknown command: ",
	},
	"ctl.unknownsub": {
		ja: "不明なサブコマンド: ",
		en: "Unknown subcommand: ",
	},
	"ctl.unsaved1": {
		ja: "未保存の変更があるため :",
		en: "Cannot run :",
	},
	"ctl.unsaved2": {
		ja: " は実行できません（先に Space b s で保存）",
		en: " because there are unsaved changes (save first with Space b s)",
	},
	"ctl.usage.exec": {
		ja: "usage: shj exec \":コマンド\"",
		en: "usage: shj exec \":command\"",
	},
	"ctl.usage.point": {
		ja: "usage: shj point <パス> <行>[-<終わりの行>] [一言]",
		en: "usage: shj point <path> <line>[-<last line>] [text]",
	},
	"ctl.usage.tour": {
		ja: "usage: shj tour <ファイル.json>  （- なら標準入力）",
		en: "usage: shj tour <file.json>  (- reads standard input)",
	},
	"ctl.usage.mark": {
		ja: "usage: shj mark add <パス> <行> <一言> | shj mark list | shj mark clear [パス]",
		en: "usage: shj mark add <path> <line> <text> | shj mark list | shj mark clear [path]",
	},
	"help.dashdash": {
		ja: "       \"--\" の後ろは、すべてファイル名として扱います（\"-\" で始まる名前用）。知らないオプションはエラーです。",
		en: "       After \"--\", every argument is a file name (for names that begin with \"-\"). An unknown option is an error.",
	},
	"help.exec": {
		ja: "       shj exec \":コマンド\"",
		en: "       shj exec \":command\"",
	},
	"help.point": {
		ja: "       shj point <パス> <行>[-<終わりの行>] [一言]",
		en: "       shj point <path> <line>[-<last line>] [text]",
	},
	"help.tour": {
		ja: "       shj tour <ファイル.json>",
		en: "       shj tour <file.json>",
	},
	"help.mark": {
		ja: "       shj mark add <パス> <行> <一言> | list | clear [パス]",
		en: "       shj mark add <path> <line> <text> | list | clear [path]",
	},
	"help.preview": {
		ja: "       --preview を付けると、開いた直後に Markdown のプレビューを横に出します（Markdown 以外のファイルは普通に開きます）。",
		en: "       --preview shows the Markdown preview beside the file when it opens (a file that is not Markdown opens as usual).",
	},
	"help.samename": {
		ja: "同名のファイルを開くときは ./diff のようにパスで書いてください。",
		en: "To open a file named like a subcommand, write it as a path, e.g. ./diff.",
	},
	"help.single1": {
		ja: "       ファイルを渡すと、そのファイルだけを編集する単体編集モードで開きます（$EDITOR 向け）。",
		en: "       Given a file, shj opens it in single-file mode and edits only that file (for use as $EDITOR).",
	},
	"help.single2": {
		ja: "       ファイルツリー・LSP・ターミナル・差分モード・エージェントは起動せず、閉じる（Space q q, Ctrl+Q）と終了します。",
		en: "       It does not start the file tree, LSP, terminal, diff mode or agent, and exits when you close it (Space q q, Ctrl+Q).",
	},
	"help.single3": {
		ja: "       存在しないパスは空のバッファで開き、保存したときに作ります。",
		en: "       A path that does not exist opens as an empty buffer and is created when you save.",
	},
	"help.skill": {
		ja: "       shj skill install [書き出し先]",
		en: "       shj skill install [destination]",
	},
	"help.sub1": {
		ja: "サブコマンドは実行中の shijimi へ $",
		en: "Subcommands are sent to the running shijimi through $",
	},
	"help.sub2": {
		ja: " 経由で送ります。無ければ、起動中の shijimi が 1 つだけのときにそれへ送ります。",
		en: ", or to the only running shijimi when it is not set.",
	},
	"help.tui": {
		ja: "       --tui を付けると、いつもターミナルの中で動きます。付けないと、kisui-terminal のペインでは、kisui-terminal の Window がエディタを描きます。",
		en: "       --tui keeps the editor in the terminal. In a pane of kisui-terminal, its window draws the editor otherwise.",
	},
	"help.usage": {
		ja: "usage: shj [--tui] [ディレクトリ | [--preview] [--] ファイル]",
		en: "usage: shj [--tui] [directory | [--preview] [--] file]",
	},
	"help.vs.diffhead": {
		ja: "Space g h:HEAD との差分（変更を差分で見る）",
		en: "Space g h:Diff against HEAD (see changes as a diff)",
	},
	"help.vs.diffpr": {
		ja: "Space g p:PR の base との差分",
		en: "Space g p:Diff against the PR base",
	},
	"help.vs.openfile": {
		ja: "Space f:ファイルを開く",
		en: "Space f:Open a file",
	},
	"help.vs.palette": {
		ja: "Space ?:コマンドパレット",
		en: "Space ?:Command palette",
	},
	"help.vs.quit": {
		ja: "Space q q:終了",
		en: "Space q q:Quit",
	},
	"help.vs.terminal": {
		ja: "Ctrl+`:ターミナル",
		en: "Ctrl+`:Terminal",
	},
	"help.vs.tree": {
		ja: "Space e:ファイルツリーへ移動",
		en: "Space e:Go to the file tree",
	},
	"skill.usage": {
		ja: "usage: shj skill install [書き出し先ディレクトリ]",
		en: "usage: shj skill install [destination directory]",
	},
	"skill.written": {
		ja: "書き出しました: %s",
		en: "Wrote: %s",
	},
}
