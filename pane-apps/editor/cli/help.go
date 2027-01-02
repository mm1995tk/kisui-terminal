package cli

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/launch"
)

// printVersion prints the version for --version.
func printVersion() {
	fmt.Println("shijimi " + launch.Version())
}

// printHelp prints the usage for --help, in the language dict is set to.
func printHelp() {
	fmt.Println(dict.Current().HelpUsage())
	fmt.Println(dict.Current().HelpSingleFile1())
	fmt.Println(dict.Current().HelpSingleFile2())
	fmt.Println(dict.Current().HelpSingleFile3())
	fmt.Println(dict.Current().HelpPreview())
	fmt.Println(dict.Current().HelpDashDash())
	fmt.Println(dict.Current().HelpTUI())
	fmt.Println("       shj diff [path]")
	fmt.Println(dict.Current().HelpExec())
	fmt.Println(dict.Current().HelpPoint())
	fmt.Println(dict.Current().HelpTour())
	fmt.Println(dict.Current().HelpMark())
	fmt.Println(dict.Current().HelpSkill())
	fmt.Println("       shj -v, --version")
	fmt.Println(dict.Current().HelpSubcommandsBefore() + core.EnvSocket + dict.Current().HelpSubcommandsAfter())
	fmt.Println(dict.Current().HelpSameName())
}
