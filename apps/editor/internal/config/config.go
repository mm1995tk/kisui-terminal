// Package config holds the setting that the UIs share and the
// core does not read: the language of the UI text. (How things look that the
// core draws with, such as line numbers and the theme, are the core's own
// settings: core.Config.) A UI registers Section in core.ConfigOptions.Sections
// and reads the value with Of.
//
// It is also where the core is told about the build and the settings of the UIs
// (Build): each way of starting the editor hands the same to the core.
package config

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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

// Section is what the UI registers in core.ConfigOptions.Sections.
var Section = core.ConfigSection{
	Name: Name,
	Schema: map[string]core.ConfigField{
		"ui-language": core.ConfigString().Check(checkUILanguage),
	},
	New: func() core.ConfigValue { return Default() },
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

// Merge reads the shared keys of a decoded config.toml or config.local.toml.
func (s *Settings) Merge(raw map[string]any, user bool) {
	v, _ := raw["ui-language"].(string)
	if lang, ok := dict.ParseLang(v); ok {
		s.UILanguage = lang
	}
}

func checkUILanguage(v any) core.Msg {
	s, _ := v.(string)
	if _, ok := dict.ParseLang(s); !ok {
		return core.MsgT1(dict.Dict.ConfigErrorOneOf, string(dict.En+", "+dict.Ja))
	}
	return core.MsgS("")
}
