package ops

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
)

// Palette is the palette (internal/core/internal/feature/palette) with what follows its
// answer. The palette says which row was picked or what was entered; what that
// means is known to who opened it, so it is kept here beside what the palette shows.
type Palette struct {
	palette.State

	onPick   func(index int) []event.Effect    // what a pick from the list (Pick) does
	onSubmit func(value string) []event.Effect // what the answer to the question (Ask) does
	yanks    *yanks.List                       // the texts of the rows, while they are those of the history of yanks
}

// NewPalette is a closed palette.
func NewPalette() *Palette {
	p := Palette{State: palette.New(), onPick: nil, onSubmit: nil, yanks: nil}
	return &p
}

// Show opens the palette on the files under root and the commands, with initial
// typed in: Space f, or with ">" the command palette.
func (p *Palette) Show(root, initial string) []event.Effect {
	p.State.Show(root, initial)
	p.yanks = nil
	return nil
}

// Ask opens the palette as a question; onSubmit receives what is entered.
func (p *Palette) Ask(prompt msg.Msg, initial string, onSubmit func(string) []event.Effect) []event.Effect {
	p.State.Ask(prompt, initial)
	p.yanks = nil
	p.onSubmit = onSubmit
	return nil
}

// Pick opens the palette as a list to pick from; onPick receives the index into
// items.
func (p *Palette) Pick(title msg.Msg, items []palette.Item, onPick func(int) []event.Effect) []event.Effect {
	p.State.Pick(title, items)
	p.onPick, p.yanks = onPick, nil
	return nil
}

// PickLive is Pick for a list that a language server filters as the person types: it opens
// empty, and each answer of the server fills it (lspui.Relist).
func (p *Palette) PickLive(title msg.Msg, onPick func(int) []event.Effect) []event.Effect {
	p.State.PickLive(title)
	p.onPick, p.yanks = onPick, nil
	return nil
}

// PickYank is Pick for the texts of the history of yanks that shown has, whose rows are items.
// The whole text of the selected row is shown under the list.
func (p *Palette) PickYank(title msg.Msg, items []palette.Item, shown *yanks.List) []event.Effect {
	p.Pick(title, items, nil)
	p.yanks = shown
	return nil
}

// Yanks is the texts of the rows, nil while they are not those of the history of yanks.
func (p *Palette) Yanks() *yanks.List { return p.yanks }

// Picked does what a pick of row i is for.
func (p *Palette) Picked(i int) []event.Effect {
	if p.onPick == nil {
		return nil
	}
	return p.onPick(i)
}

// Answered does what the answer text to the question is for.
func (p *Palette) Answered(text string) []event.Effect {
	if p.onSubmit == nil {
		return nil
	}
	return p.onSubmit(text)
}

// Take passes a key or a paste to the open palette. A paste has its line breaks taken out
// already, as a one-line field takes it.
func (p *Palette) Take(in keys.Event, commands []palette.Command) []palette.Outcome {
	if k, ok := in.(keys.Key); ok && p.yanks.Page(k.String()) {
		return nil
	}
	return p.State.Take(in, commands)
}

// PaletteWidth is the width of the palette window on a screen of the size s.
func PaletteWidth(s frame.Sizes) int { return frame.Clamp(s.ScreenW*3/5, 30, 100) }

// FitIn filters the list of commands and sizes the input for a screen of the size s, while
// the palette is open.
func (p *Palette) FitIn(s frame.Sizes, commands []palette.Command) {
	if p.Open() {
		p.Fit(commands, PaletteWidth(s))
		p.fitYanks(s.ScreenH)
	}
}

// fitYanks makes the text under the list that of the selected row, and as high
// as a screen of screenH rows has room for.
func (p *Palette) fitYanks(screenH int) {
	if p.yanks == nil {
		return
	}
	_, items, _ := p.InView()
	const around = 8 // the rows of the palette besides the two, and those above it
	p.yanks.Fit(p.Selected(), screenH-len(items)-around)
}
