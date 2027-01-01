// Package config reads settings files (TOML) from a declaration of their keys: a
// list of keys, each of which says what its value has to be and where it goes in
// the struct T of the settings.
//
//	var keys = config.Of(
//		config.At("server.pane_reach", func(s *Settings) *string { return &s.PaneReach }, config.OneOf("own", "all")),
//		config.At("server.start_dir", func(s *Settings) *string { return &s.StartDir }, config.Then(config.Text, folder)),
//	)
//
// The package holds how files are found and read and how a value is checked, and
// nothing about an application: the keys, the defaults, the checks of its own, the
// order in which files are applied and every sentence stay with the application.
// Both kisui-terminal and shijimi-editor use it.
package config

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// Home is where the configuration directories of a user are, on every OS:
// $XDG_CONFIG_HOME, or ~/.config when it is unset or not an absolute path. ok is
// false when there is no home directory.
func Home() (dir string, ok bool) {
	if d := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(d) {
		return d, true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	return filepath.Join(home, ".config"), true
}

// Dir is the directory called name under Home, or name+suffix for a release
// channel. A channel that has no directory of its own reads the one called name,
// so that trying the nightly needs no copying of the settings.
func Dir(name, suffix string) (dir string, ok bool) {
	home, ok := Home()
	if !ok {
		return "", false
	}
	d := filepath.Join(home, name+suffix)
	if suffix != "" {
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			return filepath.Join(home, name), true
		}
	}
	return d, true
}

// File is a file that was read.
type File struct {
	// Raw is what the file says.
	Raw map[string]any
	// text is the source, for the lines of its keys.
	text string
}

// SyntaxError is a file that is not TOML.
type SyntaxError struct {
	Line int // 0 when unknown
	Text string
}

// Error is what the decoder says, without the line.
func (e SyntaxError) Error() string { return e.Text }

// maxSize is the most bytes a settings file may have. A folder the user opens
// can hold one (.shijimi-editor/), made by someone else.
const maxSize = 4 << 20

// Load reads the file at path. The error is a SyntaxError, or the one of the
// reading (fs.ErrNotExist for a file that is not there, regular.ErrNotRegular,
// regular.ErrTooLarge).
func Load(path string) (File, error) {
	data, err := regular.Read(path, maxSize)
	if err != nil {
		return File{Raw: nil, text: ""}, err
	}
	return Parse(string(data))
}

// tomlPrefix is the place the decoder puts at the start of its messages.
var tomlPrefix = regexp.MustCompile(`^toml: (line \d+ ?)?(\(last key "[^"]*"\))?:? ?`)

// Parse reads text, the content of a file. The error is a SyntaxError.
func Parse(text string) (File, error) {
	var raw map[string]any
	_, err := toml.Decode(text, &raw)
	if err == nil {
		return File{Raw: raw, text: text}, nil
	}
	line, reason := 0, err.Error()
	if pe, ok := errors.AsType[toml.ParseError](err); ok {
		line = pe.Position.Line
		reason = pe.Message
		if reason == "" {
			reason = tomlPrefix.ReplaceAllString(err.Error(), "")
		}
		// The decoder counts the newline that ends an unfinished table name as
		// part of the next line; everywhere else it gives the line itself.
		if line > 1 && strings.Contains(reason, `to end table name, but got '\n'`) {
			line--
		}
	}
	return File{Raw: nil, text: text}, SyntaxError{Line: line, Text: reason}
}
