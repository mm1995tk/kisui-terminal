package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/prhost"
)

// ptrq.go is what the pointer does to the state, once mouse.go has found out
// where it is: the wheel and the clicks in the side bar and in the editor, the
// hover popup and the review card it opens. mouse.go keeps the cells (the
// layout, the regions); these take rows and columns of a region.

// WheelSide scrolls the side bar by wheel rows: the file tree, or the changed
// files below it in the diff mode, which row (of the screen's body) is over.
// bodyH is the height of the body.
func (a *Core) WheelSide(row, bodyH, wheel int) {
	e := a.Explorer
	if a.ChangesListShown() && row >= a.ExplorerH() {
		g := &a.Gd
		body := bodyH - a.ExplorerH() - 1
		g.scroll = Clamp(g.scroll+wheel, 0, max(0, len(g.vis())-body))
		g.keepSelVisible(body)
	} else {
		eh := a.ExplorerH()
		e.Scroll = Clamp(e.Scroll+wheel, 0, max(0, len(e.Flat)-(eh-1)))
		e.Sel = Clamp(e.Sel, e.Scroll, e.Scroll+eh-2)
	}
}

// WheelEditor scrolls the current text tab by wheel rows.
func (a *Core) WheelEditor(wheel int) {
	if t := a.Cur(); t != nil {
		switch t.Kind {
		case TabText:
			if a.FullPreview(t) {
				a.WheelPreview(wheel)
				break
			}
			if dv := a.DiffFor(t); dv != nil && len(dv.NewIdx) > 0 {
				dv.wheel(t.Buf, wheel, diffRows(a.EditRows()))
				break
			}
			t.Buf.ScrollRow = Clamp(t.Buf.ScrollRow+wheel, 0, a.maxScrollRow(t, a.EditRows()))
		case TabImage:
			// an image does not scroll
		}
	}
}

// WheelPreview scrolls the Markdown preview of the current tab by wheel rows
// of the rendered document, and leaves the cursor where it is.
func (a *Core) WheelPreview(wheel int) {
	if t := a.Cur(); t != nil && t.Kind == TabText && t.Md.Mode != PreviewOff {
		t.Md.Top = max(0, t.Md.Top+wheel) // BuildPreviewPane clamps it to the end
	}
}

// ClickSide is a left press on row sy of the side bar (double: the second
// press of a double click).
func (a *Core) ClickSide(sy int, double bool) []Effect {
	if a.ChangesListShown() && sy >= a.ExplorerH() {
		g := &a.Gd
		if vis, i := g.vis(), sy-1-a.ExplorerH()+g.scroll; sy > a.ExplorerH() && i < len(vis) {
			r := vis[i]
			g.selectRow(r)
			if g.Rows[r].file < 0 {
				g.setFolder(r, g.closed[g.Rows[r].path])
				return a.SetFocus(FocusChanges)
			}
			return a.OpenChange(g.Files[g.Sel])
		}
		return a.SetFocus(FocusChanges)
	}
	row := sy - 1 + a.Explorer.Scroll
	if sy >= 1 && row < len(a.Explorer.Flat) {
		a.Explorer.Sel = row
		n := a.Explorer.Flat[row]
		switch {
		case n.isDir:
			a.Explorer.Toggle(n)
		case !double:
			a.openTransient(n.Path)
		case a.OpenFile(n.Path):
			return a.SetFocus(FocusEditor)
		}
	}
	return a.SetFocus(FocusExplorer)
}

// HoverByPointer reports whether the open hover popup was opened by the
// pointer (it hangs from the character under it, not from the cursor).
func (a *Core) HoverByPointer() bool { return a.Hover.At != nil }

// staleMouseHover drops a mouse hover that is pending: the reply or the
// timer of the word the pointer rested on is for a place that is gone, and
// the word is forgotten so that resting on it again asks anew.
func (a *Core) staleMouseHover() {
	a.Hover.Seq++
	a.Hover.Word = WordSpan{Row: 0, Start: 0, End: 0}
}

// CloseHover closes the hover popup.
func (a *Core) CloseHover() { a.Hover.Text, a.Hover.At = "", nil }

// PointerMoved ends the pointer's hover: a pending one is stale, the word it
// belonged to and the cell it rested on are forgotten, and an open popup closes.
func (a *Core) PointerMoved() {
	a.staleMouseHover()
	a.Hover.Cell = ScreenPt{X: -1, Y: -1}
	a.Hover.posOK = false
	a.CloseHover()
}

