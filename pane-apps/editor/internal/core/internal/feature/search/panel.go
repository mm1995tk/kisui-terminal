package search

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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
	open  bool
	in    [NumFields]widget.InputField
	field int

	caseSens, word, regex, keepCase bool

	seq     atomic.Int64 // id of the latest requested search
	busy    bool
	res     Result
	skipped map[string]bool // lines left out of the replacement, by path and row

	cursor, scroll int
	then           *next // where the cursor goes after the next search (nil: it stays on its line)
	bodyH          int
	rect           [4]int // x, y, w, h on screen
	view           View
}

// NewPanel is the closed window, with the globs of the settings.
func NewPanel(def settings.Search) *Panel {
	panel := Panel{
		skipped:  map[string]bool{},
		open:     false,
		in:       [4]widget.InputField{},
		field:    0,
		caseSens: false,
		word:     false,
		regex:    false,
		keepCase: false,
		seq:      atomic.Int64{},
		busy:     false,
		res: Result{
			Hits:      nil,
			Files:     0,
			Truncated: false,
			Err:       nil,
		},
		cursor: 0,
		scroll: 0,
		then:   nil,
		bodyH:  0,
		rect:   [4]int{},
		view:   View{path: "", Lines: nil, Colors: nil},
	}
	p := &panel
	for i := range p.in {
		p.in[i] = widget.NewInputField(4096)
	}
	p.setGlobs(def.Include, def.Exclude)
	return p
}

// Open reports whether the window is open.
func (p *Panel) Open() bool { return p.open }

// In is the field i (FQuery and the rest).
func (p *Panel) In(i int) *widget.InputField { return &p.in[i] }

// Field is the field that is typed in.
func (p *Panel) Field() int { return p.field }

// CaseSens, Word, Regex and KeepCase are the conditions of the search and of the
// replacement.
func (p *Panel) CaseSens() bool { return p.caseSens }
func (p *Panel) Word() bool     { return p.word }
func (p *Panel) Regex() bool    { return p.regex }
func (p *Panel) KeepCase() bool { return p.keepCase }

// Busy reports whether a search is running.
func (p *Panel) Busy() bool { return p.busy }

// Res is what the last search found.
func (p *Panel) Res() *Result { return &p.res }

// Skipped is the lines left out of the replacement, by path and row.
func (p *Panel) Skipped() map[string]bool { return p.skipped }

// Cursor is the matched line picked, and Scroll the first one in view.
func (p *Panel) Cursor() int { return p.cursor }
func (p *Panel) Scroll() int { return p.scroll }

// View is the file shown beside the matched lines.
func (p *Panel) View() *View { return &p.view }

// SetDefaults puts the globs of the settings into the fields.
func (p *Panel) SetDefaults(def settings.Search) { p.setGlobs(def.Include, def.Exclude) }

func (p *Panel) setGlobs(include, exclude []string) {
	p.in[FInclude].SetValue(strings.Join(include, ","))
	p.in[FExclude].SetValue(strings.Join(exclude, ","))
}

func (p *Panel) opts() Opts {
	return Opts{
		Query:    p.in[FQuery].Value(),
		Repl:     p.in[FRepl].Value(),
		Include:  splitGlobs(p.in[FInclude].Value()),
		Exclude:  splitGlobs(p.in[FExclude].Value()),
		CaseSens: p.caseSens,
		Word:     p.word,
		Regex:    p.regex,
		KeepCase: p.keepCase,
	}
}

// ---- opening ----

// Show opens the window on field with the conditions of the last use.
func (p *Panel) Show(field int) []Outcome {
	p.open = true
	p.FocusField(field)
	if p.in[FQuery].Value() == "" {
		return nil
	}
	return p.search()
}

// ShowArgs opens the window for `:grep [-x globs] [-i globs] query` or
// (replace) `:replace [-x globs] [-i globs] query => replacement`. The globs
// are added to those of the settings (def).
func (p *Panel) ShowArgs(arg string, replace bool, def settings.Search) []Outcome {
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
	p.in[FQuery].SetValue(q)
	p.in[FRepl].SetValue(repl)
	p.setGlobs(include, exclude)
	p.regex = false // the command line always searches for the text itself
	p.skipped = map[string]bool{}
	return p.Show(field)
}

