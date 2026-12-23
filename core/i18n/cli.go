package i18n

// This file has the strings about the kisui command itself.

import "fmt"

func (d Dictionary) KisuiUsage(prefix string) string {
	return d.pick({
		ja: fmt.Sprintf("usage: %s <コマンド>", prefix),
		en: fmt.Sprintf("usage: %s <command>", prefix),
	})
}

func (d Dictionary) HelpVersion() string {
	return d.pick({
		ja: "版を出す",
		en: "Print the version",
	})
}

func (d Dictionary) HelpHelp() string {
	return d.pick({
		ja: "この一覧を出す",
		en: "Print this list",
	})
}

func (d Dictionary) HelpSkillInstall() string {
	return d.pick({
		ja: "コーディングエージェントに kisui のコマンドを教える skill をフォルダに書き出す（既定は ~/.claude/skills/kisui-terminal）",
		en: "Write the skill that teaches a coding agent the commands of kisui to a folder (~/.claude/skills/kisui-terminal by default)",
	})
}

func (d Dictionary) SkillInstallUsage() string {
	return d.pick({
		ja: "usage: kisui skill install [フォルダ]（SKILL.md を書く。既定は ~/.claude/skills/kisui-terminal）",
		en: "usage: kisui skill install [dir]  (writes SKILL.md; the default is ~/.claude/skills/kisui-terminal)",
	})
}

func (d Dictionary) SkillInstallFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui skill install: %s", err),
		en: fmt.Sprintf("kisui skill install: %s", err),
	})
}

func (d Dictionary) SkillInstallWritten(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s に書きました", path),
		en: fmt.Sprintf("Wrote %s", path),
	})
}
