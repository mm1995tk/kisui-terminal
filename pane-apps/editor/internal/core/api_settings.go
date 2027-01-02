package core

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"

// The settings.
type (
	// Config is the merged configuration.
	Config = settings.Config
	// ConfigEditor is its [editor].
	ConfigEditor = settings.Editor
	// ConfigSearch is its [search].
	ConfigSearch = settings.Search
	// ConfigKeys is its [keys.*].
	ConfigKeys = settings.Keys
	// ConfigPR is its [pr].
	ConfigPR = settings.PR
	// ConfigError is what LoadConfig returns when a configuration file has mistakes.
	ConfigError = settings.Error
	// ConfigOptions is what the build decides about the settings.
	ConfigOptions = settings.Options
)

// ConfigSection is the part of config.toml that only a UI reads.
type ConfigSection = settings.Section

// LoadConfig merges the built-in defaults, the user's settings and those of
// the project at root.
func LoadConfig(root string, o ConfigOptions) (*Config, error) { return settings.Load(root, o) }

// UserConfigDir returns the user's own configuration directory.
func UserConfigDir(o ConfigOptions) (string, bool) { return settings.UserDir(o) }
