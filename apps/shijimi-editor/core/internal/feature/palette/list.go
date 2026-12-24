package palette

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sahilm/fuzzy"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/paths"
)

const (
	maxIndexedFiles = 50000 // the most files found under a root
	maxListedFiles  = 200   // the most of them listed
)

// Item is a row of the palette.
type Item struct {
	Label   msg.Msg
	Detail  msg.Msg
	matched []int // byte offsets into Label of what matched
	index   int   // its place in what it was listed from
}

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
		s.items = s.matchingFiles(strings.TrimSpace(v))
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
		labels[i] = s.text(it.Label)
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
			items = append(items, Item{Label: c.Name, Detail: c.Key, matched: nil, index: i})
		}
		return items
	}
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = s.text(c.Name)
	}
	for _, m := range fuzzy.Find(q, names) {
		c := commands[m.Index]
		items = append(items, Item{Label: c.Name, Detail: c.Key, matched: m.MatchedIndexes, index: m.Index})
	}
	return items
}

// matchingFiles is the files whose path matches q, the best first.
func (s *State) matchingFiles(q string) []Item {
	items := s.items[:0]
	if q == "" {
		for i, f := range s.files[:min(len(s.files), maxListedFiles)] {
			items = append(items, Item{Label: msg.S(filepath.Base(f)), Detail: msg.S(filepath.Dir(f)), matched: nil, index: i})
		}
		return items
	}
	found := fuzzy.Find(q, s.files)
	for _, m := range found[:min(len(found), maxListedFiles)] {
		items = append(items, Item{Label: msg.S(m.Str), Detail: msg.Msg{Key: "", Args: nil}, matched: m.MatchedIndexes, index: m.Index})
	}
	return items
}

// gotoLine is the row that says which line ":" and v go to.
func gotoLine(v string) Item {
	label := msg.T("palette.needline")
	if n, err := strconv.Atoi(v); err == nil {
		label = msg.Cat(strconv.Itoa(n), msg.T("palette.gotoline"))
	}
	return Item{Label: label, Detail: msg.Msg{Key: "", Args: nil}, matched: nil, index: -1}
}
