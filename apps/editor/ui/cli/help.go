package cli

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// printVersion prints the version for --version.
func printVersion() {
	fmt.Println("shijimi " + buildinfo.Label())
}

// printHelp prints the usage for --help, in the language dict is set to.
func printHelp() {
	fmt.Println(dict.T("help.usage"))
	fmt.Println(dict.T("help.single1"))
	fmt.Println(dict.T("help.single2"))
	fmt.Println(dict.T("help.single3"))
	fmt.Println(dict.T("help.preview"))
	fmt.Println(dict.T("help.dashdash"))
	fmt.Println(dict.T("help.tui"))
	fmt.Println("       shj diff [path]")
	fmt.Println(dict.T("help.exec"))
	fmt.Println(dict.T("help.point"))
	fmt.Println(dict.T("help.tour"))
	fmt.Println(dict.T("help.mark"))
	fmt.Println(dict.T("help.skill"))
	fmt.Println("       shj -v, --version")
	fmt.Println(dict.T("help.sub1") + core.EnvSocket + dict.T("help.sub2"))
	fmt.Println(dict.T("help.samename"))
}
