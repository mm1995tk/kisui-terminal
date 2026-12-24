package start

import (
	"errors"
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/cli"
	tuicfg "github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/config"
)

// Build is what the core is told about this build: the user's
// configuration directory and the defaults that follow the release channel,
// and the version the status line and the agent show. The core reads nothing
// of the build itself.
func Build() core.Build {
	return core.Build{
		Config:  ConfigOptions(),
		Version: cli.Label(),
	}
}

// ConfigOptions is what the configuration is told about this build: the
// directory, and the settings of the UIs (with the keys of kisui-terminal,
// which reads the same file; all are accepted in every file).
func ConfigOptions() core.ConfigOptions {
	return core.ConfigOptions{
		DirSuffix: cli.Suffix(),
		Sections:  []core.ConfigSection{cli.Section, tuicfg.Section(cli.IsNightly())},
		NoProject: false,
	}
}

// ErrText is err for a terminal: a *core.ConfigError gets a heading with
// its count.
func ErrText(err error) string {
	if ce, ok := errors.AsType[*core.ConfigError](err); ok {
		return fmt.Sprintf(cli.T("config.err.head"), len(ce.Problems)) + "\n" + cli.ErrText(ce)
	}
	return cli.ErrText(err)
}
