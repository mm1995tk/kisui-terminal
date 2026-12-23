package core

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/paths"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
)

const (
	MaxPaletteItems = 12
	maxIndexedFiles = 50000
)

// PaletteItem is a row of the palette.
type PaletteItem struct {
	Label   msg.Msg
	Detail  msg.Msg
	matched []int // byte offsets into label
	index   int
}

// Palette is the overlay used for Quick Open (Space f), the command palette
// (">" prefix), go-to-line (":" prefix) and free-text prompts.
type Palette struct {
	Open  bool
	Input widget.InputField
	Sel   int
	items []PaletteItem
	files []string

	// prompt mode
	prompt   msg.Msg
	onSubmit func(value string) []Effect

	// pick mode
	picking   bool
	pickTitle msg.Msg
	pickAll   []PaletteItem
	OnPick    func(index int) []Effect

	// live is set when the list comes from a server query (see pickLive).
	live bool

	// tr turns a message into text, for the places that match or measure words.
	tr func(msg.Msg) string
}

func newPalette() *Palette {
	palette := Palette{
		Input:     widget.NewInputField(4096),
		tr:        msg.Msg.String,
		Open:      false,
		Sel:       0,
		items:     nil,
		files:     nil,
		prompt:    msg.Msg{Key: "", Args: nil},
		onSubmit:  nil,
		picking:   false,
		pickTitle: msg.Msg{Key: "", Args: nil},
		pickAll:   nil,
		OnPick:    nil,
		live:      false,
	}
	return &palette
}

