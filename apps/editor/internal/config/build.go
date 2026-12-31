package config

import (
	"errors"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/buildinfo"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	build "github.com/mm1995tk/kisui-terminal/support/buildinfo"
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
// directory, and the settings the UIs share.
func ConfigOptions() core.ConfigOptions {
	return core.ConfigOptions{
		DirSuffix: build.Suffix(),
		Sections:  []core.ConfigSection{Section},
		NoProject: false,
	}
}

// SetLangFrom selects the UI language that cfg names. It is also right for a
// cfg that Load returned with a mistake: the settings that did read give the
// language the mistakes are reported in.
func SetLangFrom(cfg *core.Config) { dict.SetLang(Of(cfg).UILanguage) }

// ErrText is err for a terminal: a *core.ConfigError gets a heading with
// its count.
func ErrText(err error) string {
	if ce, ok := errors.AsType[*core.ConfigError](err); ok {
		return dict.Current().ConfigErrorHead(len(ce.Problems)) + "\n" + ce.Error()
	}
	return err.Error()
}
