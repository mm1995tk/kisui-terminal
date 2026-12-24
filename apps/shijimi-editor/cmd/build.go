package cmd

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/cli"
	tuicfg "github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/config"
)

// coreBuild is what the core is told about this build: the user's
// configuration directory and the defaults that follow the release channel,
// and the version the status line and the agent show. The core reads nothing
// of the build itself.
func coreBuild() core.Build {
	return core.Build{
		Config:  configOptions(),
		Version: cli.Label(),
	}
}

// configOptions is what the configuration is told about this build: the
// directory, and the settings of the UIs (with the keys of kisui-terminal,
// which reads the same file; all are accepted in every file).
func configOptions() core.ConfigOptions {
	return core.ConfigOptions{
		DirSuffix: cli.Suffix(),
		Sections:  []core.ConfigSection{cli.Section, tuicfg.Section(cli.IsNightly())},
		NoProject: false,
	}
}
