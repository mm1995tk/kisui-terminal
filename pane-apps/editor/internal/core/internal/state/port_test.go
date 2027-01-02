package state_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// The core hands a copy and a URL to its Port; it does not touch this machine.
func TestPortGetsClipboardAndURL(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.front
	bin := t.TempDir()
	for _, name := range []string{"xdg-open", "open"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n: > \"$0.ran\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)

	a.Copies().Text("hello")
	if f.clip != "hello" || inside(a).EditKeys.Register() != "hello" {
		t.Fatalf("clip %q, register %q", f.clip, inside(a).EditKeys.Register())
	}
	if effs := serverShows(a, "https://a.example"); len(effs) != 0 {
		t.Fatalf("effects %#v", effs)
	}
	if len(f.urls) != 1 || f.urls[0].URL != "https://a.example" || inside(a).Status.Bad() {
		t.Fatalf("url %v err %v", f.urls, inside(a).Status.Bad())
	}
	if ran, _ := filepath.Glob(filepath.Join(bin, "*.ran")); len(ran) != 0 {
		t.Fatalf("opened in the core: %v", ran)
	}
}

// How opening went comes back as an event.
func TestOpenURLResult(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: nil})
	if inside(a).Status.Bad() || inside(a).Status.Msg().IsZero() {
		t.Fatalf("opened: msg %q err %v", inside(a).Status.Msg(), inside(a).Status.Bad())
	}
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: errors.New("boom")})
	if !inside(a).Status.Bad() {
		t.Fatalf("failure not shown: %q", inside(a).Status.Msg())
	}
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: event.RemoteSessionError{}})
	if !inside(a).Status.Bad() {
		t.Fatalf("remote not shown as error: %q", inside(a).Status.Msg())
	}
}

// Quit goes to the Port, with no Effect.
func TestExitGoesToPort(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.front
	if effs := a.Leaving().Quit(); len(effs) != 0 || !f.exited {
		t.Fatalf("effects %#v exited %v", effs, f.exited)
	}
}

// runOf runs the one Run in effs, as the front end would, and returns its event.
func runOf(t *testing.T, effs []event.Effect) event.Event {
	t.Helper()
	for _, e := range effs {
		if r, ok := e.(event.Run); ok {
			return r.Run()
		}
	}
	t.Fatalf("no Run in %#v", effs)
	return nil
}

// serverShows has a language server ask to show url.
func serverShows(a *editor, url string) []event.Effect {
	effs := a.HandleEvent(event.LspEventMsg(lsp.Event{
		Server: "s", Message: "", URI: "", Diagnostics: nil, Err: nil, Edit: nil, Document: url, Resolved: nil,
	}))
	return effs[1:] // without the wait for the next one
}

// The pull request's URL is copied when it could not be opened; a plain
// URL opened some other way (a language server asks for it) that fails afterwards is an error.
func TestOpenPRURLCopiesOnFail(t *testing.T) {
	const url = "https://github.com/o/r/pull/7"
	for name, err := range map[string]error{"remote": event.RemoteSessionError{}, "other": errors.New("boom")} {
		a, _ := prApp(t)
		f := a.front
		info := prdata.Info{
			URL:         url,
			ID:          "",
			Number:      0,
			Title:       "",
			HeadRefOid:  "",
			HeadRefName: "",
			BaseRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		}
		*gitdiff.PartsForTest(inside(a).Desk.Diff()).Pr = &info
		state.SpaceMode(a.State, "v", "o")
		if len(f.urls) != 1 || f.urls[0].URL != url {
			t.Fatalf("%s: urls %v", name, f.urls)
		}
		a.Update(event.OpenURLResult{Asked: f.urls[0], Err: err})
		if inside(a).EditKeys.Register() != url || inside(a).Status.Bad() {
			t.Fatalf("%s: clip %q err %v msg %q", name, inside(a).EditKeys.Register(), inside(a).Status.Bad(), inside(a).Status.Msg())
		}
	}
	a, _ := prApp(t)
	info2 := prdata.Info{
		URL:         url,
		ID:          "",
		Number:      0,
		Title:       "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Pr = &info2
	state.SpaceMode(a.State, "v", "o")
	serverShows(a, url)
	f := a.front
	a.Update(event.OpenURLResult{Asked: f.urls[1], Err: errors.New("boom")})
	if inside(a).EditKeys.Register() != "" || !inside(a).Status.Bad() {
		t.Fatalf("plain open copied: clip %q err %v", inside(a).EditKeys.Register(), inside(a).Status.Bad())
	}
	a.Update(event.OpenURLResult{Asked: f.urls[0], Err: errors.New("boom")})
	if inside(a).EditKeys.Register() != url || inside(a).Status.Bad() {
		t.Fatalf("the pull request's answer came last: clip %q err %v", inside(a).EditKeys.Register(), inside(a).Status.Bad())
	}
}

// The terminal panel is the UI's: the core only says what it wants of it.
func TestTerminalGoesToPort(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.front
	a.SetFocus(regions.FocusTerminal)
	if !f.termFocused {
		t.Fatal("the terminal was not given the keys")
	}
	a.SetFocus(regions.FocusEditor)
	if f.termFocused {
		t.Fatal("the terminal kept the keys")
	}
	a.ExecCommand("sh echo hi")
	if len(f.termRuns) != 1 || f.termRuns[0] != "echo hi" || !f.termFocused {
		t.Fatalf("runs %v focused %v", f.termRuns, f.termFocused)
	}
	a.Leaving().Quit()
	if !f.termClosed {
		t.Fatal("quit left the shell open")
	}
}

// A UI whose terminal is a pane outside it (Layout.TermInPane) shows, hides and
// feeds it itself: the core keeps neither the panel nor the terminal focus.
func TestTerminalInPane(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.front
	f.inPane = true
	f.push()

	inside(a).Stage.ToggleTerm()
	if f.termToggled != 1 || f.term || a.Facts().Focus != regions.FocusEditor {
		t.Fatalf("toggled %d, panel %v, focus %v", f.termToggled, f.term, a.Facts().Focus)
	}
	a.ExecCommand("sh make")
	if len(f.termRuns) != 1 || f.termRuns[0] != "make" || f.term || f.termFocused {
		t.Fatalf("runs %v panel %v focused %v", f.termRuns, f.term, f.termFocused)
	}
	a.ExecCommand("sh hide")
	if len(f.termRuns) != 1 || f.termShows != "hide" {
		t.Fatalf("hide: runs %v shows %q", f.termRuns, f.termShows)
	}
	inside(a).Agent.OfferContext("ctx")
	a.HandleKey(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if len(f.termPasted) != 1 || f.termPasted[0] != "ctx" || f.term {
		t.Fatalf("pasted %v panel %v", f.termPasted, f.term)
	}
}

// A URL that is not exactly one http or https URL is not handed to the opener.
func TestOpenURLRejectsBadURL(t *testing.T) {
	for _, bad := range []string{"ftp://x", "foo https://x", "--version https://x", "https://x https://y"} {
		a := newCoreWithText(t, "x\n")
		f := a.front
		serverShows(a, bad)
		if len(f.urls) != 0 || !inside(a).Status.Bad() {
			t.Fatalf("%q must be rejected: urls %v err %v", bad, f.urls, inside(a).Status.Bad())
		}
	}
}
