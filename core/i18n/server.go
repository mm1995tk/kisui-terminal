package i18n

// This file has the strings about the server, and the connections to it.

import "fmt"

func (d Dictionary) HelpServe() string {
	return d.pick({
		ja: "GUI が話しかけるサーバーを動かす（GUI が始める）",
		en: "Run the server the GUI talks to (the GUI starts it)",
	})
}

func (d Dictionary) HelpAttach() string {
	return d.pick({
		ja: "GUI を kisui serve につなぐ（GUI が動かす）",
		en: "Connect the GUI to kisui serve (the GUI runs it)",
	})
}

func (d Dictionary) HelpRelay() string {
	return d.pick({
		ja: "GUI の接続を、標準入出力の上でこのマシンの localhost のポートへ中継する（GUI が ssh 越しに動かす）",
		en: "Relay the GUI's connections to the localhost ports of this machine over stdin/stdout (the GUI runs it through ssh)",
	})
}

func (d Dictionary) ServeUsage() string {
	return d.pick({
		ja: "usage: kisui serve",
		en: "usage: kisui serve",
	})
}

func (d Dictionary) ServeRunning(socket string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui serve はすでに動いています（%s）", socket),
		en: fmt.Sprintf("kisui serve is already running (%s)", socket),
	})
}

func (d Dictionary) ServeFailed() string {
	return d.pick({
		ja: "kisui serve はメッセージを出さずに終了しました。ログファイルを見てください。",
		en: "kisui serve exited without a message. See its log file.",
	})
}

func (d Dictionary) AttachUsage() string {
	return d.pick({
		ja: "usage: kisui attach",
		en: "usage: kisui attach",
	})
}

func (d Dictionary) SocketDirSymlink(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではなくシンボリックリンクです。消してからやり直してください（ディレクトリは kisui が作ります）。", dir),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it is a symbolic link, not a directory. Remove it and try again (kisui makes the directory itself).", dir),
	})
}

func (d Dictionary) SocketDirNotDir(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではありません。消してからやり直してください（ディレクトリは kisui が作ります）。", dir),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it is not a directory. Remove it and try again (kisui makes the directory itself).", dir),
	})
}

func (d Dictionary) SocketDirOwner(dir string, owner uint32, self int) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ほかのユーザーのものです（uid %d。自分は %d）。持ち主か管理者に消してもらうか、XDG_RUNTIME_DIR を自分だけが書けるディレクトリにしてから、やり直してください。", dir, owner, self),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it belongs to another user (uid %d, yours is %d). Have its owner or an administrator remove it, or set XDG_RUNTIME_DIR to a directory that only you can write to, and try again.", dir, owner, self),
	})
}

func (d Dictionary) SocketDirMode(dir string, perm uint32) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: 権限が %04o で、0700（自分だけ）ではありません。中身を確かめ、消してからやり直してください（ディレクトリは kisui が作ります）。", dir, perm),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: its permission is %04o, not 0700 (only you). Look at what is in it, remove it, and try again (kisui makes the directory itself).", dir, perm),
	})
}

func (d Dictionary) RelayUsage() string {
	return d.pick({
		ja: "usage: kisui relay",
		en: "usage: kisui relay",
	})
}
