// Package yanks is the history of what was yanked: the texts that went to the
// register of the modal editing, to paste one again after a later one took its
// place. It lasts as long as the editor runs, and is written nowhere.
package yanks

import (
	"slices"
	"strings"
	"time"
)

// most is how many texts are kept.
const most = 50

// Yank is a text that was yanked.
type Yank struct {
	Text string
	Path string // the file it is from, or "" when it is not from a file
	Line int    // its first line in that file, from 1
	At   time.Time
}

// First is the first line of the text that says something, without the space
// around it, and more is how many other lines the text has.
func (y Yank) First() (line string, more int) {
	lines := strings.Split(strings.TrimSuffix(y.Text, "\n"), "\n")
	for _, l := range lines {
		if line = strings.TrimSpace(l); line != "" {
			break
		}
	}
	return line, len(lines) - 1
}

// History is the texts, the last one first.
type History struct{ list []Yank }

// Add puts y first. The same text is not kept twice, and one with nothing but
// space is not kept: its row would say nothing.
func (h *History) Add(y Yank) {
	if strings.TrimSpace(y.Text) == "" {
		return
	}
	h.list = slices.DeleteFunc(h.list, func(o Yank) bool { return o.Text == y.Text })
	h.list = slices.Insert(h.list, 0, y)
	if len(h.list) > most {
		h.list = slices.Delete(h.list, most, len(h.list))
	}
}

// All is the texts, the last one first.
func (h *History) All() []Yank { return slices.Clone(h.list) }
