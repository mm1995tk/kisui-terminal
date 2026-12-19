package core

import "time"

// titleCopiedFor is how long the copy icon of the title row shows that the
// path was copied before it goes back.
const titleCopiedFor = 1500 * time.Millisecond

// titleCopied is the copy icon of a title row showing that the path of a file
// was just copied.
type titleCopied struct {
	path string // the file whose path was copied; "" = none
	seq  int    // bumped on every copy; the timer of an older one is dropped
}

// TitleCopiedFade puts the copy icon of copy seq back when it is still the
// one shown.
type TitleCopiedFade struct{ seq int }

func (TitleCopiedFade) isEvent() {}

// CopyActivePath copies the path of the current file relative to the root, as
// ":copy-rel" does (the copy icon in the title row), and the icon shows for a
// moment that it was copied.
func (a *Core) CopyActivePath() []Effect {
	p := a.activePath()
	a.copyPath(p, false)
	if p == "" {
		return nil
	}
	a.copied.seq++
	a.copied.path = p
	return []Effect{StartTimer{After: titleCopiedFor, Fire: TitleCopiedFade{seq: a.copied.seq}}}
}

func (a *Core) titleCopiedFaded(m TitleCopiedFade) {
	if m.seq == a.copied.seq {
		a.copied.path = ""
	}
}

// justCopied reports whether the path of the file at p was just copied.
func (a *Core) justCopied(p string) bool {
	return p != "" && a.copied.path == p
}
