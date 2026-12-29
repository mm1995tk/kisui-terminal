package dict

// trust is the strings about the trust of a folder.
var trust = table{
	"trust.title": {
		ja: "このフォルダを信頼しますか",
		en: "Do you trust this folder?",
	},
	"trust.uses": {
		ja: "信頼すると、このフォルダにある次の設定を使います。",
		en: "If you trust it, these settings in the folder are used:",
	},
	"trust.uses.project": {
		ja: "  ・.shijimi-editor/ の設定（言語サーバー・formatter など）",
		en: "  ・the settings in .shijimi-editor/ (language servers, formatters, and so on)",
	},
	"trust.uses.git": {
		ja: "  ・.git/config のうち、git の状態と差分で動くもの（filter、足りないファイルの中身の取得など）",
		en: "  ・the parts of .git/config that run with git's status and diffs (filters, fetching missing file contents, and so on)",
	},
	"trust.uses.commands": {
		ja: "  ・プルリクエストに使うコマンドの、フォルダにある設定（glab の .git/glab-cli/）",
		en: "  ・the settings in the folder of the commands used for pull requests (.git/glab-cli/ of glab)",
	},
	"trust.restricted": {
		ja: "信頼しないと、それらを使わずに開きます（制限モード）。",
		en: "If you don't, the folder opens without them (Restricted Mode).",
	},
	"trust.pr.fetch": {
		ja: "PR と比べるには、PR の head と base のブランチを git fetch で取ってきます。fetch はこのフォルダの .git/config のまま動きます。",
		en: "To compare with the PR, its head and base branch are fetched with git fetch, which runs as this folder's .git/config says.",
	},
	"trust.pr.declined": {
		ja: "信頼しないと、取ってこずに開きます（PR と正しく比べられないことがあります）。",
		en: "If you don't, the PR opens without fetching it (it may not compare correctly with the PR).",
	},
	"trust.always": {
		ja: "編集・保存・検索・ターミナルは、どちらでもそのまま使えます。",
		en: "Editing, saving, searching and the terminal work either way.",
	},
	"trust.choice.this":   same("Trust"),
	"trust.choice.parent": same("Trust parent folder (%s)"),
	"trust.choice.not":    same("Don't trust"),
	"trust.hint":          same("↑↓:select  Enter:choose  Esc:Don't trust"),
	"trust.status": {
		ja: "制限モード",
		en: "Restricted Mode",
	},
	"trust.already": {
		ja: "%s は信頼しています",
		en: "%s is trusted",
	},
	"trust.trusted": {
		ja: "%s を信頼しました",
		en: "Trusted %s",
	},
	"trust.err.save": {
		ja: "信頼したフォルダを保存できませんでした: %v",
		en: "Could not save the trusted folder: %v",
	},
	"trust.cmd.restricted": {
		ja: "このフォルダは信頼していないので、このコマンドは動かしません（Space o f で信頼できます）",
		en: "The folder is not trusted, so this command does not run (Space o f to trust it)",
	},
}
