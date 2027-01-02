// Package backend is what is behind the GUI: the editor as an App of kisui-terminal,
// the process that runs in a pane of its window. Run starts it with the arguments of
// shj, and it talks to the window (gui/frontend) on its standard input and output. It is for the one program of
// kisui-terminal that knows its Apps to import; nothing in the editor knows
// kisui-terminal.
//
// It draws nothing: it says what is on the screen as the shapes of core.Screen and
// core.Popups, one JSON message a line, to a window that draws them and keeps the
// scroll itself, and hears from it the keys and the pointer. docs/editor/design/gui-screen.md has the
// rules of the two, and gui/schema the messages.
package backend

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/session"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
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

// maxWait is the longest a frame waits for more input to arrive.
const maxWait = 8 * time.Millisecond

// Serve shows the core that open makes on in and out, until in ends or the person
// closes the editor. open is given the Port of the core; its error is returned as
// it is, before anything is written. Nothing uses out once it has returned.
func Serve(open func(core.Port) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	return serve(func(s *session.Session) (*core.State, error) { return open(s) }, in, out, host)
}

// ServeField is Serve for a field of another App (core.NewField).
func ServeField(open func(core.Port, core.FieldHost) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	return serve(func(s *session.Session) (*core.State, error) { return open(s, s) }, in, out, host)
}

func serve(open func(*session.Session) (*core.State, error), in io.Reader, out io.Writer, host Host) error {
	core.NarrowAmbiguous() // as the window draws them, whatever the locale
	s := session.New(session.Host{Focused: host.Focused, Unsaved: host.Unsaved, Again: host.Again, Left: host.Left})
	c, err := open(s)
	if err != nil {
		return err
	}
	// The frame that is being written when the session ends. It is waited for after
	// the rest has ended, because a window that reads nothing holds it up.
	var writer sync.WaitGroup
	defer writer.Wait()
	defer c.Close()
	s.Start(c)
	defer host.Started(c, func(m any) { s.Post(func() { s.Update(m) }) })()
	return loop(s, in, out, &writer, host.End)
}

// loop runs the session until in ends or the core leaves. A frame is made only
// once what has arrived is done and the frame before it is written, so a slow
// window gets fewer frames and not old ones. writer writes them, and may still be
// writing the last one when loop returns.
func loop(s *session.Session, in io.Reader, out io.Writer, writer *sync.WaitGroup, end <-chan os.Signal) error {
	defer s.End()
	ended := make(chan error, 1)
	go func() { ended <- read(s, in) }()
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
		if !stale.IsZero() && !writing && (len(s.Events()) == 0 || time.Since(stale) > maxWait) {
			stale = time.Time{}
			if f := s.Frame(); len(f) > 0 {
				frames <- f
				writing = true
			}
		}
		if s.Leaving() && !writing && stale.IsZero() {
			return nil
		}
		select {
		case do := <-s.Events():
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
		case <-end:
			return nil
		}
	}
}

// read hands the messages of in to the loop until in ends. A message that is not
// one is skipped: the window can be newer than the editor.
func read(s *session.Session, in io.Reader) error {
	r := bufio.NewReader(in)
	for {
		b, err := r.ReadBytes('\n')
		if len(b) > 1 {
			var m schema.Request
			if json.Unmarshal(b, &m) == nil {
				s.Post(func() { s.Handle(m) })
			}
		}
		if errors.Is(err, io.EOF) {
			done := make(chan struct{})
			s.Post(func() { close(done) }) // after the messages before the end
			select {
			case <-done:
			case <-s.Ended():
			}
			return nil
		} else if err != nil {
			return err
		}
	}
}
