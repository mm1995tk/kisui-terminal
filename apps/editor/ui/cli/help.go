package cli

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
)

// printVersion prints the version for --version.
func printVersion() {
	fmt.Println("shijimi " + buildinfo.Label())
}

// printHelp prints the usage for --help, in the language i18n is set to.
func printHelp() {
	fmt.Println(i18n.T("help.usage"))
	fmt.Println(i18n.T("help.single1"))
	fmt.Println(i18n.T("help.single2"))
	fmt.Println(i18n.T("help.single3"))
	fmt.Println(i18n.T("help.preview"))
	fmt.Println(i18n.T("help.dashdash"))
	fmt.Println(i18n.T("help.tui"))
	fmt.Println("       shj diff [path]")
	fmt.Println(i18n.T("help.exec"))
	fmt.Println(i18n.T("help.point"))
	fmt.Println(i18n.T("help.tour"))
	fmt.Println(i18n.T("help.mark"))
	fmt.Println(i18n.T("help.skill"))
	fmt.Println("       shj -v, --version")
	fmt.Println(i18n.T("help.sub1") + core.EnvSocket + i18n.T("help.sub2"))
	fmt.Println(i18n.T("help.samename"))
}
