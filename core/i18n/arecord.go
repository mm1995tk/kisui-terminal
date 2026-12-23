package i18n

// This file has the strings about the recording that arecord stands in for.

import "fmt"

func (d Dictionary) HelpArecord() string {
	return d.pick({
		ja: "ウィンドウの動くコンピュータのマイクで、arecord と同じように録音する（kisui-terminal のペインの中で。Claude Code の /voice のため）",
		en: "Record from the microphone of the computer the window runs on, as arecord does (in a pane of kisui-terminal; for Claude Code's /voice)",
	})
}

func (d Dictionary) ArecordFormat() string {
	return d.pick({
		ja: "-f S16_LE -r 16000 -c 1 -t raw だけに対応しています",
		en: "only -f S16_LE -r 16000 -c 1 -t raw is supported",
	})
}

func (d Dictionary) ArecordFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("録音できません: %s", err),
		en: fmt.Sprintf("cannot record: %s", err),
	})
}
