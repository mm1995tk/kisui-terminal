// Package settings loads shijimi settings. Language and language-server
// definitions use a format compatible with Helix's languages.toml, so an
// existing Helix `languages.toml` works when copied to `~/.config/shijimi-editor/`.
package settings

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/support/config"
)

// Server describes how to start a language server.
type Server struct {
	Name    string
	Command string
	Args    []string
	Env     map[string]string
	Config  any // sent as initializationOptions and workspace/configuration
	// Customized is whether a languages.toml other than the built-in one (the
	// user's directory or the project's .shijimi-editor/, a .local.toml too)
	// has the server's table, whatever it sets there; a key the project may not
	// set counts too. A TypeScript language whose server is customized does not
	// switch to tsgo by itself (internal/core/internal/external/lsp/tsgo.go).
	Customized bool
	// CommandChosen is whether the user's own directory set the command. The
	// command of tsgo is then used as it is, not looked for (internal/core/internal/external/lsp/tsgo.go).
	CommandChosen bool
}

// Language describes one language and the servers used for it.
type Language struct {
	Name       string
	LanguageID string
	FileTypes  []string // extensions or file names
	Globs      []string
	Roots      []string
	Servers    []string
	// ServersChosen is whether a languages.toml other than the built-in one
	// set language-servers. Only the built-in choice of servers switches to
	// tsgo by itself (internal/core/internal/external/lsp/tsgo.go).
	ServersChosen bool
	// TabWidth is how many columns a tab takes, and how many spaces one level of
	// indentation is where IndentUnit says nothing; 0 when it is not set.
	TabWidth int
	// IndentUnit is one level of indentation, "" when it is not set. The built-in
	// languages.toml sets none, so that a file written with tabs keeps them.
	IndentUnit string
	// Formatter, when set, is what :fmt runs instead of the language server.
	Formatter *Formatter
}

// Formatter is an external command that formats a buffer over stdin/stdout
// (Helix's `formatter = { command, args }`). "%{buffer_name}" in Args is
// replaced with the file path relative to the project root.
type Formatter struct {
	Command string
	Args    []string
}

// Editor holds editor settings (subset of Helix's config.toml [editor]).
type Editor struct {
	// AutoSave mirrors Helix's [editor.auto-save.after-delay]; unlike Helix
	// it is enabled by default with a 1 second timeout.
	AutoSave      bool
	AutoSaveDelay time.Duration
	// WatchFiles reloads open files that another process (an AI agent, git)
	// changed on disk. Default true.
	WatchFiles bool

	// MermaidCommand renders a mermaid diagram to a PNG for the Markdown
	// preview. {in} and {out} are replaced by file paths; run through `sh -c`.
	// Empty disables diagram rendering (the source is shown instead).
	MermaidCommand string

	// LineNumber is "absolute" (default) or "relative".
	LineNumber string
	// FileIcons shows Nerd Font icons in the file tree and the copy icon of the
	// title row (a word without it). Default true.
	FileIcons bool
	// MouseHover shows the LSP hover when the pointer rests on a word in the
	// editor. Default true.
	MouseHover bool
	// IndentGuides draws a faint vertical line at each indent level in the
	// editor ([editor.indent-guides] render). Default true.
	IndentGuides bool
	// Theme is the theme name; "" is the default theme.
	Theme string
}

// Search holds default globs for project-wide search (`:grep`).
type Search struct {
	Exclude []string
	Include []string
}

// Keys holds the key bindings of config.toml's [keys.normal], [keys.insert]
// and [keys.select]: Helix-style key names mapped to a command name
// ("move_char_left") or a ":" command (":write"). It is read only from the
// user's own config directory, never from a project: a ":sh ..." binding in a cloned
// repository's config would run a program the user never chose.
type Keys struct {
	Normal map[string]string
	Insert map[string]string
	Select map[string]string
}

// PR is how the editor reaches pull requests ([pr]). Like Keys, it is read
// only from the user's own config directory: it chooses the command the
// editor runs for a server (gh, glab, tea).
type PR struct {
	// Hosts says what kind of server a host of a remote URL is, for the hosts
	// whose kind the name does not tell: the host as the URL has it (lower
	// case, without the port) to one of PRHostKinds.
	Hosts map[string]string
}

// PRHostKinds are the kinds of server a host can be in [pr.hosts]. Forgejo
// and Gitea are reached the same way; either name does for either.
var PRHostKinds = []string{"github", "gitlab", "forgejo", "gitea"}

