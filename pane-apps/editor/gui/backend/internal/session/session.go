// Package session is the editor as its window has it: it takes the messages of the
// window (Handle), and says what is new on the screen as messages to it (Frame).
// It reads and writes nothing itself.
package session

import (
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/held"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// Host is what a session tells the program that runs it.
type Host struct {
	// Focused is called when the pane gets the keys.
	Focused func()
	// Unsaved is the line, with its line end, that tells whoever reads the
	// messages whether there are changes that closing the pane would lose. It is
	// part of the frame when that changes, also while no window is there.
	Unsaved func(on bool) []byte
	// Again is the line, with its line end, that asks to start the program again
	// once it has ended, and to hand left to it (Left). nil: it cannot be asked.
	Again func(left []byte) []byte
	// Left is what the program whose place this one takes handed on, or nil.
	Left []byte
}

// Session is one editor and the window that shows it. One goroutine has all of it,
// and runs what comes on Events; the others (the effects, and what the program reads)
// hand it functions to run with Post.
type Session struct {
	core   *core.State
	host   Host
	events chan func()
	over   chan struct{} // closed by End

	size    schema.Request // the last "size"
	layout  core.Layout
	focused bool // the pane has the keys
	split   bool // the window shows two panes

	opening []core.URLToOpen // asked of the window, whose answers are to come
	drag    dragging

	said     [][]byte // messages that are not of the frame, for before the next one
	sent     map[string]string
	texts    map[string]*text
	trees    map[string]*held.Tree
	scrolls  int // the scroll messages so far
	attached bool
	// sideAsked is whether the core asked for the side bar since the last frame.
	sideAsked bool
	// sideClosed is whether the window has the side out of sight (the side bar of
	// kisui-terminal is closed).
	sideClosed bool
	field      fieldTold
	unsaved    bool // what host.Unsaved was last asked for
	leaving    bool // the core said that the program may end
	// again is what the core hands to the program that takes the place of this
	// one, until it is written; nil = the program just ends.
	again []byte
}

// dragging is what the held button of the pointer moves.
type dragging struct {
	key  string // the text the press was on; "" = nothing follows the pointer
	name core.PopupName
}

// noDrag is a pointer that moves nothing.
var noDrag = dragging{key: "", name: ""}

// New is a session whose core is to come (Start): it is the Port of the core.
func New(host Host) *Session {
	var unknown schema.Request // nothing is known of the window yet
	session := Session{
		core:    nil,
		host:    host,
		events:  make(chan func(), 256),
		over:    make(chan struct{}),
		size:    unknown,
		layout:  core.Layout{SideShown: true, TermShown: false, ExplorerShare: 0, ResizeMode: false, TermInPane: true},
		focused: true,
		split:   false,
		opening: nil,
		drag:    noDrag,
		said:    nil, sent: nil, texts: nil, trees: nil, scrolls: 0, attached: false, sideAsked: false, sideClosed: false,
		field: fieldTold{n: 0, tab: nil, ver: 0}, unsaved: false, leaving: false, again: nil,
	}
	s := &session
	s.forget()
	return s
}

// Start takes the core, and starts what runs beside it all the time.
func (s *Session) Start(c *core.State) {
	s.core = c
	if c.Facts().Single {
		s.layout.SideShown = false
	}
	if c.Facts().Field {
		s.took(0)
	}
	s.pushLayout()
	s.Update(core.ReleasesReported{On: true})
	s.Update(core.RestartReported{On: s.host.Again != nil})
	if s.host.Left != nil {
		s.apply(func() []core.Effect { return c.Resume(s.host.Left) })
	}
	s.run(c.Begin())
}

// Post has the goroutine of the session run do. It gives up when the session has ended.
func (s *Session) Post(do func()) {
	select {
	case s.events <- do:
	case <-s.over:
	}
}

// Events is what Post hands over, for the goroutine of the session to run.
func (s *Session) Events() <-chan func() { return s.events }

// End ends the session: nothing that is posted from now on is run.
func (s *Session) End() { close(s.over) }

// Ended is closed by End.
func (s *Session) Ended() <-chan struct{} { return s.over }

// Leaving is whether the editor said that the program may end, once the frame is
// written.
func (s *Session) Leaving() bool { return s.leaving }

// tell sends m before the next frame.
func (s *Session) tell(m any) { s.said = append(s.said, encode(m)) }

// Update gives msg to the core.
func (s *Session) Update(msg any) { s.run(s.core.Update(msg)) }

// apply changes the core with do, which is not a message of it.
func (s *Session) apply(do func() []core.Effect) { s.run(s.core.Apply(do)) }

// byHand is apply for what the person does with the pointer, which keeps its turn among the keys.
func (s *Session) byHand(do func() []core.Effect) { s.run(s.core.ByHand(do)) }

// encode is m as a line of JSON.
func encode(m any) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err) // the messages are plain data
	}
	return append(b, '\n')
}
