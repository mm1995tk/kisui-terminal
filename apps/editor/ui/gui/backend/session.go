// Package backend is what is behind the GUI: the editor as an App of kisui-terminal,
// the process that runs in a pane of its window. Run starts it with the arguments of
// shj, and it talks to the window (ui/gui/frontend) on its standard input and output. It is for the one program of
// kisui-terminal that knows its Apps to import; nothing in the editor knows
// kisui-terminal.
//
// It draws nothing: it says what is on the screen as the shapes of core.Screen and
// core.Popups, one JSON message a line, to a window that draws them and keeps the
// scroll itself, and hears from it the keys and the pointer. docs/design/gui-screen.md has the
// rules of the two, and ui/gui/schema the messages.
package backend

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// Host is what a session tells the program that runs it.
type Host struct {
	// Started is called once the core is there, before anything is drawn. send
	// hands the core a message from any goroutine. The function it returns is
	// called when the session ends.
	Started func(c *core.State, send func(msg any)) (ended func())
	// Focused is called when the pane gets the keys.
	Focused func()
	// Unsaved is the line, with its line end, that tells whoever reads the
	// messages whether there are changes that closing the pane would lose. It is
	// written when that changes, also while no window is there.
	Unsaved func(on bool) []byte
	// Again is the line, with its line end, that asks to start the program again
	// once it has ended, and to hand left to it (Left). nil: it cannot be asked.
	Again func(left []byte) []byte
	// Left is what the program whose place this one takes handed on, or nil.
	Left []byte
	// End ends the session as the end of in does.
	End <-chan os.Signal
}

// Session is one editor and the window that shows it. One goroutine, the loop of
// Serve, has all of it; the others (reading, writing, the effects) hand it
// functions to run.
type Session struct {
	core   *core.State
	host   Host
	events chan func()
	over   chan struct{} // closed when the loop has ended

	size    schema.Request // the last "size"
	layout  core.Layout
	focused bool // the pane has the keys
	split   bool // the window shows two panes

	opening []core.URLToOpen // asked of the window, whose answers are to come
	drag    dragging

	said     [][]byte // messages that are not of the frame, for before the next one
	sent     map[string]string
	texts    map[string]*text
	trees    map[string]*tree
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

// maxWait is the longest a frame waits for more input to arrive.
const maxWait = 8 * time.Millisecond

// Serve shows the core that open makes on in and out, until in ends or the person
// closes the editor. open is given the Port of the core; its error is returned as
// it is, before anything is written. Nothing uses out once it has returned.
func Serve(open func(core.Port) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	return serve(func(s *Session) (*core.State, error) { return open(s) }, in, out, host)
}

// ServeField is Serve for a field of another App (core.NewField).
func ServeField(open func(core.Port, core.FieldHost) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	return serve(func(s *Session) (*core.State, error) { return open(s, s) }, in, out, host)
}

func serve(open func(*Session) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	core.NarrowAmbiguous() // as the window draws them, whatever the locale
	s := newSession(host)
	c, err := open(s)
	if err != nil {
		return err
	}
	// The frame that is being written when the session ends. It is waited for after
	// the rest has ended, because a window that reads nothing holds it up.
	var writer sync.WaitGroup
	defer writer.Wait()
	defer c.Close()
	s.start(c)
	defer host.Started(c, func(m any) { s.post(func() { s.update(m) }) })()
	return s.loop(in, out, &writer)
}

func newSession(host Host) *Session {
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

// start takes the core, and starts what runs beside it all the time.
func (s *Session) start(c *core.State) {
	s.core = c
	if c.Facts().Single {
		s.layout.SideShown = false
	}
	if c.Facts().Field {
		s.took(0)
	}
	s.pushLayout()
	s.update(core.ReleasesReported{On: true})
	s.update(core.RestartReported{On: s.host.Again != nil})
	if s.host.Left != nil {
		s.apply(func() []core.Effect { return c.Resume(s.host.Left) })
	}
	s.run(c.Begin())
}

// loop runs the session until in ends or the core leaves. A frame is made only
// once what has arrived is done and the frame before it is written, so a slow
// window gets fewer frames and not old ones. writer writes them, and may still be
// writing the last one when loop returns.
func (s *Session) loop(in io.Reader, out io.Writer, writer *sync.WaitGroup) error {
	defer close(s.over)
	ended := make(chan error, 1)
	go func() { ended <- s.read(in) }()
	frames := make(chan []byte)
	defer close(frames)
	written := make(chan error, 1)
	writer.Go(func() {
		for f := range frames {
			_, err := out.Write(f)
			written <- err
		}
	})

	writing := false
	var stale time.Time // since when the window does not show what is so; zero = it does
	for {
		if !stale.IsZero() && !writing && (len(s.events) == 0 || time.Since(stale) > maxWait) {
			stale = time.Time{}
			if f := s.frame(); len(f) > 0 {
				frames <- f
				writing = true
			}
		}
		if s.leaving && !writing && stale.IsZero() {
			return nil
		}
		select {
		case do := <-s.events:
			do()
			if stale.IsZero() {
				stale = time.Now()
			}
		case err := <-written:
			if err != nil {
				return err
			}
			writing = false
		case err := <-ended:
			return err
		case <-s.host.End:
			return nil
		}
	}
}

// post has the loop run do. It gives up when the loop has ended.
func (s *Session) post(do func()) {
	select {
	case s.events <- do:
	case <-s.over:
	}
}

// read hands the messages of in to the loop until in ends. A message that is not
// one is skipped: the window can be newer than the editor.
func (s *Session) read(in io.Reader) error {
	r := bufio.NewReader(in)
	for {
		b, err := r.ReadBytes('\n')
		if len(b) > 1 {
			var m schema.Request
			if json.Unmarshal(b, &m) == nil {
				s.post(func() { s.handle(m) })
			}
		}
		if errors.Is(err, io.EOF) {
			done := make(chan struct{})
			s.post(func() { close(done) }) // after the messages before the end
			select {
			case <-done:
			case <-s.over:
			}
			return nil
		} else if err != nil {
			return err
		}
	}
}

// tell sends m before the next frame.
func (s *Session) tell(m any) { s.said = append(s.said, encode(m)) }

// update gives msg to the core.
func (s *Session) update(msg any) { s.run(s.core.Update(msg)) }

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