// Config is the merged configuration.
type Config struct {
	Editor    Editor
	Keys      Keys
	Search    Search
	PR        PR
	Languages map[string]*Language
	Servers   map[string]*Server
	Sources   []string // files that were loaded, for display
	// Warnings are the keys the files have and this version does not read. They
	// are ignored, so that a file written for a newer version still loads; the
	// UI shows them after it has started.
	Warnings []Problem

	// values are what the sections of Options.Sections read, by name.
	values map[string]any
}

// Load merges built-in defaults, the user's `~/.config/shijimi-editor/`
// (`~/.config/shijimi-editor-nightly/` for a nightly build, see Options and UserDir), and
// the project's `.shijimi-editor/` directory (later ones win). Helix's own config
// directories are not read. In each directory `config.local.toml` is applied
// after `config.toml`, and `languages.local.toml` after `languages.toml`: the
// local files hold what one person changes on one machine (the home-manager
// module writes a read-only `config.toml`, and a project's files are shared
// through git), and they are merged the same way the directories are.
//
// A mistake in a file (TOML syntax, a value of the wrong type) is an *Error that lists every mistake with its file, line
// and reason. A key that is not read is not a mistake: it is ignored and listed
// in Config.Warnings, so that a file written for a newer version loads. The Config returned with it is
// still usable for what it needs before it reports (the UI language), but the
// caller must not run with it.
func Load(root string, o Options) (*Config, error) {
	config2 := Config{
		Editor: Editor{
			AutoSave:       true,
			AutoSaveDelay:  time.Second,
			WatchFiles:     true,
			LineNumber:     "absolute",
			FileIcons:      true,
			MouseHover:     true,
			IndentGuides:   true,
			MermaidCommand: "mmdc -q -i {in} -o {out} -b transparent -s 2",
			Theme:          "",
		},
		Languages: map[string]*Language{},
		Servers:   map[string]*Server{},
		Keys:      Keys{Normal: nil, Insert: nil, Select: nil},
		Search:    Search{Exclude: nil, Include: nil},
		PR:        PR{Hosts: nil},
		Sources:   nil,
		Warnings:  nil,
		values:    nil,
	}
	c := &config2
	sections, values := readSections(o.Sections)
	c.values = values
	var probs []Problem
	c.mergeLanguages(builtinLanguages(), true)

	// user marks the user's own directory, the only one the user-only settings are read from.
	type configDir struct {
		path string
		user bool
	}
	// the files of a directory, in the order they are applied: a .local.toml after the .toml of the same name
	files := []struct {
		name   string
		config bool // config.*, otherwise languages.*
	}{
		{name: "config.toml", config: true},
		{name: "config.local.toml", config: true},
		{name: "languages.toml", config: false},
		{name: "languages.local.toml", config: false},
	}
	var dirs []configDir
	if d, ok := UserDir(o); ok {
		dirs = append(dirs, configDir{path: d, user: true})
	}

	if !o.NoProject {
		dirs = append(dirs, configDir{path: filepath.Join(root, ".shijimi-editor"), user: false})
	}
	for _, dir := range dirs {
		for _, f := range files {
			path := filepath.Join(dir.path, f.name)
			file, err := config.Load(path)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				probs = append(probs, unread(path, err))
				continue
			}
			c.Sources = append(c.Sources, path)
			if f.config {
				keys := append(configKeys(dir.user).On(c), sections...)
				probs = append(probs, problemsOf(path, keys.Fill(file))...)
				continue
			}
			var langs languagesFile
			probs = append(probs, problemsOf(path, languagesKeys(dir.user).On(&langs).Fill(file))...)
			c.mergeLanguages(langs, false)
		}
	}
	var errs []Problem
	for _, p := range probs {
		if p.Warning {
			c.Warnings = append(c.Warnings, p)
		} else {
			errs = append(errs, p)
		}
	}
	if len(errs) > 0 {
		error2 := Error{Problems: errs}
		return c, &error2
	}
	return c, nil
}

// UserDir returns the user's own configuration directory, such as
// ~/.config/shijimi-editor, for messages that tell where to write a setting.
//
// A nightly build that has no `shijimi-editor-nightly` directory reads
// `shijimi-editor`; creating the directory makes the two builds independent.
// The directory is under ~/.config on macOS too, unlike os.UserConfigDir, so
// that it matches Helix and the files the home-manager module writes with
// xdg.configFile.
func UserDir(o Options) (string, bool) { return config.Dir("shijimi-editor", o.DirSuffix) }

// builtinLanguages is the built-in languages.toml. It is part of the program: a
// mistake in it is a bug.
func builtinLanguages() languagesFile {
	var langs languagesFile
	file, err := config.Parse(defaultLanguages)
	if err != nil {
		panic(err)
	}
	if ps := languagesKeys(true).On(&langs).Fill(file); len(ps) > 0 {
		panic(ps[0].Err)
	}
	return langs
}

