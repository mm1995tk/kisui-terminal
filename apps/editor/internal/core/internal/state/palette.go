package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
)

// Palette is the palette (internal/core/internal/feature/palette) with what follows its
// answer. The palette says which row was picked or what was entered; what that
// means is known to who opened it, so it is kept here beside the state.
type Palette struct {
	palette.State

	OnPick   func(index int) []event.Effect    // what a pick from the list (Pick) does
	onSubmit func(value string) []event.Effect // what the answer to the question (Ask) does
	yanks    *yanks.List                       // the texts of the rows, while they are those of the history of yanks
}

func newPalette() *Palette {
	p := Palette{State: palette.New(), OnPick: nil, onSubmit: nil, yanks: nil}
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
	p.OnPick, p.yanks = onPick, nil
	return nil
}

// pickLive is Pick for a list that a language server filters (paletteDid,
// lspui.Relist).
func (p *Palette) pickLive(title msg.Msg, onPick func(int) []event.Effect) []event.Effect {
	p.State.PickLive(title)
	p.OnPick, p.yanks = onPick, nil
	return nil
}

// Take passes a key or a paste to the open palette. in is as a one-line field takes it
// (State.pasted).
func (p *Palette) Take(in keys.Event, commands []palette.Command) []palette.Outcome {
	if k, ok := in.(keys.Key); ok && p.yanks.Page(k.String()) {
		return nil
	}
	return p.State.Take(in, commands)
}

// paletteDid does what the outcomes of the palette ask of the editor.
func (a *State) paletteDid(outcomes []palette.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case palette.Picked:
			if y := a.pal.yanks; y != nil {
				effs = append(effs, a.edited(a.YankPicker().picked(y.All()[o.Index], o.Key))...)
			} else if a.pal.OnPick != nil {
				effs = append(effs, a.pal.OnPick(o.Index)...)
			}
		case palette.Answered:
			if a.pal.onSubmit != nil {
				effs = append(effs, a.pal.onSubmit(o.Text)...)
			}
		case palette.Open:
			files := a.files()
			files.GoTo(filepath.Join(a.root, o.File), func(t *desk.Tab) { files.PutAt(t, o.Line, o.Col) })
		case palette.Run:
			effs = append(effs, a.operate(a.settings.commands[o.Index].Cmd, a.settings.commands[o.Index].Ex)...)
		case palette.Line:
			effs = append(effs, a.ExecCommand(o.Text)...)
		case palette.Typed:
			effs = append(effs, a.language().popupsDid(a.lang.Popups().Symbols().Typed())...)
		}
	}
	return effs
}

// paletteWidth is the width of the palette window on a screen of the size s.
func paletteWidth(s frame.Sizes) int { return frame.Clamp(s.ScreenW*3/5, 30, 100) }

// fitIn filters the list of commands and sizes the input for a screen of the size s, while
// the palette is open.
func (p *Palette) fitIn(s frame.Sizes, commands []palette.Command) {
	if p.Open() {
		p.Fit(commands, paletteWidth(s))
		p.fitYanks(s.ScreenH)
	}
}