// ScrollCard scrolls the open review card by d rows.
func (a *Core) ScrollCard(d int) { a.Card.scroll = max(0, a.Card.scroll+d) }

// CloseCard closes the review card.
func (a *Core) CloseCard() { a.Card = nil }

// ShowCard opens the review thread th of the file path as a card anchored at
// the screen cell (x, y); byPointer says the pointer's hover opened it.
func (a *Core) ShowCard(th *prhost.Thread, path string, x, y int, byPointer bool) {
	screenPt := ScreenPt{X: x, Y: y}
	prCard := PrCard{
		Thread:    th,
		Path:      a.RepoPath(path),
		ByPointer: byPointer,
		At:        &screenPt,
		scroll:    0,
	}
	a.Card = &prCard
}

// CardOnThread reports whether the open card is on the thread th.
func (a *Core) CardOnThread(th *prhost.Thread) bool { return a.Card != nil && a.Card.Thread == th }

// PointerCard reports whether the open card was opened by the pointer's hover.
func (a *Core) PointerCard() bool { return a.Card != nil && a.Card.ByPointer }

// RestedOn reports whether the pointer rested on the cell pt last time, and
// remembers pt as the cell it rests on.
func (a *Core) RestedOn(pt ScreenPt) bool {
	if pt == a.Hover.Cell {
		return true
	}
	a.Hover.Cell = pt
	return false
}

// PointerRests is the pointer resting on a cell of the editor, over the
// character at pos (ok: there is one), whose word is
// word (ok: there is one). inBox says it is on the open hover popup. It
// starts the dwell timer for the word, or leaves a popup that the pointer is
// reading or whose word it is still on.
func (a *Core) PointerRests(pos buffer.Pos, word WordSpan, ok, inBox bool) []Effect {
	a.Hover.pos, a.Hover.posOK = pos, ok
	if a.Hover.Text != "" && inBox {
		return nil // reading it (the wheel scrolls it); whatever hides below is not asked about
	}
	if a.Hover.Text != "" && a.Hover.At != nil {
		// A pointer popup also stays while the pointer is on the word it describes.
		if ok && word == a.Hover.Word {
			return nil
		}
		a.CloseHover()
	} else if ok && word == a.Hover.Word {
		return nil // the timer for this word is already running
	}
	a.staleMouseHover()
	if !ok {
		return nil
	}
	a.Hover.Word = word
	seq := a.Hover.Seq
	return []Effect{StartTimer{After: hoverDelay, Fire: HoverDwell{Seq: seq}}}
}

// ClosePalette closes the palette.
func (a *Core) ClosePalette() { a.Pal.Close() }

// SearchScroll moves the project search's selection by d rows.
func (a *Core) SearchScroll(d int) { a.Search.move(d) }

// SearchClick is a left press on the screen cell (x, y) with the project
// search open: outside its box it closes.
func (a *Core) SearchClick(x, y int) {
	s := a.Search
	r := s.rect
	if x < r[0] || x >= r[0]+r[2] || y < r[1] || y >= r[1]+r[3] {
		s.close()
	}
}

// ScrollHover scrolls the hover popup by d rows. How far it can go depends on
// the popup's size on the UI's screen, so the UI keeps the scroll inside the
// rows (SetHoverTop) when it fits the popup.
func (a *Core) ScrollHover(d int) { a.Hover.Scroll = max(0, a.Hover.Scroll+d) }

// HoverCellWord is the character under the cell the pointer last rested on
// and the word it belongs to. ok is false when the pointer is not on text.
func (a *Core) HoverCellWord() (buffer.Pos, WordSpan, bool) {
	t := a.CurText()
	pos := a.Hover.pos
	if t == nil || !a.Hover.posOK || pos.Row < 0 || pos.Row >= len(t.Buf.Lines) || pos.Col < 0 || pos.Col >= len(t.Buf.Lines[pos.Row]) {
		return buffer.Pos{Row: 0, Col: 0}, WordSpan{Row: 0, Start: 0, End: 0}, false
	}
	s, e := buffer.WordRange(t.Buf.Lines[pos.Row], pos.Col)
	return pos, NewWordSpan(pos.Row, s, e), true
}

// SelectWordAtPointer is the second press of a double click in the editor,
// right after the press put the cursor under the pointer: it selects the word
// there (`miw`). In a diff it works on the side that has the cursor.
func (a *Core) SelectWordAtPointer() {
	t := a.CurText()
	if t == nil {
		return
	}
	b := t.Buf
	if lt := a.DiffLeft(t); lt != nil {
		b = lt.Buf
	}
	b.SelectWordAtCursor()
}
