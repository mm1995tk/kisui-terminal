package main

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli"
)

// help is the text of --help.
func help() string {
	text := cli.Text()
	return strings.Join([]string{
		text.HelpUsage(),
		text.HelpSingleFile1(),
		text.HelpSingleFile2(),
		text.HelpSingleFile3(),
		text.HelpPreview(),
		text.HelpDashDash(),
		text.HelpTUI(),
		"       shj diff [path]",
		text.HelpExec(),
		text.HelpPoint(),
		text.HelpTour(),
		text.HelpMark(),
		text.HelpSkill(),
		"       shj -v, --version",
		text.HelpSubcommandsBefore() + cli.EnvSocket + text.HelpSubcommandsAfter(),
		text.HelpSameName(),
	}, "\n")
}
