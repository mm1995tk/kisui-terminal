package desk

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// head.go is the right side of diff mode when it is HEAD (RightHead): a
// changed file is shown as HEAD has it, read-only, in place of the file.
//
// Each open tab of a changed file gets a HEAD view (Tab.head): a tab of its
// own, not one of All, whose buffer holds the file at the commit HEAD and
// refuses every edit. Cur (and so CurText, the keys and the drawing) gives
// the HEAD view in place of the tab, so the diff, the cursor, the search and
// the review work on it as they do on the file; what manages the tabs (closing,
// the last file, the split) and what follows the files (saving, the language
// servers, watching the disk) keeps to the tabs themselves, which stay as they
// are. SyncHeads makes and drops the views after every message.

// Shown is what is shown for t: its HEAD view while diff mode shows HEAD on
// the right and t's file is one of the changes, t itself otherwise.
func (s *State) Shown(t *Tab) *Tab {
	if t.IsText() && t.head.tab != nil && s.diff.HeadShown() && t.head.rev == s.diff.Head() {
		return t.head.tab
	}
	return t
}

// SyncHeads gives every open tab of a changed file its HEAD view while diff
// mode shows HEAD on the right (made again when HEAD moved), and drops them
// otherwise. A new view starts where the tab is.
func (s *State) SyncHeads() {
	on := s.diff.HeadShown()
	for _, t := range s.tabs.All() {
		if t.Kind() != TabText {
			continue
		}
		f := s.diff.ByAbs()[t.Buf.Path]
		if !on || t.Buf.Path == "" || !hasHeadView(f) {
			t.head.tab, t.head.rev = nil, ""
			continue
		}
		if t.head.tab != nil && t.head.rev == s.diff.Head() {
			continue
		}
		h := NewTab(buffer.NewReadOnly(t.Buf.Path, s.headText(f)))
		h.Buf.IndentLike(t.Buf)
		h.Buf.Cur = h.Buf.ClampPos(buffer.Pos{Row: t.Buf.Cur.Row, Col: 0})
		h.Buf.ScrollRow = min(t.Buf.ScrollRow, max(0, len(h.Buf.Lines)-1))
		t.head.tab, t.head.rev = h, s.diff.Head()
		s.follow = true
	}
}

// hasHeadView reports whether the changed file f is shown as HEAD has it
// while diff mode shows HEAD on the right: a text file that HEAD has.
func hasHeadView(f *diff.File) bool {
	return f != nil && f.Status != "binary" && f.Status != "deleted"
}

// headText is the file of f at the commit HEAD ("" when git cannot show it).
func (s *State) headText(f *diff.File) string {
	if out, err := extcmd.Run(s.Top(), nil, "git", "show", s.diff.Head()+":"+f.Path()); err == nil {
		return string(out)
	}
	return ""
}

// Heads is the HEAD views of the open tabs.
func (s *State) Heads() []*Tab {
	var out []*Tab
	for _, t := range s.tabs.All() {
		if t.IsText() && t.head.tab != nil {
			out = append(out, t.head.tab)
		}
	}
	return out
}

// Lines is the lines of the file at path as the editor would show it:
// its open tab's (with the edits not saved yet), HEAD's when diff mode shows
// HEAD on the right and the file is one of the changes (the tab opened for it
// will show that), or the disk's.
func (s *State) Lines(path string) ([][]rune, error) {
	if t := s.TextTab(path); t != nil {
		return s.Shown(t).Buf.Lines, nil
	}
	if f := s.diff.ByAbs()[path]; s.diff.HeadShown() && hasHeadView(f) {
		return buffer.NewReadOnly(path, s.headText(f)).Lines, nil
	}
	b, err := buffer.Open(path)
	if err != nil {
		return nil, err
	}
	return b.Lines, nil
}

// TakeRefused says why texts refused an edit since the last call: they are read-only,
// locked while a tour is on, or of a file that is not UTF-8.
func (s *State) TakeRefused() []Outcome {
	var outs []Outcome
	take := func(b *buffer.Buffer, why dict.Sentence) {
		if b.Refused {
			b.Refused = false
			outs = append(outs, Failed{Err: msg.Err(why)})
		}
	}
	if t := s.CurText(); t != nil && t.view != nil && t.view.Left != nil {
		take(t.view.Left.Buf, dict.Dict.DiffReadOnlyLeft)
	}
	for _, h := range s.Heads() {
		take(h.Buf, dict.Dict.DiffReadOnly)
	}
	for _, t := range s.tabs.All() {
		if t.IsText() {
			why := dict.Dict.ReadOnlyInTour
			if t.Buf.NotUTF8 {
				why = dict.Dict.BufferNotUTF8
			}
			take(t.Buf, why)
		}
	}
	return outs
}

// Lock makes the open files refuse edits (on), or take them again.
func (s *State) Lock(on bool) {
	for _, t := range s.tabs.All() {
		if t.IsText() {
			t.Buf.Locked = on
		}
	}
}
