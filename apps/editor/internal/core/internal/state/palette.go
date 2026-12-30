package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// Palette is the palette (internal/core/internal/feature/palette) with what follows its
// answer. The palette says which row was picked or what was entered; what that
// means is known to who opened it, so it is kept here beside the state.
type Palette struct {
	palette.State

	OnPick   func(index int) []Effect           // what a pick from the list (Pick) does
	onSubmit func(value string) []Effect        // what the answer to the question (Ask) does
	onWanted func(lspui.SymbolsWanted) []Effect // what asks for the rows of the list again (pickLive)
	yanks    *yanks.List                        // the texts of the rows, while they are those of the history of yanks
}

func newPalette() *Palette {
	p := Palette{State: palette.New(), OnPick: nil, onSubmit: nil, onWanted: nil, yanks: nil}
	return &p
}

// Show opens the palette on the files under root and the commands, with initial
// typed in: Space f, or with ">" the command palette.
func (p *Palette) Show(root, initial string) []Effect {
	p.State.Show(root, initial)
	p.yanks = nil
	return nil
}

// Ask opens the palette as a question; onSubmit receives what is entered.
func (p *Palette) Ask(prompt msg.Msg, initial string, onSubmit func(string) []Effect) []Effect {
	p.State.Ask(prompt, initial)
	p.yanks = nil
	p.onSubmit = onSubmit
	return nil
}

// Pick opens the palette as a list to pick from; onPick receives the index into
// items.
func (p *Palette) Pick(title msg.Msg, items []palette.Item, onPick func(int) []Effect) []Effect {
	p.State.Pick(title, items)
	p.OnPick, p.yanks = onPick, nil
	return nil
}

// pickLive is Pick for a list that a language server filters (paletteDid,
// lspui.Relist): onWanted asks it for the rows that match the input.
func (p *Palette) pickLive(title msg.Msg, onPick func(int) []Effect, onWanted func(lspui.SymbolsWanted) []Effect) []Effect {
	p.State.PickLive(title)
	p.OnPick, p.onWanted, p.yanks = onPick, onWanted, nil
	return nil
}

// paletteDid does what the outcomes of the palette ask of the editor.
func (a *State) paletteDid(outcomes []palette.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case palette.Picked:
			if y := a.pal.yanks; y != nil {
				effs = append(effs, a.pickYank(y.All()[o.Index], o.Key)...)
			} else if a.pal.OnPick != nil {
				effs = append(effs, a.pal.OnPick(o.Index)...)
			}
		case palette.Answered:
			if a.pal.onSubmit != nil {
				effs = append(effs, a.pal.onSubmit(o.Text)...)
			}
		case palette.Open:
			a.desk.MarkJump(a.Cur())
			if a.OpenFile(filepath.Join(a.root, o.File)) {
				a.gotoPlace(a.CurText(), o.Line, o.Col)
				effs = append(effs, a.SetFocus(regions.FocusEditor)...)
			}
		case palette.Run:
			effs = append(effs, a.commands[o.Index].run(a)...)
		case palette.Line:
			effs = append(effs, a.ExecCommand(o.Text)...)
		case palette.Typed:
			effs = append(effs, a.lspDid(a.lspUI.Symbols().Typed())...)
		}
	}
	return effs
}

// gotoPlace puts the cursor of t on line and col, counted from 1 and kept in the
// text. Without a line (0) it stays where it is.
func (a *State) gotoPlace(t *desk.Tab, line, col int) {
	if t == nil || line == 0 {
		return
	}
	b := t.Buf
	b.GotoLine(line)
	if col > 0 {
		row := b.Cur.Row
		b.SetCursor(row, buffer.VisualCol(b.Lines[row], min(col-1, len(b.Lines[row]))), false)
	}
	a.desk.Follow()
}

// paletteCommands is the commands as the palette lists them.
func (a *State) paletteCommands() []palette.Command {
	cmds := make([]palette.Command, len(a.commands))
	for i, c := range a.commands {
		cmds[i] = palette.Command{Name: c.Name, Key: c.Key}
	}
	return cmds
}

// paletteInput passes a key or a paste to the open palette.
func (a *State) paletteInput(in keys.Event) []Effect {
	if k, ok := in.(keys.Key); ok && a.pal.yanks.Page(k.String()) {
		return nil
	}
	return a.paletteDid(a.pal.Take(a.pasted(in), a.paletteCommands()))
}

// PaletteWidth is the width of the palette window.
func (a *State) PaletteWidth() int { return frame.Clamp(a.regions.Sizes().ScreenW*3/5, 30, 100) }

// fitPalette filters the palette's list and sizes its input, while it is open.
func (a *State) fitPalette() {
	if a.pal.Open() {
		a.pal.Fit(a.paletteCommands(), a.PaletteWidth())
		a.fitYanks()
	}
}
