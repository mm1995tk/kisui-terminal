package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/embedding"
)

// NewField creates the core as a field (ops/embedding) of the App h. name is a file name,
// such as "query.sql", whose ending decides the syntax; no file of that name is read or
// written.
func NewField(p event.Port, h embedding.FieldHost, name string, b Build) (*State, error) {
	b.Config.NoProject = true
	a, err := build(NewShared(b), p, string(filepath.Separator), true)
	if err != nil {
		return nil, err
	}
	f := field.New(name)
	a.embedded = &f
	a.out.app = h
	a.Field().Start("")
	a.finishStart()
	return a, nil
}
