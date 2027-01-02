package settings

import (
	"maps"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

// configKeys is every setting of config.toml and config.local.toml. user is
// whether the file is in the user's own directory.
func configKeys(user bool) config.Keys[Config] {
	return append(config.Of(
		config.At("search.exclude", func(c *Config) *[]string { return &c.Search.Exclude }, globs),
		config.At("search.include", func(c *Config) *[]string { return &c.Search.Include }, globs),
		// [editor] theme comes after it, and wins when a file has both.
		config.At("theme", func(c *Config) *string { return &c.Editor.Theme }, config.Text),
		config.At("editor.theme", func(c *Config) *string { return &c.Editor.Theme }, config.Text),
		config.At("editor.watch-files", func(c *Config) *bool { return &c.Editor.WatchFiles }, config.Bool),
		config.At("editor.line-number", func(c *Config) *string { return &c.Editor.LineNumber }, config.Text),
		config.At("editor.file-icons", func(c *Config) *bool { return &c.Editor.FileIcons }, config.Bool),
		config.At("editor.mouse-hover", func(c *Config) *bool { return &c.Editor.MouseHover }, config.Bool),
		config.At("editor.indent-guides.render", func(c *Config) *bool { return &c.Editor.IndentGuides }, config.Bool),
		config.At("editor.auto-save.after-delay.enable", func(c *Config) *bool { return &c.Editor.AutoSave }, config.Bool),
		config.At("editor.auto-save.after-delay.timeout", func(c *Config) *time.Duration { return &c.Editor.AutoSaveDelay }, config.Then(config.Int, milliseconds)),
		// on-switch was what `kisui serve` did with the open files of a workspace that
		// switched folders. Nothing reads it now; it is still accepted so that a file
		// that has it keeps loading.
		config.Ignored[Config]("editor.auto-save.on-switch", config.OneOf("save", "discard")),
	), userConfigKeys(user)...)
}

// userConfigKeys are the settings that choose what the editor runs. A project
// must not choose it: in its file they are a mistake.
func userConfigKeys(user bool) config.Keys[Config] {
	if !user {
		return config.Of(
			config.Refused[Config]("editor.mermaid-command", userOnly()),
			config.Refused[Config]("keys", userOnly()),
			config.Refused[Config]("pr", userOnly()),
		)
	}
	return config.Of(
		config.At("editor.mermaid-command", func(c *Config) *string { return &c.Editor.MermaidCommand }, config.Text),
		boundKeys("keys.normal", func(k *Keys) *map[string]string { return &k.Normal }),
		boundKeys("keys.insert", func(k *Keys) *map[string]string { return &k.Insert }),
		boundKeys("keys.select", func(k *Keys) *map[string]string { return &k.Select }),
		config.With("pr.hosts", func(c *Config, hosts map[string]string) {
			lower := make(map[string]string, len(hosts))
			for host, kind := range hosts {
				lower[strings.ToLower(strings.TrimSpace(host))] = kind
			}
			c.PR.Hosts = over(c.PR.Hosts, lower)
		}, config.Map(config.KindStringMap, config.OneOf(PRHostKinds...))),
	)
}

// boundKeys is a table of [keys]: each key of it goes over the same key of the
// files before.
func boundKeys(name string, at func(*Keys) *map[string]string) config.Key[Config] {
	return config.With(name, func(c *Config, bound map[string]string) {
		m := at(&c.Keys)
		*m = over(*m, bound)
	}, config.Map(config.KindStringMap, config.Then(config.Text, trimmed)))
}

func trimmed(s string) (string, error) { return strings.TrimSpace(s), nil }

// over is base with the entries of m over it; nil when there are none.
func over(base, m map[string]string) map[string]string {
	if len(base)+len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(base)+len(m))
	maps.Copy(out, base)
	maps.Copy(out, m)
	return out
}

// globs is an array of strings, without the empty ones.
func globs(x any, at config.Place) ([]string, bool) {
	return config.Then(config.Texts, func(list []string) ([]string, error) {
		var out []string
		for _, s := range list {
			if s != "" {
				out = append(out, s)
			}
		}
		return out, nil
	})(x, at)
}

func milliseconds(n int64) (time.Duration, error) {
	if n <= 0 {
		return 0, mistake{reason: msg.T(dict.Dict.ConfigErrorPositive)}
	}
	return time.Duration(n) * time.Millisecond, nil
}

// mostTabWidth is the widest a tab can be, as in Helix.
const mostTabWidth = 16

