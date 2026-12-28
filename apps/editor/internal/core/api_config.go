package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"

// The settings.
type (
	// Config is the merged configuration.
	Config = config.Config
	// ConfigEditor is its [editor].
	ConfigEditor = config.Editor
	// ConfigSearch is its [search].
	ConfigSearch = config.Search
	// ConfigKeys is its [keys.*].
	ConfigKeys = config.Keys
	// ConfigPR is its [pr].
	ConfigPR = config.PR
	// ConfigError is what LoadConfig returns when a configuration file has mistakes.
	ConfigError = config.Error
	// ConfigOptions is what the build decides about the settings.
	ConfigOptions = config.Options
)

// The settings that only a UI reads.
type (
	// ConfigSection is the part of config.toml that is a UI's own.
	ConfigSection = config.Section
	// ConfigValue is what a section reads from a file.
	ConfigValue = config.Value
	// ConfigField is what a setting must be (ConfigSection.Schema).
	ConfigField = config.Field
)

// LoadConfig merges the built-in defaults, the user's settings and those of
// the project at root.
func LoadConfig(root string, o ConfigOptions) (*Config, error) { return config.Load(root, o) }

// UserConfigDir returns the user's own configuration directory.
func UserConfigDir(o ConfigOptions) (string, bool) { return config.UserDir(o) }

// ConfigString is a setting that is a text.
func ConfigString() ConfigField { return config.String() }

// ConfigBool is a setting that is true or false.
func ConfigBool() ConfigField { return config.Bool() }

// ConfigTable is a table with the keys of sub.
func ConfigTable(sub map[string]ConfigField) ConfigField { return config.Table(sub) }
