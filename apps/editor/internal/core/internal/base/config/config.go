// Package config loads shijimi settings. Language and language-server
// definitions use a format compatible with Helix's languages.toml, so an
// existing Helix `languages.toml` works when copied to `~/.config/shijimi-editor/`.
package config

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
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
	IndentUnit    string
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
	values map[string]Value
}

// Load merges built-in defaults, the user's `~/.config/shijimi-editor/`
// (`~/.config/shijimi-editor-nightly/` for a nightly build, see Options and userDir), and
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
	schema, values := withSections(o.Sections)
	c.values = values
	var probs []Problem
	if err := c.mergeLanguages(defaultLanguages); err != nil {
		// the built-in table is part of the program; a mistake in it is a bug
		panic(err)
	}

	// user marks the user's own directory, the only one the user-only settings are read from.
	type configDir struct {
		path string
		user bool
	}
	// the files of a directory, in the order they are applied: a .local.toml after the .toml of the same name
	files := []struct {
		name   string
		schema map[string]field
		config bool // config.*, otherwise languages.*
	}{
		{name: "config.toml", schema: schema, config: true},
		{name: "config.local.toml", schema: schema, config: true},
		{name: "languages.toml", schema: languagesSchema, config: false},
		{name: "languages.local.toml", schema: languagesSchema, config: false},
	}
	var dirs []configDir
	if d, ok := userConfigDir(); ok {
		dirs = append(dirs, configDir{path: userDir(d, o), user: true})
	}
	if !o.NoProject {
		dirs = append(dirs, configDir{path: filepath.Join(root, ".shijimi-editor"), user: false})
	}
	for _, dir := range dirs {
		for _, f := range files {
			path := filepath.Join(dir.path, f.name)
			raw, ps, ok := readTOML(path, f.schema, dir.user)
			probs = append(probs, ps...)
			if !ok {
				continue
			}
			if f.config {
				c.mergeConfigRaw(raw, dir.user)
				c.Sources = append(c.Sources, path)
			} else {
				c.mergeLanguagesRaw(raw, path, dir.user)
			}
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

// mergeConfigRaw applies a decoded config.toml or config.local.toml. user is whether
// it is from the user's own directory.
func (c *Config) mergeConfigRaw(raw map[string]any, user bool) {
	c.mergeEditorRaw(raw, user)
	for _, v := range c.values {
		v.Merge(raw, user)
	}
	if user {
		c.mergeKeysRaw(raw)
		c.mergePRRaw(raw)
	}
}

func (c *Config) mergePRRaw(raw map[string]any) {
	pr, _ := raw["pr"].(map[string]any)
	hosts, ok := pr["hosts"].(map[string]any)
	if !ok {
		return
	}
	for k, v := range hosts {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if c.PR.Hosts == nil {
			c.PR.Hosts = map[string]string{}
		}
		c.PR.Hosts[strings.ToLower(strings.TrimSpace(k))] = s
	}
}

// tomlPrefix is the place the decoder puts at the start of its messages.
var tomlPrefix = regexp.MustCompile(`^toml: (line \d+ ?)?(\(last key "[^"]*"\))?:? ?`)

// readTOML reads and checks a TOML file. found is false when the file does not
// exist or cannot be decoded; the problems are returned either way.
func readTOML(path string, schema map[string]field, user bool) (raw map[string]any, probs []Problem, found bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, false
		}
		return nil, []Problem{{
			File:    path,
			Reason:  msg.T1(dict.Dict.ConfigErrorRead, err.Error()),
			Line:    0,
			Key:     "",
			Warning: false,
		}}, false
	}
	if _, err := toml.Decode(string(data), &raw); err != nil {
		line, reason := 0, err.Error()
		if pe, ok := errors.AsType[toml.ParseError](err); ok {
			line = pe.Position.Line
			reason = pe.Message
			if reason == "" {
				reason = tomlPrefix.ReplaceAllString(err.Error(), "")
			}
			// The decoder counts the newline that ended the line as part of the
			// next one when it was not expected there.
			if line > 1 && strings.Contains(reason, `'\n'`) {
				line--
			}
		}
		p := Problem{
			File:    path,
			Reason:  msg.T1(dict.Dict.ConfigErrorSyntax, reason),
			Line:    line,
			Key:     "",
			Warning: false,
		}
		return nil, []Problem{p}, false
	}
	return raw, validate(raw, schema, path, string(data), user), true
}

