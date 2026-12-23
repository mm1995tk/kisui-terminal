package i18n

// This file has the strings about machines.

// HelpMachineList is the line of "kisui machine list" in the list of
// commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineList() string {
	return d.pick({
		ja: "Window の Machine を（Machine の Dialog と同じく）、つながっているかと Terminal tab の数とともに一覧にする",
		en: "List the machines of the window (like the machine dialog), with whether each is connected and the number of its terminal tabs",
	})
}

// MachineListUsage is how to write "kisui machine list": on stdout for
// "kisui machine list --help", and on stderr when its arguments are wrong.
func (d Dictionary) MachineListUsage() string {
	return d.pick({
		ja: "usage: kisui machine list [--json]（Machine を Machine の Dialog の順に出す。--machine で使う名前（local は Window の動く PC）、ssh の行き先、つながっているか、Terminal tab の数、config.toml にだけある Machine（Window からは変えない）には config.toml。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine list [--json]  (the machines in the order of the machine dialog: the name that --machine takes (local is the computer of the window), the ssh destination, whether it is connected, the number of its terminal tabs, and config.toml for a machine only in config.toml, which the window does not change; only from a pane of the computer the window runs on)",
	})
}

// MachineListHeader is the heading row of the table that "kisui machine
// list" writes to stdout.
func (d Dictionary) MachineListHeader() []string {
	return d.columns(
		{ja: "名前", en: "NAME"},
		same("SSH"),
		{ja: "状態", en: "STATE"},
		{ja: "TAB", en: "TABS"},
		{ja: "備考", en: "NOTE"},
		{ja: "詳細", en: "STATUS"},
	)
}

// MachineListUp is in the column STATE of the table of "kisui machine list",
// for a Machine that is connected.
func (d Dictionary) MachineListUp() string {
	return d.pick({
		ja: "つながっている",
		en: "connected",
	})
}

// MachineListDown is in the column STATE of the table of "kisui machine
// list", for a Machine that is not connected.
func (d Dictionary) MachineListDown() string {
	return d.pick({
		ja: "つながっていない",
		en: "not connected",
	})
}

// HelpMachineAdd is the line of "kisui machine add" in the list of commands
// of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineAdd() string {
	return d.pick({
		ja: "ssh の行き先につなぎ、Machine に足す（Machine の Dialog の a と同じ）",
		en: "Connect to an ssh destination and add it to the machines (like a of the machine dialog)",
	})
}

// MachineAddUsage is how to write "kisui machine add": on stdout for "kisui
// machine add --help", and on stderr when its arguments are wrong.
func (d Dictionary) MachineAddUsage() string {
	return d.pick({
		ja: "usage: kisui machine add [--name <名前>] <ssh>（ssh の行き先につなぎ、つながったら、足す Dialog と同じく config.local.toml に足す。Window が、kisui を入れるかや ssh のパスワードを人に聞くことがある。Machine の名前を出す。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine add [--name <name>] <ssh>  (connects to the ssh destination, and adds it to config.local.toml once it is connected, as the add dialog does; the window may ask the person to install kisui there or for a password of ssh; it prints the name of the machine; only from a pane of the computer the window runs on)",
	})
}

// HelpMachineRename is the line of "kisui machine rename" in the list of
// commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineRename() string {
	return d.pick({
		ja: "Machine に名前を付ける（Machine の Dialog の n と同じ。空の名前で ssh の行き先に戻す）",
		en: "Give a machine a name (like n of the machine dialog; an empty name gives back the ssh destination)",
	})
}

// MachineRenameUsage is how to write "kisui machine rename": on stdout for
// "kisui machine rename --help", and on stderr when its arguments are wrong.
func (d Dictionary) MachineRenameUsage() string {
	return d.pick({
		ja: "usage: kisui machine rename <machine> <名前>（<machine> は Machine の名前か ssh の行き先。空の名前 \"\" で、名前を ssh の行き先に戻す。config.local.toml に書く。Local と、config.toml にだけある Machine は断る。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine rename <machine> <name>  (<machine> is the name of the machine or its ssh destination; an empty name, \"\", gives back the ssh destination as the name; writes config.local.toml; Local and a machine only in config.toml are refused; only from a pane of the computer the window runs on)",
	})
}

