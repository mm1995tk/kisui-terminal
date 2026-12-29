package palette

import (
	"io/fs"
	"math"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/sahilm/fuzzy"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

const (
	maxIndexedFiles = 50000 // the most files found under a root
	maxListedFiles  = 200   // the most of them listed
)

// Item is a row of the palette.
type Item struct {
	Label   msg.Msg
	Detail  msg.Msg
	About   *view.About // what it is about; nil for none
	matched []int       // byte offsets into Label of what matched
	index   int         // its place in what it was listed from
	at      place       // where to go in it, for a file
}

// place is a line and a column typed after the name of a file, both counted from
// 1; 0 is none.
type place struct{ line, col int }

// Command is a command as ">" lists it.
type Command struct{ Name, Key msg.Msg }

// filesUnder is the files under root, relative to it.
func filesUnder(root string) []string {
	var files []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && paths.SkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if rel, err := filepath.Rel(root, p); err == nil {
			files = append(files, rel)
		}
		if len(files) >= maxIndexedFiles {
			return filepath.SkipAll
		}
		return nil
	})
	return files
}

// filter lists the rows that match what is typed, and keeps the row chosen
// among them.
func (s *State) filter(commands []Command) {
	v := s.Input.Value()
	switch {
	case s.picking && s.live:
		s.items = append(s.items[:0], s.Rows...)
	case s.picking:
		s.items = s.matchingRows(strings.TrimSpace(v))
	case !s.Prompt.IsZero():
		s.items = nil
		return
	case strings.HasPrefix(v, ">"):
		s.items = s.matchingCommands(commands, strings.TrimSpace(v[1:]))
	case strings.HasPrefix(v, ":"):
		s.items = []Item{gotoLine(strings.TrimSpace(v[1:]))}
	default:
		s.items = s.matchingFiles(s.items[:0], strings.TrimSpace(v), place{line: 0, col: 0})
		if name, at := cutPlace(strings.TrimSpace(v)); name != "" {
			s.items = s.matchingFiles(s.items, name, at)
		}
	}
	s.Sel = max(0, min(s.Sel, len(s.items)-1))
}

// matchingRows is the rows to pick from whose label matches q, the best first.
func (s *State) matchingRows(q string) []Item {
	items := s.items[:0]
	if q == "" {
		return append(items, s.Rows...)
	}
	labels := make([]string, len(s.Rows))
	for i, it := range s.Rows {
		labels[i] = it.Label.String()
	}
	for _, m := range fuzzy.Find(q, labels) {
		it := s.Rows[m.Index]
		it.matched = m.MatchedIndexes
		items = append(items, it)
	}
	return items
}

// matchingCommands is the commands whose name matches q, the best first.
func (s *State) matchingCommands(commands []Command, q string) []Item {
	items := s.items[:0]
	if q == "" {
		for i, c := range commands {
			items = append(items, Item{Label: c.Name, Detail: c.Key, About: keysOf(c.Key), matched: nil, index: i, at: place{line: 0, col: 0}})
		}
		return items
	}
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.Name.String()
	}
	for _, m := range fuzzy.Find(q, names) {
		c := commands[m.Index]
		items = append(items, Item{Label: c.Name, Detail: c.Key, About: keysOf(c.Key), matched: m.MatchedIndexes, index: m.Index, at: place{line: 0, col: 0}})
	}
	return items
}

// cutPlace splits what is typed for a file, "name:line" or "name:line:column",
// into the name and the place. A ":" at the end, before the number is typed, is
// no part of the name either. The name is empty when q has no such end.
func cutPlace(q string) (name string, at place) {
	m := placeEnd.FindStringSubmatchIndex(q)
	if m == nil {
		return "", place{line: 0, col: 0}
	}
	number := func(i int) int {
		if m[i] < 0 {
			return 0
		}
		n, err := strconv.Atoi(q[m[i]:m[i+1]])
		if err != nil { // more than an int: past the end of any file
			return math.MaxInt
		}
		return n
	}
	return strings.TrimSpace(q[:m[0]]), place{line: number(2), col: number(4)}
}

var placeEnd = regexp.MustCompile(`:(?:(\d+)(?::(\d+)?)?)?$`)

// detail says where to go, as it was typed.
func (p place) detail() msg.Msg {
	switch {
	case p.line == 0:
		return msg.S("")
	case p.col == 0:
		return msg.S(":" + strconv.Itoa(p.line))
	}
	return msg.S(":" + strconv.Itoa(p.line) + ":" + strconv.Itoa(p.col))
}

// matchingFiles adds to items the files whose path matches q, the best first,
// to be opened at at. Those that are in items already are left out.
func (s *State) matchingFiles(items []Item, q string, at place) []Item {
	if q == "" {
		for i, f := range s.files[:min(len(s.files), maxListedFiles)] {
			items = append(items, Item{Label: msg.S(filepath.Base(f)), Detail: msg.S(filepath.Dir(f)), About: inFolder(f), matched: nil, index: i, at: place{line: 0, col: 0}})
		}
		return items
	}
	listed := map[int]bool{}
	for _, it := range items {
		listed[it.index] = true
	}
	found := fuzzy.Find(q, s.files)
	for _, m := range found[:min(len(found), maxListedFiles)] {
		if !listed[m.Index] {
			items = append(items, Item{Label: msg.S(m.Str), Detail: at.detail(), About: atPath(m.Str, at.line), matched: m.MatchedIndexes, index: m.Index, at: at})
		}
	}
	return items
}

// gotoLine is the row that says which line ":" and v go to.
func gotoLine(v string) Item {
	label := msg.T(dict.Dict.PaletteNeedLine)
	if n, err := strconv.Atoi(v); err == nil {
		label = msg.Cat(strconv.Itoa(n), msg.T(dict.Dict.PaletteGoToLine))
	}
	return Item{Label: label, Detail: msg.S(""), About: nil, matched: nil, index: -1, at: place{line: 0, col: 0}}
}

// keysOf is what a command with the keys key is about.
func keysOf(key msg.Msg) *view.About {
	if key.IsZero() {
		return nil
	}
	return view.AboutKeys()
}

// inFolder is what the row that names the file f, without its folder, is about.
func inFolder(f string) *view.About {
	dir := filepath.Dir(f)
	if dir == "." {
		dir = ""
	}
	return view.AboutFile(f, dir)
}

// atPath is what the row that has all of the path f is about, at line of it (0:
// no line).
func atPath(f string, line int) *view.About {
	a := view.AboutFile(f, "")
	a.Lead, a.Line = utf8.RuneCountInString(f)-utf8.RuneCountInString(filepath.Base(f)), line
	return a
}