// mergeConfig merges a language server's config key by key; values in over
// win. Nested tables are merged recursively, and anything else (including
// arrays) is replaced.
func mergeConfig(base, over any) any {
	b, ok1 := base.(map[string]any)
	o, ok2 := over.(map[string]any)
	if !ok1 || !ok2 {
		return over
	}
	out := make(map[string]any, len(b)+len(o))
	maps.Copy(out, b)
	for k, v := range o {
		if old, ok := out[k]; ok {
			out[k] = mergeConfig(old, v)
		} else {
			out[k] = v
		}
	}
	return out
}

// mergeLanguages applies a languages.toml. builtin is whether it is the built-in
// one.
func (c *Config) mergeLanguages(f languagesFile, builtin bool) {
	for name, t := range f.servers {
		s := c.Servers[name]
		if s == nil {
			server := Server{
				Name:          name,
				Command:       "",
				Args:          nil,
				Env:           nil,
				Config:        nil,
				Customized:    false,
				CommandChosen: false,
			}
			s = &server
			c.Servers[name] = s
		}
		if !builtin {
			s.Customized = true
		}
		if t.command != nil {
			s.Command = *t.command
			s.CommandChosen = !builtin
		}
		if t.args != nil {
			s.Args = *t.args
		}
		if t.env != nil {
			s.Env = *t.env
		}
		if t.config != nil {
			s.Config = mergeConfig(s.Config, *t.config)
		}
	}
	for _, t := range f.languages {
		l := c.Languages[t.name]
		if l == nil {
			language := Language{
				Name:          t.name,
				LanguageID:    "",
				FileTypes:     nil,
				Globs:         nil,
				Roots:         nil,
				Servers:       nil,
				ServersChosen: false,
				TabWidth:      0,
				IndentUnit:    "",
				Formatter:     nil,
			}
			l = &language
			c.Languages[t.name] = l
		}
		if t.languageID != nil {
			l.LanguageID = *t.languageID
		}
		if t.fileTypes != nil {
			l.FileTypes, l.Globs = nil, nil
			for _, ft := range *t.fileTypes {
				switch {
				case ft.glob != nil:
					l.Globs = append(l.Globs, *ft.glob)
				case ft.name != nil:
					l.FileTypes = append(l.FileTypes, *ft.name)
				}
			}
		}
		if t.roots != nil {
			l.Roots = *t.roots
		}
		if t.servers != nil {
			l.Servers = nil
			l.ServersChosen = !builtin
			for _, s := range *t.servers {
				if s.name != nil {
					l.Servers = append(l.Servers, *s.name)
				}
			}
		}
		if t.formatter != nil && t.formatter.Command != "" {
			l.Formatter = t.formatter
		}
		l.indentAs(t)
	}
}

// indentAs takes the indent of l from t. A width and a unit of spaces are one setting: the
// one that t says replaces the other one of an earlier file.
func (l *Language) indentAs(t languageTable) {
	if t.tabWidth != nil {
		l.TabWidth = *t.tabWidth
		if l.IndentUnit != "\t" {
			l.IndentUnit = ""
		}
	}
	if t.indentUnit != nil {
		l.IndentUnit = *t.indentUnit
		if n := strings.Count(l.IndentUnit, " "); t.tabWidth == nil && n > 0 && n == len(l.IndentUnit) {
			l.TabWidth = n
		}
	}
}

// LanguageFor returns the language for a file path, or nil.
func (c *Config) LanguageFor(path string) *Language {
	base := filepath.Base(path)
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	names := make([]string, 0, len(c.Languages))
	for n := range c.Languages {
		names = append(names, n)
	}
	sort.Strings(names)
	// exact file names beat extensions
	for _, n := range names {
		if slices.Contains(c.Languages[n].FileTypes, base) {
			return c.Languages[n]
		}
	}
	for _, n := range names {
		l := c.Languages[n]
		for _, ft := range l.FileTypes {
			if ft == ext && ext != "" {
				return l
			}
		}
		for _, g := range l.Globs {
			if ok, _ := filepath.Match(g, base); ok {
				return l
			}
			if ok, _ := filepath.Match(g, path); ok {
				return l
			}
		}
	}
	return nil
}

// ID is the LSP languageId.
func (l *Language) ID() string {
	if l.LanguageID != "" {
		return l.LanguageID
	}
	return l.Name
}

