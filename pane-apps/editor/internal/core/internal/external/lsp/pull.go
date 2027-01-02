package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
)

// Diagnostics reach the client in two ways. A server sends them by itself
// (textDocument/publishDiagnostics, "pushed"), or it says diagnosticProvider and
// waits to be asked for those of an open document (textDocument/diagnostic,
// "pulled"). TypeScript 7 gives the errors of a file only when it is asked. A
// server may do both, with different diagnostics (rust-analyzer: its own are
// pulled, those of cargo check are pushed), so the two are kept apart and an
// Event has both.

const (
	// pullDelay is how long a change waits before the diagnostics are asked
	// for, so that typing asks once and not for every key.
	pullDelay = 200 * time.Millisecond
	// pullRetry is how long to wait before asking again a server that could not
	// answer yet.
	pullRetry = time.Second
)

// The error codes with which a server says that it cannot answer now.
const (
	codeContentModified = -32801
	codeServerCancelled = -32802
)

// responseError is the error a server answered a request with.
type responseError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (e *responseError) Error() string { return e.Message }

// again reports whether the same request may be answered later.
func (e *responseError) again() bool {
	switch e.Code {
	case codeContentModified:
		return true
	case codeServerCancelled:
		data := struct {
			Retrigger bool `json:"retriggerRequest"`
		}{Retrigger: true}
		return json.Unmarshal(e.Data, &data) != nil || data.Retrigger
	}
	return false
}

// diagnosing is what a client knows of the diagnostics of its documents.
type diagnosing struct {
	due chan struct{} // has a value when they are to be asked for

	omu  sync.Mutex
	open map[string]bool // the paths of the open documents

	// mu is held while an Event is sent, so that the Events of a document
	// arrive in the order its diagnostics changed. The main loop, which takes
	// the Events, must not take it.
	mu     sync.Mutex
	pushed map[string][]lspdata.Diagnostic // path -> what the server sent by itself
	pulled map[string][]lspdata.Diagnostic // path -> what it answered
}

func newDiagnosing() diagnosing {
	return diagnosing{
		due:    make(chan struct{}, 1),
		omu:    sync.Mutex{},
		open:   map[string]bool{},
		mu:     sync.Mutex{},
		pushed: map[string][]lspdata.Diagnostic{},
		pulled: map[string][]lspdata.Diagnostic{},
	}
}

// ask has pull ask for the diagnostics of the open documents, if it runs.
func (d *diagnosing) ask() {
	select {
	case d.due <- struct{}{}:
	default: // already to be asked for
	}
}

func (d *diagnosing) setOpen(path string, open bool) {
	d.omu.Lock()
	defer d.omu.Unlock()
	if open {
		d.open[path] = true
	} else {
		delete(d.open, path)
	}
}

func (d *diagnosing) isOpen(path string) bool {
	d.omu.Lock()
	defer d.omu.Unlock()
	return d.open[path]
}

// documents is the paths of the open documents, sorted.
func (d *diagnosing) documents() []string {
	d.omu.Lock()
	defer d.omu.Unlock()
	return slices.Sorted(maps.Keys(d.open))
}

// gone is the documents with pulled diagnostics that are not open any more.
func (d *diagnosing) gone() []string {
	d.mu.Lock()
	paths := slices.Sorted(maps.Keys(d.pulled))
	d.mu.Unlock()
	return slices.DeleteFunc(paths, d.isOpen)
}

// pull asks for the diagnostics of the open documents whenever they are due,
// until the server ends. A change in one document can change those of another,
// so it asks for all of them.
func (c *Client) pull() {
	for {
		select {
		case <-c.diags.due:
		case <-c.dead:
			return
		}
		select {
		case <-time.After(pullDelay):
		case <-c.dead:
			return
		}
		select {
		case <-c.diags.due: // the requests below answer it too
		default:
		}
		for _, path := range c.diags.gone() {
			c.report(lspdata.URI(path), c.diags.pulled, nil)
		}
		later := false
		for _, path := range c.diags.documents() {
			found, err := c.diagnostic(path)
			var refused *responseError
			switch {
			case errors.As(err, &refused) && refused.again():
				later = true
			case err != nil:
				// what is shown stays
			case c.diags.isOpen(path):
				c.report(lspdata.URI(path), c.diags.pulled, found)
			}
		}
		if later {
			time.AfterFunc(pullRetry, c.diags.ask)
		}
	}
}

// diagnostic asks for the diagnostics of the open document at path.
func (c *Client) diagnostic(path string) ([]lspdata.Diagnostic, error) {
	params := map[string]any{"textDocument": map[string]any{"uri": lspdata.URI(path)}}
	if p, ok := c.caps["diagnosticProvider"].(map[string]any); ok && p["identifier"] != nil {
		params["identifier"] = p["identifier"]
	}
	// The report is always a full one: an "unchanged" one answers only a
	// request that names an earlier result.
	var report struct {
		Items []lspdata.Diagnostic `json:"items"`
	}
	err := c.Call(context.Background(), "textDocument/diagnostic", params, &report)
	return report.Items, err
}

// report keeps found in of, which is the pushed or the pulled diagnostics, as
// those of the document uri, and sends the Event with all the document has.
func (c *Client) report(uri string, of map[string][]lspdata.Diagnostic, found []lspdata.Diagnostic) {
	d, path := &c.diags, lspdata.Path(uri)
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(found) == 0 {
		delete(of, path)
	} else {
		of[path] = found
	}
	c.events <- Event{
		Server:      c.Name,
		URI:         uri,
		Diagnostics: slices.Concat(d.pushed[path], d.pulled[path]),
		Message:     "",
		Err:         nil,
		Edit:        nil,
		Document:    "",
		Resolved:    nil,
	}
}
