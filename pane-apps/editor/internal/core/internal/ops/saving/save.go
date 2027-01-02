package saving

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// errUnnamed is the reason a text without a file name was not written: the person has to
// give it a name first. It is never shown.
var errUnnamed = errors.New("the text has no file name")

// Saves writes the texts to their files, when the person asks for it and by itself
// (auto-save), and reads them again. It says on the status line how a save went, and gives
// the reason when a file could not be written to a caller that goes on only when it was.
type Saves struct {
	disk   stage.Disk
	pal    *ops.Palette                      // asks for the name of a text
	ask    *ask.State[func() []event.Effect] // auto-save waits while the person may discard the changes
	editor *settings.Editor
}

// NewSaves is what writes the files of disk.
func NewSaves(disk stage.Disk, pal *ops.Palette, ask *ask.State[func() []event.Effect], editor *settings.Editor) Saves {
	return Saves{disk: disk, pal: pal, ask: ask, editor: editor}
}

// Save writes the current file, asking for a name when it has none. Until the name is
// given its changes are not written, which is errUnnamed.
func (s Saves) Save() ([]event.Effect, error) {
	t := s.disk.Desk.CurText()
	if t == nil {
		return nil, nil
	}
	if t.Buf.Path == "" {
		effs := s.SaveAs()
		if t.Dirty() {
			return effs, errUnnamed
		}
		return effs, nil
	}
	return nil, s.disk.Save(t)
}

// SaveAs asks for the name to write the current text under.
func (s Saves) SaveAs() []event.Effect {
	t := s.disk.Desk.CurText()
	if t == nil {
		return nil
	}
	if t.Buf.ReadOnly {
		s.disk.Status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	if t.Buf.NotUTF8 {
		s.disk.Status.Fail(msg.Err(dict.Dict.BufferNotUTF8))
		return nil
	}
	initial := s.disk.Tree.TargetDir() + string(filepath.Separator)
	if t.Buf.Path != "" {
		initial = t.Buf.Path
	}
	return s.pal.Ask(msg.T(dict.Dict.SaveAs), initial, func(v string) []event.Effect {
		return s.SaveTo(t, v)
	})
}

// SaveTo writes t to the file v, from the folder of the editor on.
func (s Saves) SaveTo(t *desk.Tab, v string) []event.Effect {
	if t.Buf.ReadOnly {
		// the HEAD view of diff mode: it is no file, and naming it one would end the view
		s.disk.Status.Fail(msg.Err(dict.Dict.BufferReadOnly))
		return nil
	}
	if t.Buf.NotUTF8 {
		// its characters are lost in the text, so a copy of it would not be the file
		s.disk.Status.Fail(msg.Err(dict.Dict.BufferNotUTF8))
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if !filepath.IsAbs(v) {
		v = filepath.Join(s.disk.Root, v)
	}
	s.disk.SaveAs(t, v)
	return nil
}

// Schedule starts a timer for every named tab edited since the last
// call. The timer is ignored if the buffer changed again before it fires. While
// the person is asked about discarding the changes none is started, and the first
// call after they are kept makes up for it.
func (s Saves) Schedule() []event.Effect {
	if !s.editor.AutoSave || s.ask.MayDiscard() {
		return nil
	}
	var effs []event.Effect
	for _, d := range s.disk.Desk.TimeSaves() {
		effs = append(effs, event.StartTimer{After: s.editor.AutoSaveDelay, Fire: event.AutoSaveDue{SaveDue: d}})
	}
	return effs
}

// Due does what the timer m of Schedule is for.
func (s Saves) Due(m event.AutoSaveDue) []event.Effect {
	if s.ask.MayDiscard() {
		s.disk.Desk.PutOff(m.SaveDue)
		return nil
	}
	if t := s.disk.Desk.TakeDue(m.SaveDue); t != nil {
		s.disk.Save(t)
	}
	return nil
}

// Reload reads the current file from the disk again, whatever is not saved.
func (s Saves) Reload() {
	t := s.disk.Desk.CurTab()
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" {
		return
	}
	if err := t.Reload(); err != nil {
		s.disk.Status.Fail(err)
		return
	}
	s.disk.Status.Info(msg.T(dict.Dict.ExReloaded))
}
