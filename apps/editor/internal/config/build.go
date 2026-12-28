package config

import (
	"errors"
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/config/tui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/i18n"
)

// Build is what the core is told about this build: the user's
// configuration directory and the defaults that follow the release channel,
// and the version the status line and the agent show. The core reads nothing
// of the build itself.
func Build() core.Build {
	return core.Build{
		Config:  ConfigOptions(),
		Version: buildinfo.Label(),
	}
}

// ConfigOptions is what the configuration is told about this build: the
// directory, and the settings of the UIs (with the keys of kisui-terminal,
// which reads the same file; all are accepted in every file).
func ConfigOptions() core.ConfigOptions {
	return core.ConfigOptions{
		DirSuffix: buildinfo.Suffix(),
		Sections:  []core.ConfigSection{Section, tui.Section(buildinfo.IsNightly())},
		NoProject: false,
	}
}

// SetLangFrom selects the UI language that cfg names. It is also right for a
// cfg that Load returned with a mistake: the settings that did read give the
// language the mistakes are reported in.
func SetLangFrom(cfg *core.Config) { i18n.SetLang(Of(cfg).UILanguage) }

// ErrText is err for a terminal: a *core.ConfigError gets a heading with
// its count.
func ErrText(err error) string {
	if ce, ok := errors.AsType[*core.ConfigError](err); ok {
		return fmt.Sprintf(i18n.T("config.err.head"), len(ce.Problems)) + "\n" + i18n.ErrText(ce)
	}
	return i18n.ErrText(err)
}
