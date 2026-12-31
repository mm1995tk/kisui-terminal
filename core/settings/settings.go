// Package settings reads the settings of kisui from its own configuration
// directory, `~/.config/kisui-terminal/` (`kisui-terminal-nightly/` for a
// nightly kisui), from the files listed in files. This package reads only the
// keys of kisui itself: [server] and ui-language (Load). An App reads its own
// keys from the same files (ReadFiles; apps/db/core/connection). The window reads
// [[gui.machines]] from the same files in the same order
// (ui/gui/shell/src/config.rs), and [server] start_dir and shell too,
// to pass them to `kisui serve` with each new terminal. What the window
// writes goes to config.local.toml, never to config.toml, so that config.toml
// can be a read-only file (such as the one home-manager makes). The settings
// of shj (`~/.config/shijimi-editor/`) are not read.
package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/dict"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

// Settings are kisui's settings.
type Settings struct {
	// IdleStopDays is how many days `kisui serve` waits with no GUI connected
	// before it stops. 0 means it never stops.
	IdleStopDays int
	// StartDir is the folder a new workspace's shell starts in, as an absolute
	// path (a leading ~ is expanded). "" means the home directory.
	StartDir string
	// Shell is the shell a new terminal runs, as an absolute path (a leading
	// ~ is expanded). "" means $SHELL. The file may be missing or not
	// runnable: Load does not look (see ShellPath).
	Shell string
	// PaneReach is which panes of this machine a command in a pane (kisui pane
	// send, keys, read, close, list) reaches: PaneReachOwn (the pane itself and
	// the panes opened from it) or PaneReachAll (every pane of this machine).
	PaneReach string
	// UILanguage is the language of kisui's own messages.
	UILanguage dict.Lang
}

// The values of [server] pane_reach.
const (
	PaneReachOwn = "own"
	PaneReachAll = "all"
)

// Default is the settings of a config that says nothing.
func Default() *Settings {
	return &Settings{
		IdleStopDays: 7,
		UILanguage:   dict.Default,
		PaneReach:    PaneReachOwn,
		StartDir:     "",
		Shell:        "",
	}
}

// Problem is one mistake in a file.
type Problem struct {
	File string // path of the file
	Line int    // line in File; 0 when unknown
	Key  string // the setting, such as "server.start_dir"; empty for the file as a whole
	// Reason says what is wrong. It is a sentence, not a text: the language is
	// in the same files, so it is only known when they are all read.
	Reason dict.Sentence
}

// With is a sentence that takes one argument, with the argument in it.
func With[A any](sentence func(dict.Dict, A) string, a A) dict.Sentence {
	return func(d dict.Dict) string { return sentence(d, a) }
}

// Text is "file:line: key: reason" (the line and the key are left out when
// unknown), in the selected language.
func (p Problem) Text() string {
	var sb strings.Builder
	sb.WriteString(p.File)
	if p.Line > 0 {
		fmt.Fprintf(&sb, ":%d", p.Line)
	}
	sb.WriteString(": ")
	if p.Key != "" {
		sb.WriteString(p.Key)
		sb.WriteString(": ")
	}
	sb.WriteString(p.Reason(dict.Current()))
	return sb.String()
}

// Error is every mistake Load found.
type Error struct{ Problems []Problem }

// Error is the problems, one per line, in the selected language.
func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		lines[i] = p.Text()
	}
	return strings.Join(lines, "\n")
}

// UserDir is kisui-terminal's own configuration directory: `kisui-terminal`,
// or `kisui-terminal<suffix>` for a channel when that exists.
func UserDir(suffix string) (dir string, ok bool) { return config.Dir("kisui-terminal", suffix) }

// files are the settings files of a directory, in the order they are
// applied: config.toml, then config.local.toml on top of it. A key in
// config.local.toml wins over the same key in config.toml; the keys of a
// table such as [server] are taken one by one. Either file may be missing.
var files = []string{"config.toml", localFile}

// localFile is the file that is read on top of config.toml, and the only one
// kisui-terminal writes.
const localFile = "config.local.toml"

// File is one settings file as it was read.
type File struct {
	config.File
	Path string
	// Local is true for the file the window writes (config.local.toml).
	Local bool
	// Problems are the mistakes that kept it from being read; the File is then
	// empty.
	Problems []Problem
}

