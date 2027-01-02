// Package launch is what every way of starting the editor shares, the command
// (package cli) and the App in a pane of kisui-terminal (package backend): the
// arguments of a start (Parse), what the core is told about the build (Build),
// what listens for others while an editor runs (Listen), and the setting that the
// UIs share and the core does not read, the language of the UI text (Settings).
// How things look that the core draws with, such as line numbers and the theme,
// are the core's own settings: core.Config.
package launch

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

// Name is the name of Section in core.Config.Value.
const Name = "ui"

// Settings are the shared settings of config.toml.
type Settings struct {
	// UILanguage is the language of the UI text. It is set by ui-language in
	// config.toml.
	UILanguage dict.Lang
}

// Default is the settings of a config that says nothing.
func Default() *Settings {
	settings := Settings{UILanguage: dict.Default}
	return &settings
}

// keys are the keys of config.toml that Settings are read from.
var keys = config.Of(
	config.At("ui-language", func(s *Settings) *dict.Lang { return &s.UILanguage }, config.Then(config.Text, uiLanguage)),
)

func uiLanguage(code string) (dict.Lang, error) {
	lang, ok := dict.ParseLang(code)
	if !ok {
		return lang, config.NotOneOf{Values: []string{string(dict.En), string(dict.Ja)}}
	}
	return lang, nil
}

// Section is how the core reads Settings together with its own. ConfigOptions
// registers it, and Of gives the value.
var Section = core.ConfigSection{
	Name: Name,
	New: func() (any, config.Bound) {
		s := Default()
		return s, keys.On(s)
	},
}

// Of is the shared settings of c: the defaults when c did not read them
// (a nil Config, or one made by hand).
func Of(c *core.Config) *Settings {
	if s, ok := c.Value(Name).(*Settings); ok {
		return s
	}
	s := Default()
	if c != nil {
		c.SetValue(Name, s)
	}
	return s
}
