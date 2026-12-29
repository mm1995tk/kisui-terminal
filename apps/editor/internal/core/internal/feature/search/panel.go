package search

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// debounce is how long the inputs must be idle before a search starts.
const debounce = 150 * time.Millisecond

// Condition fields, in Tab order.
const (
	FQuery = iota
	FRepl
	FInclude
	FExclude
	NumFields
)

// Labels are the labels of the search window's fields.
func Labels() [NumFields]msg.Msg {
	return [NumFields]msg.Msg{msg.T(dict.Dict.FindTitle), msg.T(dict.Dict.SearchReplace), msg.T(dict.Dict.SearchInclude), msg.T(dict.Dict.SearchExclude)}
}

// Placeholders are the placeholders of the search window's fields.
func Placeholders() [NumFields]msg.Msg {
	return [NumFields]msg.Msg{msg.T(dict.Dict.FindTitle), msg.T(dict.Dict.SearchReplace), msg.T(dict.Dict.SearchIncludePlaceholder), msg.T(dict.Dict.SearchExcludePlaceholder)}
}

// View is the file shown beside the matched lines, with its syntax colors.
type View struct {
	path   string
	Lines  [][]rune
	Colors [][]string
}

// Panel is the floating project search / replace window: conditions on top,
// matched lines at the lower left, a preview of the selected one at the lower
// right. What it asks of the rest of the editor it gives back as Outcomes.
type Panel struct {
	Open  bool
	In    [NumFields]widget.InputField
	Field int

	CaseSens, Word, Regex, KeepCase bool

	seq     atomic.Int64 // id of the latest requested search
	Busy    bool
	Res     Result
	Skipped map[string]bool // lines left out of the replacement, by path and row

	Cursor, Scroll int
	then           *next // where the cursor goes after the next search (nil: it stays on its line)
	BodyH          int
	rect           [4]int // x, y, w, h on screen
	View           View
}

// NewPanel is the closed window, with the globs of the settings.
func NewPanel(def config.Search) *Panel {
	panel := Panel{
		Skipped:  map[string]bool{},
		Open:     false,
		In:       [4]widget.InputField{},
		Field:    0,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
		seq:      atomic.Int64{},
		Busy:     false,
		Res: Result{
			Hits:      nil,
			Files:     0,
			Truncated: false,
			Err:       nil,
		},
		Cursor: 0,
		Scroll: 0,
		then:   nil,
		BodyH:  0,
		rect:   [4]int{},
		View:   View{path: "", Lines: nil, Colors: nil},
	}
	p := &panel
	for i := range p.In {
		p.In[i] = widget.NewInputField(4096)
	}
	p.setGlobs(def.Include, def.Exclude)
	return p
}

// SetDefaults puts the globs of the settings into the fields.
func (p *Panel) SetDefaults(def config.Search) { p.setGlobs(def.Include, def.Exclude) }

func (p *Panel) setGlobs(include, exclude []string) {
	p.In[FInclude].SetValue(strings.Join(include, ","))
	p.In[FExclude].SetValue(strings.Join(exclude, ","))
}

func (p *Panel) opts() Opts {
	return Opts{
		Query:    p.In[FQuery].Value(),
		Repl:     p.In[FRepl].Value(),
		Include:  splitGlobs(p.In[FInclude].Value()),
		Exclude:  splitGlobs(p.In[FExclude].Value()),
		CaseSens: p.CaseSens,
		Word:     p.Word,
		Regex:    p.Regex,
		KeepCase: p.KeepCase,
	}
}

// ---- opening ----

// Show opens the window on field with the conditions of the last use.
func (p *Panel) Show(field int) []Outcome {
	p.Open = true
	p.FocusField(field)
	if p.In[FQuery].Value() == "" {
		return nil
	}
	return p.search()
}