func indexFiles(root string) []string {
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

// Show opens the palette in quick-open/command mode with initial text.
func (p *Palette) Show(root, initial string) []Effect {
	p.Open = true
	p.picking = false
	p.live = false
	p.prompt = msg.Msg{Key: "", Args: nil}
	p.onSubmit = nil
	p.files = indexFiles(root)
	p.Input.Placeholder = msg.T("palette.placeholder")
	p.Input.SetValue(initial)
	p.Input.CursorEnd()
	p.Sel = 0
	p.Input.Focus()
	return nil
}

// Ask opens the palette as a single-line prompt.
func (p *Palette) Ask(prompt msg.Msg, initial string, onSubmit func(string) []Effect) []Effect {
	p.Open = true
	p.picking = false
	p.live = false
	p.prompt = prompt
	p.onSubmit = onSubmit
	p.items = nil
	p.Input.Placeholder = msg.Msg{Key: "", Args: nil}
	p.Input.SetValue(initial)
	p.Input.CursorEnd()
	p.Sel = 0
	p.Input.Focus()
	return nil
}

// Close closes the palette.
func (p *Palette) Close() {
	p.Open = false
	p.Input.Blur()
}

func (p *Palette) filter(cmds []Command) {
	v := p.Input.Value()
	p.items = p.items[:0]
	switch {
	case p.picking && p.live:
		p.items = append(p.items, p.pickAll...)
	case p.picking:
		q := strings.TrimSpace(v)
		if q == "" {
			p.items = append(p.items, p.pickAll...)
			break
		}
		labels := make([]string, len(p.pickAll))
		for i, it := range p.pickAll {
			labels[i] = p.tr(it.Label)
		}
		for _, m := range fuzzy.Find(q, labels) {
			it := p.pickAll[m.Index]
			it.matched = m.MatchedIndexes
			p.items = append(p.items, it)
		}
	case !p.prompt.IsZero():
		return
	case strings.HasPrefix(v, ">"):
		q := strings.TrimSpace(v[1:])
		names := make([]string, len(cmds))
		for i, c := range cmds {
			names[i] = p.tr(c.Name)
		}
		if q == "" {
			for i, c := range cmds {
				p.items = append(p.items, PaletteItem{
					Label:   c.Name,
					Detail:  c.Key,
					index:   i,
					matched: nil,
				})
			}
		} else {
			for _, m := range fuzzy.Find(q, names) {
				p.items = append(p.items, PaletteItem{Label: cmds[m.Index].Name, Detail: cmds[m.Index].Key, matched: m.MatchedIndexes, index: m.Index})
			}
		}
	case strings.HasPrefix(v, ":"):
		n, err := strconv.Atoi(strings.TrimSpace(v[1:]))
		label := msg.T("palette.needline")
		if err == nil {
			label = msg.Cat(strconv.Itoa(n), msg.T("palette.gotoline"))
		}
		p.items = append(p.items, PaletteItem{
			Label:   label,
			index:   -1,
			Detail:  msg.Msg{Key: "", Args: nil},
			matched: nil,
		})
	default:
		q := strings.TrimSpace(v)
		if q == "" {
			for i, f := range p.files {
				if i >= 200 {
					break
				}
				p.items = append(p.items, PaletteItem{
					Label:   msg.S(filepath.Base(f)),
					Detail:  msg.S(filepath.Dir(f)),
					index:   i,
					matched: nil,
				})
			}
		} else {
			for i, m := range fuzzy.Find(q, p.files) {
				if i >= 200 {
					break
				}
				p.items = append(p.items, PaletteItem{
					Label:   msg.S(m.Str),
					matched: m.MatchedIndexes,
					index:   m.Index,
					Detail:  msg.Msg{Key: "", Args: nil},
				})
			}
		}
	}
	p.Sel = Clamp(p.Sel, 0, max(0, len(p.items)-1))
}

// head is the palette's heading and the mark after it: a prompt asks with
// ":", the rest search or pick with ">".
func (p *Palette) head() (title msg.Msg, prefix string) {
	switch {
	case !p.prompt.IsZero():
		return p.prompt, ":"
	case p.picking:
		return p.pickTitle, ">"
	}
	return msg.Msg{Key: "", Args: nil}, ">"
}

// PaletteLabel is what precedes the input on the palette's first row.
func PaletteLabel(title, prefix string) string {
	switch {
	case prefix == ":":
		return " " + title + ": "
	case title != "":
		return " " + title + " > "
	}
	return " > "
}

// label is what precedes the input on the palette's first row.
func (p *Palette) label() string {
	title, prefix := p.head()
	return PaletteLabel(p.tr(title), prefix)
}

// Overlay is the palette as a popup.Overlay: the input field and the rows in
// view (MaxPaletteItems at most, scrolled so that the selected one shows) with
// Active the selected one among them. It has no place in a pane, so it has no
// At (the TUI centres it). It changes nothing. Drawing it as cells is
// drawPalette's work.
func (p *Palette) Overlay() popup.Overlay {
	title, prefix := p.head()
	field := popup.Field{
		Prefix:      prefix,
		Text:        p.Input.Value(),
		Cursor:      p.Input.Position(),
		Placeholder: p.Input.Placeholder,
	}
	var items []popup.Item
	start := 0
	if p.Sel >= MaxPaletteItems {
		start = p.Sel - MaxPaletteItems + 1
	}
	for i := start; i < len(p.items) && i < start+MaxPaletteItems; i++ {
		it := p.items[i]
		// Names of files and the like come from outside: draw their control
		// characters as text (Visible keeps one rune for one rune, so the
		// matched places stay).
		label := p.tr(it.Label)
		item := popup.Item{
			Label:   msg.S(cells.Visible(label)),
			Detail:  msg.S(cells.Visible(p.tr(it.Detail))),
			Matched: runeIndexes(label, it.matched),
			Kind:    msg.Msg{Key: "", Args: nil},
			Group:   false,
		}
		items = append(items, item)
	}
	hint := msg.Msg{Key: "", Args: nil}
	if p.prompt.IsZero() && len(p.items) == 0 {
		hint = msg.T("palette.nomatch")
	}
	return popup.Overlay{
		Kind:   popup.OverlayPalette,
		Title:  title,
		Field:  &field,
		Pane:   "",
		At:     nil,
		Lines:  nil,
		Items:  items,
		Active: p.Sel - start,
		View:   nil,
		Hint:   hint,
	}
}

// Pick opens the palette as a fuzzy list; onPick receives the index into items.
func (p *Palette) Pick(title msg.Msg, items []PaletteItem, onPick func(int) []Effect) []Effect {
	p.Open = true
	p.picking = true
	p.prompt = msg.Msg{Key: "", Args: nil}
	p.pickTitle = title
	p.live = false
	for i := range items {
		items[i].index = i
	}
	p.pickAll = items
	p.OnPick = onPick
	p.Input.Placeholder = msg.T("palette.filter")
	p.Input.SetValue("")
	p.Sel = 0
	p.Input.Focus()
	return nil
}

// pickLive is pick for a list the language server filters: the list is not
// fuzzy-filtered here. The caller asks the server after each edit of the
// input (paletteInput) and puts the answer in with setPickItems.
func (p *Palette) pickLive(title msg.Msg, onPick func(int) []Effect) []Effect {
	cmd := p.Pick(title, nil, onPick)
	p.live = true
	p.Input.Placeholder = msg.T("palette.typename")
	return cmd
}

// setPickItems replaces the list of a pick palette and selects the first row.
func (p *Palette) setPickItems(items []PaletteItem) {
	for i := range items {
		items[i].index = i
	}
	p.pickAll = items
	p.Sel = 0
}

// runeIndexes turns byte offsets into s (small to large, each at the start of
// a rune) into the positions of those runes.
func runeIndexes(s string, byteOffsets []int) []int {
	var out []int
	n, j := 0, 0
	for b := range s {
		if j >= len(byteOffsets) {
			break
		}
		if b == byteOffsets[j] {
			out = append(out, n)
			j++
		}
		n++
	}
	return out
}

// PaletteWidth is the width of the palette window.
func (a *Core) PaletteWidth() int { return Clamp(a.ScreenW()*3/5, 30, 100) }

// FitPalette filters the palette's list and sizes its input, while it is open.
func (a *Core) FitPalette() {
	if a.Pal.Open {
		a.Pal.filter(a.Commands)
		pw := a.PaletteWidth()
		a.Pal.Input.SetWidth(max(1, pw-ansi.StringWidth(a.Pal.label())-2))
	}
}

// PaletteCaretCols is how far into the palette's box (its label, then the
// query) the cursor is, in cells.
func (a *Core) PaletteCaretCols() int {
	return ansi.StringWidth(a.Pal.label()) + a.Pal.Input.Caret()
}