// HelpMachineRemove is the line of "kisui machine remove" in the list of
// commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineRemove() string {
	return d.pick({
		ja: "Machine を外す（Machine の Dialog の d と同じ）",
		en: "Remove a machine (like d of the machine dialog)",
	})
}

// MachineRemoveUsage is how to write "kisui machine remove": on stdout for
// "kisui machine remove --help", and on stderr when its arguments are wrong.
func (d Dictionary) MachineRemoveUsage() string {
	return d.pick({
		ja: "usage: kisui machine remove <machine>（Machine を config.local.toml から外し、接続を切る。そこの kisui serve は動いたまま。Local と、config.toml にだけある Machine は断る。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine remove <machine>  (takes the machine out of config.local.toml and disconnects it; kisui serve there keeps running; Local and a machine only in config.toml are refused; only from a pane of the computer the window runs on)",
	})
}

// HelpMachineDisconnect is the line of "kisui machine disconnect" in the
// list of commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineDisconnect() string {
	return d.pick({
		ja: "Machine の接続を切る（Machine の Dialog の x と同じ）",
		en: "Disconnect a machine (like x of the machine dialog)",
	})
}

// MachineDisconnectUsage is how to write "kisui machine disconnect": on
// stdout for "kisui machine disconnect --help", and on stderr when its
// arguments are wrong.
func (d Dictionary) MachineDisconnectUsage() string {
	return d.pick({
		ja: "usage: kisui machine disconnect <machine>（Window が Machine との接続を切る。そこの kisui serve とターミナルは動いたまま。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine disconnect <machine>  (the window disconnects from the machine; kisui serve there and its terminals keep running; only from a pane of the computer the window runs on)",
	})
}

// HelpMachineReconnect is the line of "kisui machine reconnect" in the list
// of commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineReconnect() string {
	return d.pick({
		ja: "Machine につなぎ直す。待っている最中なら今すぐつなぐ（Machine の Dialog の r と同じ）",
		en: "Connect a machine again, or now if it is waiting to (like r of the machine dialog)",
	})
}

// MachineReconnectUsage is how to write "kisui machine reconnect": on stdout
// for "kisui machine reconnect --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) MachineReconnectUsage() string {
	return d.pick({
		ja: "usage: kisui machine reconnect <machine>（つながっていない Machine につなぎ直し、待っている最中の Machine には今すぐつなぐ。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine reconnect <machine>  (connects again a machine that is not connected, or now one that is waiting to; only from a pane of the computer the window runs on)",
	})
}

// HelpMachineTerminal is the line of "kisui machine terminal" in the list of
// commands of "kisui --help" and "kisui machine --help".
func (d Dictionary) HelpMachineTerminal() string {
	return d.pick({
		ja: "Machine の新しいターミナルが始まるフォルダとシェルを出す・変える（Machine の Dialog の t と同じ）",
		en: "Print or change the folder a new terminal of a machine starts in and its shell (like t of the machine dialog)",
	})
}

// MachineTerminalUsage is how to write "kisui machine terminal": on stdout
// for "kisui machine terminal --help", and on stderr when its arguments are
// wrong.
func (d Dictionary) MachineTerminalUsage() string {
	return d.pick({
		ja: "usage: kisui machine terminal <machine> [--start-dir <パス>] [--shell <パス>] [--unset-start-dir] [--unset-shell]（何も付けなければ今の値を出す。付けた項目だけを変え、ほかは今のまま。--unset-... はその項目を消し、その Machine 自身の設定を使う。パスはその Machine でのもの。config.local.toml（local は [server]）に書く。config.toml にだけある Machine は断る。次に作るターミナルから効く。Window の動く PC の Pane からだけ）",
		en: "usage: kisui machine terminal <machine> [--start-dir <path>] [--shell <path>] [--unset-start-dir] [--unset-shell]  (with no flag, prints them; a flag changes that one and keeps the other, and --unset-... takes it out so that the setting of that machine itself is used; paths on that machine; writes config.local.toml ([server] for local); a machine only in config.toml is refused; used from the next terminal; only from a pane of the computer the window runs on)",
	})
}
