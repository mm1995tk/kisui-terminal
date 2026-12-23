package i18n

// This file has the strings about the recording that arecord stands in for.

import "fmt"

// HelpArecord is the line of "kisui arecord" in the list of commands of
// "kisui --help".
func (d Dictionary) HelpArecord() string {
	return d.pick({
		ja: "ウィンドウの動くコンピュータのマイクで、arecord と同じように録音する（kisui-terminal のペインの中で。Claude Code の /voice のため）",
		en: "Record from the microphone of the computer the window runs on, as arecord does (in a pane of kisui-terminal; for Claude Code's /voice)",
	})
}

// ArecordFormat is the reason, on stderr after "arecord: ", when "kisui
// arecord" is asked for a format of sound other than the one it records.
func (d Dictionary) ArecordFormat() string {
	return d.pick({
		ja: "-f S16_LE -r 16000 -c 1 -t raw だけに対応しています",
		en: "only -f S16_LE -r 16000 -c 1 -t raw is supported",
	})
}

// ArecordFailed is on stderr, after "arecord: ", when "kisui arecord" could
// not record from the microphone.
func (d Dictionary) ArecordFailed(err error) string {
	return d.pick({
		ja: fmt.Sprintf("録音できません: %s", err),
		en: fmt.Sprintf("cannot record: %s", err),
	})
}
