package i18n

// This file has the strings about updates.

import "fmt"

// HelpUpdate is the line of "kisui update" in the list of commands of "kisui
// --help".
func (d Dictionary) HelpUpdate() string {
	return d.pick({
		ja: "新しい版があるか調べ直し、あれば知らせを出す（kisui-terminal のペインの中で）",
		en: "Look for a newer version of kisui-terminal and show the notice (in a pane of kisui-terminal)",
	})
}

// UpdateUsage is how to write "kisui update": on stdout for "kisui update
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) UpdateUsage() string {
	return d.usage({
		cmd:  "update",
		args: nil,
		note: {
			ja: "ウィンドウが新しい版を今すぐ調べ直す",
			en: "the window looks for a newer version now",
		},
	})
}

// UpdateFailed is on stderr when "kisui update" was refused, or got no
// answer from the Window.
func (d Dictionary) UpdateFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui update: %s", err),
		en: fmt.Sprintf("kisui update: %s", err),
	})
}

// UpdateAvailable is what "kisui update" writes to stdout when there is a
// newer version. The Window shows its Notice at the same time.
func (d Dictionary) UpdateAvailable(version, current string) string {
	return d.pick({
		ja: fmt.Sprintf("新しい版 %s があります（今は %s）。ウィンドウに知らせを出したので、「更新して再起動」を押してください。", version, current),
		en: fmt.Sprintf("A newer version %s is available (this is %s). The window shows a notice: press \"Update and restart\" there.", version, current),
	})
}

// UpdateLatest is what "kisui update" writes to stdout when there is no
// newer version.
func (d Dictionary) UpdateLatest(current string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui-terminal は最新です（%s）。", current),
		en: fmt.Sprintf("kisui-terminal is up to date (%s).", current),
	})
}

// UpdateManual is what "kisui update" writes to stdout when this build of
// kisui-terminal cannot update itself.
func (d Dictionary) UpdateManual() string {
	return d.pick({
		ja: "この版は自動更新を持ちません。入れた方法で更新してください（Nix で入れた版は nix flake update。AppImage でない Linux は新しい版を入れ直す）。",
		en: "This build has no auto update. Update it with the way you installed it (a build from Nix: nix flake update; Linux other than the AppImage: install the new version).",
	})
}

// UpdateCheckFailed is on stderr when the Window could not find out for
// "kisui update" whether there is a newer version.
func (d Dictionary) UpdateCheckFailed(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui update: 新しい版を調べられませんでした: %s", reason),
		en: fmt.Sprintf("kisui update: could not look for a newer version: %s", reason),
	})
}
