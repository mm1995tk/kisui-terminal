package i18n

// This file has the strings about the server, and the connections to it.

import "fmt"

// HelpServe is the line of "kisui serve" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpServe() string {
	return d.pick({
		ja: "GUI が話しかけるサーバーを動かす（GUI が始める）",
		en: "Run the server the GUI talks to (the GUI starts it)",
	})
}

// HelpAttach is the line of "kisui attach" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpAttach() string {
	return d.pick({
		ja: "GUI を kisui serve につなぐ（GUI が動かす）",
		en: "Connect the GUI to kisui serve (the GUI runs it)",
	})
}

// HelpRelay is the line of "kisui relay" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpRelay() string {
	return d.pick({
		ja: "GUI の接続を、標準入出力の上でこのマシンの localhost のポートへ中継する（GUI が ssh 越しに動かす）",
		en: "Relay the GUI's connections to the localhost ports of this machine over stdin/stdout (the GUI runs it through ssh)",
	})
}

// ServeUsage is how to write "kisui serve", on stderr when it is given an
// argument (it takes none).
func (d Dictionary) ServeUsage() string {
	return d.pick({
		ja: "usage: kisui serve",
		en: "usage: kisui serve",
	})
}

// ServeRunning is on stderr when "kisui serve" does not start because
// another one is running. socket is the path of the socket of that one.
func (d Dictionary) ServeRunning(socket string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui serve はすでに動いています（%s）", socket),
		en: fmt.Sprintf("kisui serve is already running (%s)", socket),
	})
}

// ServeFailed is the reason that "kisui attach" gives on stderr, for the
// Window, when the "kisui serve" it started ended without saying why.
func (d Dictionary) ServeFailed() string {
	return d.pick({
		ja: "kisui serve はメッセージを出さずに終了しました。ログファイルを見てください。",
		en: "kisui serve exited without a message. See its log file.",
	})
}

// AttachUsage is how to write "kisui attach", on stderr when it is given an
// argument (it takes none).
func (d Dictionary) AttachUsage() string {
	return d.pick({
		ja: "usage: kisui attach",
		en: "usage: kisui attach",
	})
}

// SocketDirSymlink is the reason, on the stderr of a command, when kisui
// does not use the directory of its sockets because dir is a symbolic link.
// "kisui serve", "kisui attach" and the commands that run in a Pane check
// it.
func (d Dictionary) SocketDirSymlink(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではなくシンボリックリンクです。消してからやり直してください（ディレクトリは kisui が作ります）。", dir),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it is a symbolic link, not a directory. Remove it and try again (kisui makes the directory itself).", dir),
	})
}

// SocketDirNotDir is the reason, like SocketDirSymlink, when dir is not a
// directory.
func (d Dictionary) SocketDirNotDir(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ディレクトリではありません。消してからやり直してください（ディレクトリは kisui が作ります）。", dir),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it is not a directory. Remove it and try again (kisui makes the directory itself).", dir),
	})
}

// SocketDirOwner is the reason, like SocketDirSymlink, when dir belongs to
// another user. owner is the uid of that user, and self the uid of this one.
func (d Dictionary) SocketDirOwner(dir string, owner uint32, self int) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: ほかのユーザーのものです（uid %d。自分は %d）。持ち主か管理者に消してもらうか、XDG_RUNTIME_DIR を自分だけが書けるディレクトリにしてから、やり直してください。", dir, owner, self),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: it belongs to another user (uid %d, yours is %d). Have its owner or an administrator remove it, or set XDG_RUNTIME_DIR to a directory that only you can write to, and try again.", dir, owner, self),
	})
}

// SocketDirMode is the reason, like SocketDirSymlink, when other users have
// access to dir. perm is its permission.
func (d Dictionary) SocketDirMode(dir string, perm uint32) string {
	return d.pick({
		ja: fmt.Sprintf("ソケットの置き場 %s を使いません: 権限が %04o で、0700（自分だけ）ではありません。中身を確かめ、消してからやり直してください（ディレクトリは kisui が作ります）。", dir, perm),
		en: fmt.Sprintf("kisui does not use %s, where its sockets go: its permission is %04o, not 0700 (only you). Look at what is in it, remove it, and try again (kisui makes the directory itself).", dir, perm),
	})
}

// RelayUsage is how to write "kisui relay", on stderr when it is given an
// argument (it takes none).
func (d Dictionary) RelayUsage() string {
	return d.pick({
		ja: "usage: kisui relay",
		en: "usage: kisui relay",
	})
}