// ShowArgs opens the window for `:grep [-x globs] [-i globs] query` or
// (replace) `:replace [-x globs] [-i globs] query => replacement`. The globs
// are added to those of the settings (def).
func (p *Panel) ShowArgs(arg string, replace bool, def config.Search) []Outcome {
	field := FQuery
	if replace {
		field = FRepl
	}
	if strings.TrimSpace(arg) == "" {
		return p.Show(field)
	}
	body, repl := arg, ""
	if replace {
		body, repl, _ = splitReplaceArgs(arg)
	}
	q, include, exclude := parseGrepArgs(body, def)
	p.In[FQuery].SetValue(q)
	p.In[FRepl].SetValue(repl)
	p.setGlobs(include, exclude)
	p.Regex = false // the command line always searches for the text itself
	p.Skipped = map[string]bool{}
	return p.Show(field)
}

// Close closes the window; the conditions stay for the next time.
func (p *Panel) Close() {
	p.Open = false
	for i := range p.In {
		p.In[i].Blur()
	}
}

// ---- searching ----

// search asks for a search with the conditions as they are now.
func (p *Panel) search() []Outcome { return p.wanted(p.seq.Add(1)) }

func (p *Panel) wanted(seq int64) []Outcome {
	p.Busy = true
	return []Outcome{Wanted{
		seq:       seq,
		opts:      p.opts(),
		cancelled: func() bool { return p.seq.Load() != seq },
	}}
}

// Settled is called when the wait of t is over. It starts the search, unless
// more was typed since or the window was closed.
func (p *Panel) Settled(t Typed) []Outcome {
	if !p.Open || t.seq != p.seq.Load() {
		return nil
	}
	return p.wanted(t.seq)
}

// Take takes what a search found, unless a newer one was started since. The
// cursor stays on its line if that is still found.
func (p *Panel) Take(f Found) {
	if f.seq != p.seq.Load() {
		return
	}
	var keep string
	if h := p.Cur(); h != nil {
		keep = skipKey(h)
	}
	p.Busy = false
	p.Res = f.res
	p.Cursor = 0
	for i, h := range p.Res.Hits {
		h.Skip = p.Skipped[skipKey(h)]
		if keep != "" && skipKey(h) == keep {
			p.Cursor = i
		}
	}
	if p.then != nil {
		at := p.then.at
		if at < len(p.Res.Hits) && skipKey(p.Res.Hits[at]) == p.then.key {
			at++
		}
		p.Cursor = p.clampRow(at)
		p.then = nil
	}
	p.View.path = ""
}

// ---- conditions ----

// Input passes a key or a paste to the focused field.
func (p *Panel) Input(in keys.Event) []Outcome {
	f := &p.In[p.Field]
	before := f.Value()
	f.Update(in)
	if f.Value() == before {
		return nil
	}
	p.Busy = true
	return []Outcome{Typed{After: debounce, seq: p.seq.Add(1)}}
}

// FocusField moves the focus to field f (wrapping around).
func (p *Panel) FocusField(f int) {
	p.Field = (f + NumFields) % NumFields
	for i := range p.In {
		if i == p.Field {
			p.In[i].Focus()
		} else {
			p.In[i].Blur()
		}
	}
}

// ToggleCase, ToggleWord, ToggleRegex and ToggleKeepCase switch a condition
// and search again.
func (p *Panel) ToggleCase() []Outcome     { p.CaseSens = !p.CaseSens; return p.search() }
func (p *Panel) ToggleWord() []Outcome     { p.Word = !p.Word; return p.search() }
func (p *Panel) ToggleRegex() []Outcome    { p.Regex = !p.Regex; return p.search() }
func (p *Panel) ToggleKeepCase() []Outcome { p.KeepCase = !p.KeepCase; return p.search() }

// ---- matched lines ----

// Cur is the selected hit, or nil.
func (p *Panel) Cur() *Hit {
	if p.Cursor < 0 || p.Cursor >= len(p.Res.Hits) {
		return nil
	}
	return p.Res.Hits[p.Cursor]
}