// ReadFiles reads the settings files of kisui-terminal's configuration
// directory (UserDir) in the order they are applied. A file that does not
// exist is left out.
func ReadFiles(suffix string) []File {
	dir, ok := UserDir(suffix)
	if !ok {
		return nil
	}
	var out []File
	for _, name := range files {
		path := filepath.Join(dir, name)
		f, err := config.Load(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		out = append(out, File{File: f, Path: path, Local: name == localFile, Problems: unread(path, err)})
	}
	return out
}

// Load reads kisui's settings from kisui-terminal's configuration directory
// (UserDir), applying files in their order. The Settings are returned even
// with an error, with what did read, so that the language of the messages is
// the user's.
func Load(suffix string) (*Settings, error) {
	s := Default()
	var probs []Problem
	for _, f := range ReadFiles(suffix) {
		probs = append(probs, f.Problems...)
		probs = append(probs, f.Fill(keys.On(s))...)
	}
	if len(probs) > 0 {
		return s, &Error{Problems: probs}
	}
	return s, nil
}

// keys are the keys of kisui itself.
var keys = config.Of(
	config.At("ui-language", func(s *Settings) *dict.Lang { return &s.UILanguage }, config.Then(config.Text, language)),
	config.At("server.idle_stop_days", func(s *Settings) *int { return &s.IdleStopDays }, config.Then(Integer, days)),
	config.At("server.start_dir", func(s *Settings) *string { return &s.StartDir }, config.Then(config.Text, folder)),
	config.At("server.shell", func(s *Settings) *string { return &s.Shell }, config.Then(config.Text, shell)),
	config.At("server.pane_reach", func(s *Settings) *string { return &s.PaneReach }, config.OneOf(PaneReachOwn, PaneReachAll)),
)

func language(code string) (dict.Lang, error) {
	lang, ok := dict.ParseLang(code)
	if !ok {
		return lang, config.NotOneOf{Values: []string{string(dict.En), string(dict.Ja)}}
	}
	return lang, nil
}

func days(n int64) (int, error) {
	if n < 0 {
		return 0, Mistake(dict.Dict.ConfigErrNonNegative)
	}
	return int(n), nil
}

func folder(v string) (string, error) {
	dir, ok := ExpandHome(v)
	if !ok {
		return "", Mistake(dict.Dict.ConfigErrAbsPath)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", Mistake(With(dict.Dict.ConfigErrNotDir, dir))
	}
	return dir, nil
}

func shell(v string) (string, error) {
	sh, err := ShellPath(v)
	if errors.Is(err, ErrShellNotAbs) {
		return "", Mistake(dict.Dict.ConfigErrAbsPath)
	}
	// A file that is missing or cannot be run is not a mistake of the file:
	// `kisui serve` must still start (it warns and runs $SHELL instead, each
	// time it starts a terminal).
	return sh, nil
}

// Mistake is a mistake with its own sentence, for a check of the settings.
type Mistake dict.Sentence

// Error is the sentence in the selected language.
func (m Mistake) Error() string { return m(dict.Current()) }

// Reason is the sentence of a mistake that package config or a check found.
func Reason(err error) dict.Sentence {
	if own, ok := errors.AsType[Mistake](err); ok {
		return dict.Sentence(own)
	}
	if e, ok := errors.AsType[config.NotOneOf](err); ok {
		return With(dict.Dict.ConfigErrOneOf, strings.Join(e.Values, ", "))
	}
	if e, ok := errors.AsType[config.WrongType](err); ok {
		switch e.Want {
		case config.KindString:
			return dict.Dict.ConfigErrString
		case config.KindBool:
			return dict.Dict.ConfigErrBool
		case config.KindInt:
			return dict.Dict.ConfigErrInt
		case config.KindTable:
			return dict.Dict.ConfigErrTable
		case config.KindTables:
			return dict.Dict.ConfigErrTables
		case config.KindFloat, config.KindDateTime, config.KindNull, config.KindArray, config.KindStrings, config.KindStringMap, config.KindStringOrTable, config.KindOther:
			// no key of kisui is one of these
		}
	}
	return With(dict.Dict.ConfigErrRead, err.Error())
}

// Fill puts what the file says into the structs of b and returns the mistakes.
// A key that b does not have is not one: the window and the Apps have keys in
// the same files.
func (f File) Fill(b config.Bound) []Problem {
	var out []Problem
	for _, p := range b.Fill(f.File) {
		if p.Err != (config.UnknownKey{}) {
			out = append(out, Problem{File: f.Path, Line: p.Line, Key: p.Key(), Reason: Reason(p.Err)})
		}
	}
	return out
}

// Why ShellPath says that a shell cannot be used. The words are for a
// developer: a message of the settings has its own sentence (dict).
var (
	ErrShellNotAbs  = errors.New("not an absolute path")
	ErrShellNotExec = errors.New("not a file that can be run")
)

// ShellPath turns a shell of the settings ([server] shell, or the shell the
// window passes for a machine) into the absolute path of the file to run: ~/x
// is under the home directory of this machine. The value is the path alone;
// it carries no arguments. err is ErrShellNotAbs or ErrShellNotExec when it
// cannot be used. path is what was looked at.
func ShellPath(v string) (path string, err error) {
	p, ok := ExpandHome(v)
	if !ok || p == "" {
		return v, ErrShellNotAbs
	}
	if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
		return p, ErrShellNotExec
	}
	return p, nil
}

// Integer is an integer. A float64 with nothing after the point (such as 3.0)
// is taken too: earlier versions took it (for config.nix, whose numbers come as
// float64), in config.toml as well, and a file written so must keep working.
func Integer(x any, at config.Place) (int64, bool) {
	if n, ok := x.(float64); ok && n == float64(int64(n)) {
		return int64(n), true
	}
	return config.Int(x, at)
}

// ExpandHome turns a path of the settings ([server] start_dir and shell, the
// tls-ca of a database connection) into an absolute path: ~ and ~/x
// are the home directory. ok is false when it is neither that nor an
// absolute path.
func ExpandHome(v string) (path string, ok bool) {
	switch {
	case v == "~" || strings.HasPrefix(v, "~/"):
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		return filepath.Join(home, v[1:]), true
	case filepath.IsAbs(v):
		return filepath.Clean(v), true
	}
	return "", false
}

// unread is the problem of a file that could not be read; none for no err.
func unread(path string, err error) []Problem {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[config.SyntaxError](err); ok {
		return []Problem{{File: path, Line: e.Line, Key: "", Reason: With(dict.Dict.ConfigErrSyntax, e.Text)}}
	}
	return []Problem{{File: path, Line: 0, Key: "", Reason: With(dict.Dict.ConfigErrRead, err.Error())}}
}
