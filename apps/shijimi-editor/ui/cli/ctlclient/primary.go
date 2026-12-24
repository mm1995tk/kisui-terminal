package ctlclient

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
)

// AnnouncePrimary tells "kisui serve" that this shj, whose control socket is
// ownSocket and which opened the folder root (an absolute path; the GUI shows
// the file tree of that folder, not of the shell's working directory), runs in the primary terminal of a GUI workspace. It does nothing
// unless core.EnvGUIPrimary is set, and it removes the variable either way so
// that a shj started from this one (or from a terminal panel of it) is never
// taken for the primary. It is best effort: the editor works the same when the
// server is gone or refuses. The returned function ends the announcement; the
// server also sees it end when this process does. primary is whether the server
// accepted it as the primary shj: only then does the GUI show the file tree, so
// only then does this shj leave its own out.
//
// report tells the server the state of this shj (core.PrimaryFile: the file it shows and its diff mode); it does
// nothing when primary is false. It does not wait for the server. pane is how
// to use the GUI's panes; it is nil when primary is false.
func AnnouncePrimary(suffix, ownSocket, root string) (end func(), primary bool, report func(core.PrimaryFile), pane *Pane, err error) {
	termID := os.Getenv(core.EnvGUIPrimary)
	if termID == "" {
		return func() {}, false, func(core.PrimaryFile) {}, nil, nil
	}
	os.Unsetenv(core.EnvGUIPrimary)
	path, err := core.ServePrimarySocketPath(suffix)
	if err != nil {
		return func() {}, false, func(core.PrimaryFile) {}, nil, nil
	}
	return announce(path, core.PrimaryHello{TermID: termID, Socket: ownSocket, PID: os.Getpid(), Protocol: core.PrimaryProtocol, Root: root})
}

func announce(path string, h core.PrimaryHello) (func(), bool, func(core.PrimaryFile), *Pane, error) {
	c, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return func() {}, false, func(core.PrimaryFile) {}, nil, nil
	}
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	line, _ := json.Marshal(h)
	if _, err := c.Write(append(line, '\n')); err != nil {
		c.Close()
		return func() {}, false, func(core.PrimaryFile) {}, nil, nil
	}
	var r core.PrimaryReply
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&r); err != nil || !r.OK {
		c.Close()
		if err == nil && r.Code == core.ReplyCodeVersion {
			versionError := VersionError{Min: r.Min, Max: r.Max}
			return func() {}, false, func(core.PrimaryFile) {}, nil, &versionError
		}
		return func() {}, false, func(core.PrimaryFile) {}, nil, nil
	}
	_ = c.SetDeadline(time.Time{})
	// report never waits for the server: the newest state waits in a channel of
	// one place and a goroutine writes it, so a slow server costs nothing and
	// the last state always arrives.
	latest := make(chan core.PrimaryFile, 1)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			case pf := <-latest:
				b, _ := json.Marshal(pf)
				_ = c.SetWriteDeadline(time.Now().Add(time.Second))
				_, _ = c.Write(append(b, '\n'))
			}
		}
	}()
	report := func(pf core.PrimaryFile) {
		for {
			select {
			case latest <- pf:
				return
			default:
			}
			select {
			case <-latest: // drop the older one
			default:
			}
		}
	}
	var once sync.Once
	pane := Pane{path: path, termID: h.TermID, pid: h.PID, Changes: r.Changes, ChangesPR: r.ChangesPR}
	return func() { once.Do(func() { close(done); c.Close() }) }, true, report, &pane, nil
}

// VersionError says "kisui serve" refused the announcement because this shj's
// protocol version (core.PrimaryProtocol) is outside the range Min to Max that
// it accepts.
type VersionError struct{ Min, Max int }

func (e *VersionError) Error() string {
	return fmt.Sprintf("kisui-terminal accepts protocol versions %d to %d; this shj speaks %d", e.Min, e.Max, core.PrimaryProtocol)
}

// Pane is how the shj that the server accepted as the primary uses the GUI's
// panes (core.PaneRequest). Every call is a connection of its own.
type Pane struct {
	path   string
	termID string
	pid    int

	// Changes is whether the server shows the CHANGES of the diff mode in the
	// GUI sidebar (core.PrimaryReply.Changes).
	Changes bool

	// ChangesPR is whether it also shows those of the diff mode against a pull
	// request (core.PrimaryReply.ChangesPR).
	ChangesPR bool
}

// Do sends req (Op and the fields it needs) and returns the reply. The shj's
// termId and pid are filled in.
func (p *Pane) Do(req core.PaneRequest) (core.PaneReply, error) {
	req.TermID, req.PID = p.termID, p.pid
	c, err := net.DialTimeout("unix", p.path, 2*time.Second)
	if err != nil {
		return core.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	line, _ := json.Marshal(req)
	if _, err := c.Write(append(line, '\n')); err != nil {
		return core.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, err
	}
	var r core.PaneReply
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&r); err != nil {
		return core.PaneReply{
			OK:    false,
			Error: "",
			ID:    "",
			Alive: false,
			Lines: nil,
		}, err
	}
	if !r.OK {
		return r, errors.New(r.Error)
	}
	return r, nil
}

// FocusChanges asks the GUI to move the keys to the CHANGES list of its sidebar
// (Space g c). It fails when the server does not know the request.
func (p *Pane) FocusChanges() error {
	_, err := p.Do(core.PaneRequest{
		Op:     "changes",
		TermID: "",
		PID:    0,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
}

// FocusExplorer asks the GUI to move the keys to its file explorer (Space e).
// It fails when the server does not know the request (a kisui from before it).
func (p *Pane) FocusExplorer() error {
	_, err := p.Do(core.PaneRequest{
		Op:     "explorer",
		TermID: "",
		PID:    0,
		ID:     "",
		Cwd:    "",
		Kind:   "",
		Path:   "",
		URL:    "",
		Env:    nil,
		Text:   "",
		Enter:  false,
		N:      0,
	})
	return err
}
