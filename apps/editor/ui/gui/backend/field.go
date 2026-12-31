package backend

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// field.go is what the session of a field (internal/core/internal/state/field.go) says to the window and
// hears from it besides what every session does.

var _ core.FieldHost = (*Session)(nil)

// fieldTold is the text of the field that the window has.
type fieldTold struct {
	n   int // of the last text the window gave (schema.FieldTextMsg.N)
	tab *core.Tab
	ver int
}

// FieldComplete asks the window what can be typed.
func (s *Session) FieldComplete(n int, text string, at int, explicit bool) {
	s.tell(schema.FieldCompleteMsg{T: "fieldComplete", N: n, Text: text, At: at, Explicit: explicit})
}

// FieldEscaped tells the window of an Esc that is not for the field.
func (s *Session) FieldEscaped() { s.tell(schema.FieldEscapedMsg{T: "fieldEscaped"}) }

// forField does what the message m asks of a field.
func (s *Session) forField(m schema.Request) []core.Effect {
	c := s.core
	switch m.T {
	case "fieldStart":
		c.Field().Start(m.Text)
		s.took(m.N)
	case "fieldSet":
		c.Field().Set(m.Text)
		s.took(m.N)
	case "fieldPick":
		text, _, _ := c.Field().Text()
		from, to := c.Field().Picked()
		s.tell(schema.FieldPickedMsg{T: "fieldPicked", N: m.N, Text: text, From: from, To: to})
	case "fieldOffer":
		items := make([]core.FieldItem, len(m.Items))
		for i, it := range m.Items {
			items[i] = core.FieldItem{Label: it.Label, Detail: it.Detail, Insert: it.Insert}
		}
		return c.Field().Offer(m.N, m.From, items)
	}
	return nil
}

// took remembers that the window has the text as it is, its n-th.
func (s *Session) took(n int) {
	_, tab, ver := s.core.Field().Text()
	s.field = fieldTold{n: n, tab: tab, ver: ver}
}

// tellField tells the window the text of the field, if it changed since it was
// told last.
func (s *Session) tellField() {
	text, tab, ver := s.core.Field().Text()
	if tab == s.field.tab && ver == s.field.ver {
		return
	}
	s.took(s.field.n)
	s.tell(schema.FieldTextMsg{T: "fieldText", N: s.field.n, Text: text})
}
