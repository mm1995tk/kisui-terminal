package lspdata

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"

// PosOf is the position of p in b as the language servers count it.
func PosOf(b *buffer.Buffer, p buffer.Pos) Position {
	return Position{Line: p.Row, Character: ToUTF16(b.Lines[p.Row], p.Col)}
}

// PosIn is where p is in b, brought to its nearest line when b does not have
// that one.
func PosIn(b *buffer.Buffer, p Position) buffer.Pos {
	row := min(max(p.Line, 0), len(b.Lines)-1)
	return buffer.Pos{Row: row, Col: FromUTF16(b.Lines[row], p.Character)}
}

// EditsIn is the edits tes of the text of b.
func EditsIn(b *buffer.Buffer, tes []TextEdit) []buffer.Edit {
	out := make([]buffer.Edit, len(tes))
	for i, te := range tes {
		out[i] = buffer.Edit{Start: PosIn(b, te.Range.Start), End: PosIn(b, te.Range.End), Text: te.NewText}
	}
	return out
}