func columns(n int64) (int, error) {
	if n < 1 || n > mostTabWidth {
		return 0, mistake{reason: msg.T2(dict.Dict.ConfigErrorBetween, 1, mostTabWidth)}
	}
	return int(n), nil
}

// languagesFile is what one languages.toml says.
type languagesFile struct {
	servers   map[string]serverTable
	languages []languageTable
}

// serverTable is a [language-server.<name>]; nil for a key it does not have.
type serverTable struct {
	command *string
	args    *[]string
	env     *map[string]string
	config  *any
}

// languageTable is a [[language]]; nil for a key it does not have.
type languageTable struct {
	name       string
	languageID *string
	fileTypes  *[]fileType
	roots      *[]string
	servers    *[]serverRef
	tabWidth   *int
	indentUnit *string
	formatter  *Formatter
}

// fileType is an item of file-types: a name, or { glob = "..." }.
type fileType struct {
	name *string
	glob *string
}

// serverRef is an item of language-servers: a name, or { name = "...", ... }.
type serverRef struct{ name *string }

// languagesKeys is every setting of languages.toml and languages.local.toml.
// user is whether the file may choose what runs (a server's command, args and
// environment, and a formatter): the user's own may. A project may still pick a
// server by name and set its config.
func languagesKeys(user bool) config.Keys[languagesFile] {
	server := config.Of(
		config.At("config", func(s *serverTable) **any { return &s.config }, config.Maybe(config.Any)),
	)
	language := config.Of(
		config.At("name", func(l *languageTable) *string { return &l.name }, config.Text),
		config.At("language-id", func(l *languageTable) **string { return &l.languageID }, config.Maybe(config.Text)),
		config.At("file-types", func(l *languageTable) **[]fileType { return &l.fileTypes }, config.Maybe(config.List(config.KindArray, textOr(
			func(s string) fileType { return fileType{name: &s, glob: nil} },
			config.At("glob", func(f *fileType) **string { return &f.glob }, config.Maybe(config.Text)),
		)))),
		config.At("roots", func(l *languageTable) **[]string { return &l.roots }, config.Maybe(config.Texts)),
		config.At("language-servers", func(l *languageTable) **[]serverRef { return &l.servers }, config.Maybe(config.List(config.KindArray, textOr(
			func(s string) serverRef { return serverRef{name: &s} },
			config.At("name", func(r *serverRef) **string { return &r.name }, config.Maybe(config.Text)),
			config.Ignored[serverRef]("only-features", config.Texts),
			config.Ignored[serverRef]("except-features", config.Texts),
		)))),
		config.At("indent.unit", func(l *languageTable) **string { return &l.indentUnit }, config.Maybe(config.Text)),
		config.At("indent.tab-width", func(l *languageTable) **int { return &l.tabWidth }, config.Maybe(config.Then(config.Int, columns))),
	)
	if user {
		server = append(server,
			config.At("command", func(s *serverTable) **string { return &s.command }, config.Maybe(config.Text)),
			config.At("args", func(s *serverTable) **[]string { return &s.args }, config.Maybe(config.Texts)),
			config.At("environment", func(s *serverTable) **map[string]string { return &s.env }, config.Maybe(config.Map(config.KindStringMap, config.Text))),
		)
		language = append(language, config.At("formatter", func(l *languageTable) **Formatter { return &l.formatter }, config.Maybe(config.Table(config.Of(
			config.At("command", func(f *Formatter) *string { return &f.Command }, config.Text),
			config.At("args", func(f *Formatter) *[]string { return &f.Args }, config.Texts),
		)))))
	} else {
		server = append(server,
			config.Refused[serverTable]("command", userOnly()),
			config.Refused[serverTable]("args", userOnly()),
			config.Refused[serverTable]("environment", userOnly()),
		)
		language = append(language, config.Refused[languageTable]("formatter", userOnly()))
	}
	return config.Of(
		config.At("language-server", func(f *languagesFile) *map[string]serverTable { return &f.servers }, config.Map(config.KindTable, config.Table(server))),
		config.At("language", func(f *languagesFile) *[]languageTable { return &f.languages }, config.List(config.KindTables, config.Table(language, "name"))),
	)
}

// textOr is a string, which text turns into a V, or a table with keys.
func textOr[V any](text func(string) V, keys ...config.Key[V]) config.Read[V] {
	table := config.Table(config.Of(keys...))
	return func(x any, at config.Place) (V, bool) {
		switch x := x.(type) {
		case string:
			return text(x), true
		case map[string]any:
			return table(x, at)
		}
		at.Wrong(config.WrongType{Want: config.KindStringOrTable, Got: x})
		var none V
		return none, false
	}
}
