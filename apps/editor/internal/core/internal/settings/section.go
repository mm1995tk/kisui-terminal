package settings

import "github.com/mm1995tk/kisui-terminal/support/config"

// Section is the part of config.toml that is not the core's: a UI reads its
// own keys (the language of its text, ...) from the same files. The
// core does not know what a section holds. It reads the keys together with its
// own (a key that no one reads is a warning), in the order it applies the files,
// and keeps the value in the Config for the UI to read (Config.Value).
type Section struct {
	// Name identifies the section in Config.Value.
	Name string
	// New returns the section's value with its defaults, and the keys that fill
	// it. A table that the core has too ("editor") may have keys of both: each
	// key has one reader.
	New func() (value any, keys config.Bound)
}

// Value returns what the section of that name read, or nil when the section
// was not registered (Options.Sections).
func (c *Config) Value(name string) any {
	if c == nil {
		return nil
	}
	return c.values[name]
}

// SetValue puts v as the section's value, for a Config made by hand (tests).
func (c *Config) SetValue(name string, v any) {
	if c.values == nil {
		c.values = map[string]any{}
	}
	c.values[name] = v
}

// readSections makes a value for each section. keys fill them.
func readSections(secs []Section) (keys config.Bound, values map[string]any) {
	values = make(map[string]any, len(secs))
	for _, s := range secs {
		v, ks := s.New()
		values[s.Name] = v
		keys = append(keys, ks...)
	}
	return keys, values
}
