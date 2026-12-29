package dict

// This file has the strings about the trust of a folder.

import "fmt"

func (d Dict) TrustTitle() string {
	return d.pick({
		ja: "このフォルダを信頼しますか",
		en: "Do you trust this folder?",
	})
}

func (d Dict) TrustUses() string {
	return d.pick({
		ja: "信頼すると、このフォルダにある次の設定を使います。",
		en: "If you trust it, these settings in the folder are used:",
	})
}

func (d Dict) TrustUsesProject() string {
	return d.pick({
		ja: "  ・.shijimi-editor/ の設定（言語サーバー・formatter など）",
		en: "  ・the settings in .shijimi-editor/ (language servers, formatters, and so on)",
	})
}

func (d Dict) TrustUsesGit() string {
	return d.pick({
		ja: "  ・.git/config のうち、git の状態と差分で動くもの（filter、足りないファイルの中身の取得など）",
		en: "  ・the parts of .git/config that run with git's status and diffs (filters, fetching missing file contents, and so on)",
	})
}

func (d Dict) TrustUsesCommands() string {
	return d.pick({
		ja: "  ・プルリクエストに使うコマンドの、フォルダにある設定（glab の .git/glab-cli/）",
		en: "  ・the settings in the folder of the commands used for pull requests (.git/glab-cli/ of glab)",
	})
}

func (d Dict) TrustRestricted() string {
	return d.pick({
		ja: "信頼しないと、それらを使わずに開きます（制限モード）。",
		en: "If you don't, the folder opens without them (Restricted Mode).",
	})
}

func (d Dict) TrustPRFetch() string {
	return d.pick({
		ja: "PR と比べるには、PR の head と base のブランチを git fetch で取ってきます。fetch はこのフォルダの .git/config のまま動きます。",
		en: "To compare with the PR, its head and base branch are fetched with git fetch, which runs as this folder's .git/config says.",
	})
}

func (d Dict) TrustPRDeclined() string {
	return d.pick({
		ja: "信頼しないと、取ってこずに開きます（PR と正しく比べられないことがあります）。",
		en: "If you don't, the PR opens without fetching it (it may not compare correctly with the PR).",
	})
}

func (d Dict) TrustAlways() string {
	return d.pick({
		ja: "編集・保存・検索・ターミナルは、どちらでもそのまま使えます。",
		en: "Editing, saving, searching and the terminal work either way.",
	})
}

func (d Dict) TrustChoiceThis() string { return d.pick(same("Trust")) }
func (d Dict) TrustChoiceParent(dir string) string {
	return d.pick(same(fmt.Sprintf("Trust parent folder (%s)", dir)))
}
func (d Dict) TrustChoiceNot() string { return d.pick(same("Don't trust")) }
func (d Dict) TrustHint() string      { return d.pick(same("↑↓:select  Enter:choose  Esc:Don't trust")) }

func (d Dict) TrustStatus() string {
	return d.pick({
		ja: "制限モード",
		en: "Restricted Mode",
	})
}

func (d Dict) TrustAlready(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("%s は信頼しています", dir),
		en: fmt.Sprintf("%s is trusted", dir),
	})
}

func (d Dict) TrustTrusted(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("%s を信頼しました", dir),
		en: fmt.Sprintf("Trusted %s", dir),
	})
}

func (d Dict) TrustErrorSave(err error) string {
	return d.pick({
		ja: fmt.Sprintf("信頼したフォルダを保存できませんでした: %v", err),
		en: fmt.Sprintf("Could not save the trusted folder: %v", err),
	})
}

func (d Dict) TrustCommandRestricted() string {
	return d.pick({
		ja: "このフォルダは信頼していないので、このコマンドは動かしません（Space o f で信頼できます）",
		en: "The folder is not trusted, so this command does not run (Space o f to trust it)",
	})
}