// FindRoot is the folder a server for file starts in: the nearest one above
// file, no further up than workspace, that has the first of the language's root
// markers. Only when there is none with it does the next marker count, so that
// a marker of a whole project (Cargo.lock, go.work) wins over one of a part of
// it that is nearer (Cargo.toml, go.mod), and the parts share one server. It is
// workspace when no marker is found.
func (l *Language) FindRoot(file, workspace string) string {
	for _, m := range l.Roots {
		for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, m)); err == nil {
				return dir
			}
			if dir == workspace || dir == filepath.Dir(dir) {
				break
			}
		}
	}
	return workspace
}

// defaultLanguages mirrors a small part of Helix's built-in languages.toml.
const defaultLanguages = `
[language-server.gopls]
command = "gopls"
config = { semanticTokens = true }

[language-server.rust-analyzer]
command = "rust-analyzer"

[language-server.typescript-language-server]
command = "typescript-language-server"
args = ["--stdio"]

# TypeScript 7 (the Go port). Its command is looked for (internal/core/internal/external/lsp/tsgo.go): tsgo,
# then a tsc of version 7 or later.
[language-server.tsgo]
command = "tsgo"
args = ["--lsp", "--stdio"]

[language-server.pylsp]
command = "pylsp"

[language-server.clangd]
command = "clangd"

[language-server.nil]
command = "nil"

[language-server.haskell-language-server]
command = "haskell-language-server-wrapper"
args = ["--lsp"]

[language-server.lua-language-server]
command = "lua-language-server"

[language-server.bash-language-server]
command = "bash-language-server"
args = ["start"]

[language-server.zls]
command = "zls"

[language-server.taplo]
command = "taplo"
args = ["lsp", "stdio"]

[language-server.yaml-language-server]
command = "yaml-language-server"
args = ["--stdio"]

[language-server.vscode-json-language-server]
command = "vscode-json-language-server"
args = ["--stdio"]

[[language]]
name = "go"
file-types = ["go"]
roots = ["go.work", "go.mod"]
language-servers = ["gopls"]

[[language]]
name = "rust"
file-types = ["rs"]
roots = ["Cargo.lock", "Cargo.toml"]
language-servers = ["rust-analyzer"]

[[language]]
name = "typescript"
file-types = ["ts", "mts", "cts"]
indent = { tab-width = 2 }
roots = ["package.json", "tsconfig.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "tsx"
language-id = "typescriptreact"
file-types = ["tsx"]
indent = { tab-width = 2 }
roots = ["package.json", "tsconfig.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "javascript"
file-types = ["js", "mjs", "cjs"]
indent = { tab-width = 2 }
roots = ["package.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "jsx"
language-id = "javascriptreact"
file-types = ["jsx"]
indent = { tab-width = 2 }
roots = ["package.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "python"
file-types = ["py", "pyi"]
roots = ["pyproject.toml", "setup.py", "requirements.txt"]
language-servers = ["pylsp"]

[[language]]
name = "c"
file-types = ["c", "h"]
roots = ["compile_commands.json", ".clangd"]
language-servers = ["clangd"]

[[language]]
name = "cpp"
file-types = ["cpp", "cc", "cxx", "hpp", "hh", "hxx"]
roots = ["compile_commands.json", ".clangd"]
language-servers = ["clangd"]

# no language server: it is here for its indent
[[language]]
name = "css"
file-types = ["css"]
indent = { tab-width = 2 }

[[language]]
name = "nix"
file-types = ["nix"]
indent = { tab-width = 2 }
language-servers = ["nil"]

[[language]]
name = "haskell"
file-types = ["hs", "hs-boot"]
roots = ["stack.yaml", "cabal.project", "package.yaml", "hie.yaml"]
language-servers = ["haskell-language-server"]

[[language]]
name = "lua"
file-types = ["lua"]
roots = [".luarc.json", ".stylua.toml"]
language-servers = ["lua-language-server"]

[[language]]
name = "bash"
file-types = ["sh", "bash", "zsh"]
indent = { tab-width = 2 }
language-servers = ["bash-language-server"]

[[language]]
name = "zig"
file-types = ["zig"]
roots = ["build.zig"]
language-servers = ["zls"]

[[language]]
name = "toml"
file-types = ["toml"]
indent = { tab-width = 2 }
language-servers = ["taplo"]

[[language]]
name = "yaml"
file-types = ["yaml", "yml"]
indent = { tab-width = 2 }
language-servers = ["yaml-language-server"]

[[language]]
name = "json"
file-types = ["json", "jsonc"]
indent = { tab-width = 2 }
language-servers = ["vscode-json-language-server"]
`
