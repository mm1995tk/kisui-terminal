package desk

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// MaxOpenSize is the largest file (in bytes) the editor opens as text.
const MaxOpenSize = 10 << 20

// Tab is the tab of the file at path (absolute), nil when it is not open.
func (s *State) Tab(path string) *Tab {
	for _, t := range s.tabs.All() {
		if t.Path() == path {
			return t
		}
	}
	return nil
}

// TextTab is the text tab of the file at path, also when it was opened by another
// name of the file (a symbolic link), or nil when it is not open.
func (s *State) TextTab(path string) *Tab {
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText && SameFile(t.Path(), path) {
			return t
		}
	}
	return nil
}

// SameFile reports whether the paths a and b name one file, also when one of
// them goes through a symbolic link.
func SameFile(a, b string) bool {
	if a == b {
		return true
	}
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	return err == nil && os.SameFile(sa, sb)
}

// Add opens t as the last tab and shows it.
func (s *State) Add(t *Tab) []Outcome {
	s.tabs.Add(t)
	s.follow = true
	return []Outcome{Opened{Tab: t}}
}

// Show shows the open tab t in the focused pane. When the other pane shows it, Settle
// moves the focus there instead.
func (s *State) Show(t *Tab) { s.tabs.Show(t) }

// Open shows the file at path, opening a tab for it unless one is open. ok is
// whether the file is shown.
func (s *State) Open(path string) (outs []Outcome, ok bool) {
	abs, _ := filepath.Abs(path)
	if t := s.Tab(abs); t != nil {
		s.Show(t)
		t.Keep()
		return []Outcome{Reveal{Path: abs}}, true
	}
	if st, err := os.Stat(abs); err == nil {
		switch {
		case st.IsDir():
			return []Outcome{Reveal{Path: abs}}, false
		case picture.Readable(abs):
			return append(s.Add(NewImageTab(picture.Load(abs))), Reveal{Path: abs}), true
		case !st.Mode().IsRegular():
			return []Outcome{Failed{Err: msg.Err1(dict.Dict.NotRegular, s.rel(abs))}}, false
		case st.Size() > MaxOpenSize:
			return []Outcome{Failed{Err: msg.Err1(dict.Dict.FileTooLarge, s.rel(abs))}}, false
		}
	}
	b, err := s.files.Open(abs)
	if err != nil {
		return []Outcome{Failed{Err: err}}, false
	}
	outs = append(s.Add(NewTab(b)), Reveal{Path: abs})
	if b.NotUTF8 {
		outs = append(outs, Notice{Msg: msg.T(dict.Dict.BufferNotUTF8), Bad: true})
	}
	return outs, true
}

// OpenTransient opens path as the transient tab, which takes the place of the
// previous transient tab. A file already open is just shown as it is.
func (s *State) OpenTransient(path string) (outs []Outcome, ok bool) {
	abs, _ := filepath.Abs(path)
	if t := s.Tab(abs); t != nil {
		s.Show(t)
		return []Outcome{Reveal{Path: abs}}, true
	}
	old := slices.IndexFunc(s.tabs.All(), (*Tab).Transient)
	if outs, ok = s.Open(abs); !ok {
		return outs, false
	}
	t := s.tabs.Cur()
	t.Lend()
	if old >= 0 {
		was := s.tabs.All()[old]
		s.tabs.Replace(was, t)
		outs = append(outs, s.release(was))
	}
	return outs, true
}

// OpenHere is Open for what acts on the focused pane (Ctrl+O, Ctrl+I): a file the
// other pane shows is swapped into this one.
func (s *State) OpenHere(path string) (outs []Outcome, ok bool) {
	abs, _ := filepath.Abs(path)
	if t := s.tabs.Other(); t != nil && t.Path() == abs {
		return s.ShowHere(t), true
	}
	return s.Open(path)
}

// Restart begins again with b, colored as the file name is, in the place of the
// current tab.
func (s *State) Restart(b *buffer.Buffer, name string) []Outcome {
	var outs []Outcome
	if old := s.Cur(); old != nil {
		outs = s.Close(old)
	}
	return append(outs, s.Add(newText(b, name))...)
}

// Close closes t, whatever is not saved. Nothing happens when it is not open.
func (s *State) Close(t *Tab) []Outcome {
	if !s.tabs.Has(t) {
		return nil
	}
	s.tabs.Close(t)
	return []Outcome{s.release(t)}
}

// CloseAllBut closes every tab but keep (nil: none stays).
func (s *State) CloseAllBut(keep *Tab) []Outcome {
	var outs []Outcome
	for _, t := range s.tabs.CloseAllBut(keep) {
		outs = append(outs, s.release(t))
	}
	return outs
}

// release lets go of the text of t, which was closed.
func (s *State) release(t *Tab) Outcome {
	if t.Kind() == TabText {
		t.Buf.Release()
	}
	return Closed{Tab: t}
}

// Leave lets go of every text, as the editor ends.
func (s *State) Leave() {
	for _, t := range s.tabs.All() {
		s.release(t)
	}
}

// Unsaved is how many of the open tabs but keep (nil: of all of them) have edits that
// are not in their files.
func (s *State) Unsaved(keep *Tab) int {
	n := 0
	for _, t := range s.tabs.All() {
		if t != keep && t.Dirty() {
			n++
		}
	}
	return n
}

// Move follows a rename of old to name on disk: the open text and image
// tabs on old, or on a file under old, move to the new path.
func (s *State) Move(old, name string) {
	for _, t := range s.tabs.All() {
		t.moved(old, name)
	}
}

// ---- after every message ----

// SettleTexts makes the cursors fit the texts, which another editor of the process
// that has the same file open may have edited since.
func (s *State) SettleTexts() {
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText {
			t.Buf.Settle()
		}
	}
}

// Settle follows what a message opened, closed, showed and edited: a transient tab
// that was edited stays, as does the file of the pane that is not looked at.
func (s *State) Settle() {
	for _, t := range s.tabs.All() {
		if t.Kind() == TabText && t.transient && t.Buf.Version != t.openedVer {
			t.Keep()
		}
	}
	s.tabs.Settle()
	if t := s.tabs.Other(); t != nil {
		t.Keep()
	}
}
