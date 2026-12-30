package desk

// ShowMatch brings the line row of t, which a match is on, into view: to the middle when
// it is out of it, or in the rows at the top that the find box may be over (over of them).
// rows is the rows of the editor, and h what hangs under the lines of the file of t.
func (s *State) ShowMatch(t *Tab, row, rows, over int, h Hang) {
	s.follow = true
	file := t.File()
	b := file.Buf
	away := func(at int) bool { return at < min(over, rows/2) || at >= rows }
	dv := s.DiffFor(file, h)
	if dv == nil {
		if away(h.Rows.RowOf(b.ScrollRow, row)) {
			b.ScrollRow = max(0, row-rows/2)
		}
		return
	}
	// the view of a diff has rows of its own
	at := dv.NewRow(row)
	if t.IsBase() {
		at = dv.OldRow(row)
	}
	if away(at - dv.Start(b.ScrollRow)) {
		dv.SetTop(b, at-rows/2, max(0, rows))
	}
}