func (p *Panel) clampRow(i int) int { return min(max(i, 0), max(0, len(p.Res.Hits)-1)) }

// Move moves the selection by d lines, Page by d pages.
func (p *Panel) Move(d int) { p.Cursor = p.clampRow(p.Cursor + d) }
func (p *Panel) Page(d int) { p.Move(d * max(1, p.BodyH-1)) }

func skipKey(h *Hit) string { return fmt.Sprintf("%s\x00%d", h.Path, h.Row) }

// ToggleSkip leaves the selected line out of the replacement, or puts it back.
func (p *Panel) ToggleSkip() {
	if h := p.Cur(); h != nil {
		h.Skip = !h.Skip
		if h.Skip {
			p.Skipped[skipKey(h)] = true
		} else {
			delete(p.Skipped, skipKey(h))
		}
	}
}

// Counts returns the number of lines that will be replaced and the number
// left out.
func (p *Panel) Counts() (target, skipped int) {
	for _, h := range p.Res.Hits {
		if h.Skip {
			skipped++
		} else {
			target++
		}
	}
	return
}

// Press is a press on the line i of the result: it selects it, or, when it is
// the selected one already, chooses it.
func (p *Panel) Press(i int) []Outcome {
	switch {
	case i < 0 || i >= len(p.Res.Hits):
		return nil
	case i == p.Cursor:
		return p.Choose()
	}
	p.Cursor = i
	return nil
}

// Choose closes the window to show the selected line in the editor.
func (p *Panel) Choose() []Outcome {
	h := p.Cur()
	if h == nil {
		return nil
	}
	p.Close()
	return []Outcome{Chosen{Path: h.Path, Hit: match.Hit{Row: h.Row, Start: h.Spans[0][0], End: h.Spans[0][1]}, Cond: p.opts().cond()}}
}

// ---- replacing ----

// ReplaceAll closes the window to replace the lines that are not left out.
func (p *Panel) ReplaceAll() []Outcome {
	if p.Busy {
		return refused(msg.T(dict.Dict.SearchBusy))
	}
	if p.Res.Truncated {
		return refused(msg.T1(dict.Dict.SearchTooMany, MaxHits))
	}
	var hits []*Hit
	for _, h := range p.Res.Hits {
		if !h.Skip {
			hits = append(hits, h)
		}
	}
	if len(hits) == 0 {
		return refused(msg.T(dict.Dict.SearchNothingToReplace))
	}
	p.Close()
	return []Outcome{Replace{Files: byFile(hits), then: nil}}
}

// ReplaceOne replaces only the selected line. The window stays open and
// searches again, so the cursor lands on the next hit.
func (p *Panel) ReplaceOne() []Outcome {
	if p.Busy {
		return refused(msg.T(dict.Dict.SearchBusy))
	}
	h := p.Cur()
	if h == nil {
		return refused(msg.T(dict.Dict.SearchNothingToReplace))
	}
	if h.Skip {
		// picking a line to replace is explicit, so it overrides the exclusion
		p.ToggleSkip()
	}
	then := next{at: p.Cursor, key: skipKey(h)}
	return []Outcome{Replace{Files: byFile([]*Hit{h}), then: &then}}
}

// Replaced takes what came of r. It says how many lines were replaced, or
// which files could not be opened, and after a single line it searches again.
func (p *Panel) Replaced(r Replace, e Edited) []Outcome {
	if len(e.notOpened) > 0 {
		return refused(msg.T1(dict.Dict.SearchOpenFail, strings.Join(e.notOpened, ", ")))
	}
	said := Notice{Msg: msg.T2(dict.Dict.SearchReplaced, e.lines, e.files), Bad: false}
	if e.stale > 0 {
		said = Notice{Msg: msg.T2[fmt.Stringer](dict.Dict.SearchSkipped, said.Msg, e.stale), Bad: true}
	}
	if r.then == nil {
		return []Outcome{said}
	}
	p.then = r.then
	return append([]Outcome{said}, p.search()...)
}
