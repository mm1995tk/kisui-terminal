package i18n

// This file has the strings about updates.

import "fmt"

func (d Dictionary) HelpUpdate() string {
	return d.pick({
		ja: "新しい版があるか調べ直し、あれば知らせを出す（kisui-terminal のペインの中で）",
		en: "Look for a newer version of kisui-terminal and show the notice (in a pane of kisui-terminal)",
	})
}

func (d Dictionary) UpdateUsage() string {
	return d.pick({
		ja: "usage: kisui update（ウィンドウが新しい版を今すぐ調べ直す）",
		en: "usage: kisui update  (the window looks for a newer version now)",
	})
}

func (d Dictionary) UpdateFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui update: %s", err),
		en: fmt.Sprintf("kisui update: %s", err),
	})
}

func (d Dictionary) UpdateAvailable(version, current string) string {
	return d.pick({
		ja: fmt.Sprintf("新しい版 %s があります（今は %s）。ウィンドウに知らせを出したので、「更新して再起動」を押してください。", version, current),
		en: fmt.Sprintf("A newer version %s is available (this is %s). The window shows a notice: press \"Update and restart\" there.", version, current),
	})
}

func (d Dictionary) UpdateLatest(current string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui-terminal は最新です（%s）。", current),
		en: fmt.Sprintf("kisui-terminal is up to date (%s).", current),
	})
}

func (d Dictionary) UpdateManual() string {
	return d.pick({
		ja: "この版は自動更新を持ちません。入れた方法で更新してください（Nix で入れた版は nix flake update。AppImage でない Linux は新しい版を入れ直す）。",
		en: "This build has no auto update. Update it with the way you installed it (a build from Nix: nix flake update; Linux other than the AppImage: install the new version).",
	})
}

func (d Dictionary) UpdateCheckFailed(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("kisui update: 新しい版を調べられませんでした: %s", reason),
		en: fmt.Sprintf("kisui update: could not look for a newer version: %s", reason),
	})
}