// Close closes the window; the conditions stay for the next time.
func (p *Panel) Close() {
	p.open = false
	for i := range p.in {
		p.in[i].Blur()
	}
}

// ---- searching ----

// search asks for a search with the conditions as they are now.
func (p *Panel) search() []Outcome { return p.wanted(p.seq.Add(1)) }

func (p *Panel) wanted(seq int64) []Outcome {
	p.busy = true
	return []Outcome{Wanted{
		seq:       seq,
		opts:      p.opts(),
		cancelled: func() bool { return p.seq.Load() != seq },
	}}
}

// Settled is called when the wait of t is over. It starts the search, unless
// more was typed since or the window was closed.
func (p *Panel) Settled(t Typed) []Outcome {
	if !p.open || t.seq != p.seq.Load() {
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
	p.busy = false
	p.res = f.res
	p.cursor = 0
	for i, h := range p.res.Hits {
		h.Skip = p.skipped[skipKey(h)]
		if keep != "" && skipKey(h) == keep {
			p.cursor = i
		}
	}
	if p.then != nil {
		at := p.then.at
		if at < len(p.res.Hits) && skipKey(p.res.Hits[at]) == p.then.key {
			at++
		}
		p.cursor = p.clampRow(at)
		p.then = nil
	}
	p.view.path = ""
}

// ---- conditions ----

// Input passes a key or a paste to the focused field.
func (p *Panel) Input(in keys.Event) []Outcome {
	f := &p.in[p.field]
	before := f.Value()
	f.Update(in)
	if f.Value() == before {
		return nil
	}
	p.busy = true
	return []Outcome{Typed{After: debounce, seq: p.seq.Add(1)}}
}

// FocusField moves the focus to field f (wrapping around).
func (p *Panel) FocusField(f int) {
	p.field = (f + NumFields) % NumFields
	for i := range p.in {
		if i == p.field {
			p.in[i].Focus()
		} else {
			p.in[i].Blur()
		}
	}
}

// ToggleCase, ToggleWord, ToggleRegex and ToggleKeepCase switch a condition
// and search again.
func (p *Panel) ToggleCase() []Outcome     { p.caseSens = !p.caseSens; return p.search() }
func (p *Panel) ToggleWord() []Outcome     { p.word = !p.word; return p.search() }
func (p *Panel) ToggleRegex() []Outcome    { p.regex = !p.regex; return p.search() }
func (p *Panel) ToggleKeepCase() []Outcome { p.keepCase = !p.keepCase; return p.search() }

// ---- matched lines ----

// Cur is the selected hit, or nil.
func (p *Panel) Cur() *Hit {
	if p.cursor < 0 || p.cursor >= len(p.res.Hits) {
		return nil
	}
	return p.res.Hits[p.cursor]
}

func (p *Panel) clampRow(i int) int { return min(max(i, 0), max(0, len(p.res.Hits)-1)) }

// Move moves the selection by d lines, Page by d pages.
func (p *Panel) Move(d int) { p.cursor = p.clampRow(p.cursor + d) }
func (p *Panel) Page(d int) { p.Move(d * max(1, p.bodyH-1)) }

func skipKey(h *Hit) string { return fmt.Sprintf("%s\x00%d", h.Path, h.Row) }

// ToggleSkip leaves the selected line out of the replacement, or puts it back.
func (p *Panel) ToggleSkip() {
	if h := p.Cur(); h != nil {
		h.Skip = !h.Skip
		if h.Skip {
			p.skipped[skipKey(h)] = true
		} else {
			delete(p.skipped, skipKey(h))
		}
	}
}

// Counts returns the number of lines that will be replaced and the number
// left out.
func (p *Panel) Counts() (target, skipped int) {
	for _, h := range p.res.Hits {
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
	case i < 0 || i >= len(p.res.Hits):
		return nil
	case i == p.cursor:
		return p.Choose()
	}
	p.cursor = i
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
	if p.busy {
		return refused(msg.T(dict.Dict.SearchBusy))
	}
	if p.res.Truncated {
		return refused(msg.T1(dict.Dict.SearchTooMany, MaxHits))
	}
	var hits []*Hit
	for _, h := range p.res.Hits {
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
	if p.busy {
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
	then := next{at: p.cursor, key: skipKey(h)}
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
