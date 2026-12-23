package i18n

// This file has the strings about the kisui command itself.

import "fmt"

// KisuiUsage is the first line of a list of commands: on stdout for "kisui
// --help", and on stderr when no command, or one that does not exist, is
// given. prefix is "kisui", or "kisui" and the name of a group of commands,
// such as "kisui pane".
func (d Dictionary) KisuiUsage(prefix string) string {
	return d.pick({
		ja: fmt.Sprintf("usage: %s <コマンド>", prefix),
		en: fmt.Sprintf("usage: %s <command>", prefix),
	})
}

// HelpVersion is the line of "kisui --version" at the end of the list of
// commands of "kisui --help".
func (d Dictionary) HelpVersion() string {
	return d.pick({
		ja: "版を出す",
		en: "Print the version",
	})
}

// HelpHelp is the last line of the list of commands of "kisui --help", about
// "kisui --help" itself.
func (d Dictionary) HelpHelp() string {
	return d.pick({
		ja: "この一覧を出す",
		en: "Print this list",
	})
}

// HelpSkillInstall is the line of "kisui skill install" in the list of
// commands of "kisui --help" and "kisui skill --help".
func (d Dictionary) HelpSkillInstall() string {
	return d.pick({
		ja: "コーディングエージェントに kisui のコマンドを教える skill をフォルダに書き出す（既定は ~/.claude/skills/kisui-terminal）",
		en: "Write the skill that teaches a coding agent the commands of kisui to a folder (~/.claude/skills/kisui-terminal by default)",
	})
}

// SkillInstallUsage is how to write "kisui skill install": on stdout for
// "kisui skill install --help", and on stderr when its arguments are wrong.
func (d Dictionary) SkillInstallUsage() string {
	return d.pick({
		ja: "usage: kisui skill install [フォルダ]（SKILL.md を書く。既定は ~/.claude/skills/kisui-terminal）",
		en: "usage: kisui skill install [dir]  (writes SKILL.md; the default is ~/.claude/skills/kisui-terminal)",
	})
}

// SkillInstallFailed is on stderr when "kisui skill install" could not write
// SKILL.md.
func (d Dictionary) SkillInstallFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui skill install: %s", err),
		en: fmt.Sprintf("kisui skill install: %s", err),
	})
}

// SkillInstallWritten is what "kisui skill install" writes to stdout when it
// is done. path is the file it wrote.
func (d Dictionary) SkillInstallWritten(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s に書きました", path),
		en: fmt.Sprintf("Wrote %s", path),
	})
}
