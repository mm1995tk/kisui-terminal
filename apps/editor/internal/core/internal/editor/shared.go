package editor

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
)

// Build is what the UI that makes the core says about the build it runs in.
// The core does not know the release channel or where the version comes from;
// it uses these values and nothing else.
type Build struct {
	// Config tells the configuration which directory is the user's and what its
	// defaults are (see config.Options).
	Config config.Options
	// Version is the build's version as the status line shows it and as the
	// agent is told it, such as "v0.1 (be64521)".
	Version string
}

// Shared is what the whole process has one of: the open files
// (the buffer pool) and the build. The TUI makes one core and
// with it one Shared (New).
//
// The theme and the UI language are process-wide too, but they are set where
// they always were: the theme by the UI (Port.SetPalette) and the
// language by Port.ConfigRead when a core reads its config.
type Shared struct {
	Buffers *buffer.Pool // the open files, so that a file open in several cores is one text
	Build   Build        // what the UI says about the build, for every core
}

// NewShared makes the process-wide parts, with the build the UI runs in.
func NewShared(b Build) *Shared {
	shared := Shared{Buffers: buffer.NewPool(), Build: b}
	return &shared
}

// build is the build the UI said it runs in. A core made without Shared has
// none.
func (a *State) build() Build {
	if a.shared == nil {
		return Build{
			Config:  config.Options{DirSuffix: "", Sections: nil, NoProject: false},
			Version: "",
		}
	}
	return a.shared.Build
}

// buffers is the pool of open files. A core made without Shared has none: it
// opens each file for itself.
func (s *Shared) buffers() *buffer.Pool {
	if s == nil {
		return nil
	}
	return s.Buffers
}

// settleViews makes the cursors of the core's buffers fit the text, which
// another core that has the same file open may have edited since.
func (a *State) settleViews() {
	for _, t := range a.Tabs.All() {
		if t.Kind() == TabText {
			t.Buf.Settle()
		}
	}
}