// UserDir returns the user's own configuration directory, such as
// ~/.config/shijimi-editor, for messages that tell where to write a setting.
func UserDir(o Options) (string, bool) {
	d, ok := userConfigDir()
	if !ok {
		return "", false
	}
	return userDir(d, o), true
}

// userDir returns the user's own configuration directory under the config
// home: `shijimi-editor`, or `shijimi-editor-nightly` for a nightly build. A
// nightly build that has no `shijimi-editor-nightly` directory reads
// `shijimi-editor` instead, so that trying the nightly needs no copying of the
// settings; creating the directory makes the two builds independent.
func userDir(configHome string, o Options) string {
	d := filepath.Join(configHome, "shijimi-editor"+o.DirSuffix)
	if o.DirSuffix != "" {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			return filepath.Join(configHome, "shijimi-editor")
		}
	}
	return d
}

// userConfigDir returns $XDG_CONFIG_HOME, or ~/.config when it is unset or not
// an absolute path, on every OS. Unlike os.UserConfigDir it does not use ~/Library/Application
// Support on macOS, so it matches Helix and the files the home-manager module
// writes with xdg.configFile.
func userConfigDir() (string, bool) {
	if d := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(d) {
		return d, true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	return filepath.Join(home, ".config"), true
}

func (c *Config) mergeKeysRaw(raw map[string]any) {
	keys, ok := raw["keys"].(map[string]any)
	if !ok {
		return
	}
	for _, mode := range []string{"normal", "insert", "select"} {
		tbl, ok := keys[mode].(map[string]any)
		if !ok {
			continue
		}
		dst := &c.Keys.Normal
		switch mode {
		case "insert":
			dst = &c.Keys.Insert
		case "select":
			dst = &c.Keys.Select
		}
		for k, v := range tbl {
			s, ok := v.(string)
			if !ok {
				continue
			}
			if *dst == nil {
				*dst = map[string]string{}
			}
			(*dst)[k] = strings.TrimSpace(s)
		}
	}
}

// mayChooseCommands is whether raw may choose a command the editor runs
// (mermaid-command): only the user's own directory may.
func (c *Config) mergeEditorRaw(raw map[string]any, mayChooseCommands bool) {
	if sr, ok := raw["search"].(map[string]any); ok {
		if v, ok := sr["exclude"]; ok {
			c.Search.Exclude = stringList(v)
		}
		if v, ok := sr["include"]; ok {
			c.Search.Include = stringList(v)
		}
	}
	if v, ok := raw["theme"].(string); ok {
		c.Editor.Theme = v
	}
	ed, _ := raw["editor"].(map[string]any)
	if v, ok := ed["line-number"].(string); ok {
		c.Editor.LineNumber = v
	}
	if v, ok := ed["file-icons"].(bool); ok {
		c.Editor.FileIcons = v
	}
	if v, ok := ed["mouse-hover"].(bool); ok {
		c.Editor.MouseHover = v
	}
	if ig, ok := ed["indent-guides"].(map[string]any); ok {
		if v, ok := ig["render"].(bool); ok {
			c.Editor.IndentGuides = v
		}
	}
	if v, ok := ed["theme"].(string); ok {
		c.Editor.Theme = v
	}
	if v, ok := ed["mermaid-command"].(string); ok && mayChooseCommands {
		c.Editor.MermaidCommand = v
	}
	if v, ok := ed["watch-files"].(bool); ok {
		c.Editor.WatchFiles = v
	}
	if as, ok := ed["auto-save"].(map[string]any); ok {
		if ad, ok := as["after-delay"].(map[string]any); ok {
			if v, ok := ad["enable"].(bool); ok {
				c.Editor.AutoSave = v
			}
			if v, ok := ad["timeout"].(int64); ok && v > 0 {
				c.Editor.AutoSaveDelay = time.Duration(v) * time.Millisecond
			}
		}
	}
}

func stringList(v any) []string {
	list, _ := v.([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// mergeLanguages applies the built-in languages.toml.
func (c *Config) mergeLanguages(data string) error {
	var raw map[string]any
	if _, err := toml.Decode(data, &raw); err != nil {
		return err
	}
	c.mergeLanguagesRaw(raw, "", true)
	return nil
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

// mergeLanguagesRaw applies a decoded languages.toml. mayChooseCommands is
// whether it may choose what runs (a server's command, args and environment, and
// a formatter): the built-in one and the user's own directory may. source is
// the file's path, "" for the built-in one.
func (c *Config) mergeLanguagesRaw(raw map[string]any, source string, mayChooseCommands bool) {
	builtin := source == ""
	if !builtin {
		c.Sources = append(c.Sources, source)
	}
	if servers, ok := raw["language-server"].(map[string]any); ok {
		for name, v := range servers {
			m, _ := v.(map[string]any)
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
			if cmd, ok := m["command"].(string); ok && mayChooseCommands {
				s.Command = cmd
				s.CommandChosen = !builtin
			}
			if args, ok := m["args"]; ok && mayChooseCommands {
				s.Args = strings_(args)
			}
			if env, ok := m["environment"].(map[string]any); ok && mayChooseCommands {
				s.Env = map[string]string{}
				for k, v := range env {
					if sv, ok := v.(string); ok {
						s.Env[k] = sv
					}
				}
			}
			if cfg, ok := m["config"]; ok {
				s.Config = mergeConfig(s.Config, cfg)
			}
		}
	}
	langs, _ := asList(raw["language"])
	for _, item := range langs {
		m, _ := item.(map[string]any)
		name, _ := m["name"].(string)
		if name == "" {
			continue
		}
		l := c.Languages[name]
		if l == nil {
			language := Language{
				Name:          name,
				LanguageID:    "",
				FileTypes:     nil,
				Globs:         nil,
				Roots:         nil,
				Servers:       nil,
				ServersChosen: false,
				IndentUnit:    "",
				Formatter:     nil,
			}
			l = &language
			c.Languages[name] = l
		}
		if v, ok := m["language-id"].(string); ok {
			l.LanguageID = v
		}
		if v, ok := m["file-types"].([]any); ok {
			l.FileTypes, l.Globs = nil, nil
			for _, ft := range v {
				switch ft := ft.(type) {
				case string:
					l.FileTypes = append(l.FileTypes, ft)
				case map[string]any:
					if g, ok := ft["glob"].(string); ok {
						l.Globs = append(l.Globs, g)
					}
				}
			}
		}
		if v, ok := m["roots"]; ok {
			l.Roots = strings_(v)
		}
		if v, ok := m["language-servers"].([]any); ok {
			l.Servers = nil
			l.ServersChosen = !builtin
			for _, s := range v {
				switch s := s.(type) {
				case string:
					l.Servers = append(l.Servers, s)
				case map[string]any:
					if n, ok := s["name"].(string); ok {
						l.Servers = append(l.Servers, n)
					}
				}
			}
		}
		if f, ok := m["formatter"].(map[string]any); ok && mayChooseCommands {
			if cmd, _ := f["command"].(string); cmd != "" {
				formatter := Formatter{Command: cmd, Args: strings_(f["args"])}
				l.Formatter = &formatter
			}
		}
		if ind, ok := m["indent"].(map[string]any); ok {
			if u, ok := ind["unit"].(string); ok {
				l.IndentUnit = u
			}
		}
	}
}

func strings_(v any) []string {
	var out []string
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	case []string:
		out = v
	}
	return out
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

// FindRoot walks up from file looking for one of the language's root
// markers, stopping at workspace. It returns workspace when none is found.
func (l *Language) FindRoot(file, workspace string) string {
	dir := filepath.Dir(file)
	for {
		for _, m := range l.Roots {
			if _, err := os.Stat(filepath.Join(dir, m)); err == nil {
				return dir
			}
		}
		if dir == workspace || dir == filepath.Dir(dir) {
			return workspace
		}
		dir = filepath.Dir(dir)
	}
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
roots = ["Cargo.toml", "Cargo.lock"]
language-servers = ["rust-analyzer"]

[[language]]
name = "typescript"
file-types = ["ts", "mts", "cts"]
roots = ["package.json", "tsconfig.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "tsx"
language-id = "typescriptreact"
file-types = ["tsx"]
roots = ["package.json", "tsconfig.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "javascript"
file-types = ["js", "mjs", "cjs"]
roots = ["package.json"]
language-servers = ["typescript-language-server"]

[[language]]
name = "jsx"
language-id = "javascriptreact"
file-types = ["jsx"]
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

[[language]]
name = "nix"
file-types = ["nix"]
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
language-servers = ["bash-language-server"]

[[language]]
name = "zig"
file-types = ["zig"]
roots = ["build.zig"]
language-servers = ["zls"]

[[language]]
name = "toml"
file-types = ["toml"]
language-servers = ["taplo"]

[[language]]
name = "yaml"
file-types = ["yaml", "yml"]
language-servers = ["yaml-language-server"]

[[language]]
name = "json"
file-types = ["json", "jsonc"]
language-servers = ["vscode-json-language-server"]
`
