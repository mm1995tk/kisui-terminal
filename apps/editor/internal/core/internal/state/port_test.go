package state

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
)

// The core hands a copy and a URL to its Port; it does not touch this machine.
func TestPortGetsClipboardAndURL(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.out.ui.(*testFront)
	bin := t.TempDir()
	for _, name := range []string{"xdg-open", "open"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n: > \"$0.ran\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)

	a.Copies().Text("hello")
	if f.clip != "hello" || a.editKeys.Register() != "hello" {
		t.Fatalf("clip %q, register %q", f.clip, a.editKeys.Register())
	}
	if effs := a.webPages().Open("https://a.example"); len(effs) != 0 {
		t.Fatalf("effects %#v", effs)
	}
	if len(f.urls) != 1 || f.urls[0].URL != "https://a.example" || a.status.Bad() {
		t.Fatalf("url %v err %v", f.urls, a.status.Bad())
	}
	if ran, _ := filepath.Glob(filepath.Join(bin, "*.ran")); len(ran) != 0 {
		t.Fatalf("opened in the core: %v", ran)
	}
}

// How opening went comes back as an event.
func TestOpenURLResult(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: nil})
	if a.status.Bad() || a.status.Msg().IsZero() {
		t.Fatalf("opened: msg %q err %v", a.status.Msg(), a.status.Bad())
	}
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: errors.New("boom")})
	if !a.status.Bad() {
		t.Fatalf("failure not shown: %q", a.status.Msg())
	}
	a.Update(event.OpenURLResult{Asked: event.URLToOpen{URL: "https://a.example", CopyIfNot: false}, Err: event.RemoteSessionError{}})
	if !a.status.Bad() {
		t.Fatalf("remote not shown as error: %q", a.status.Msg())
	}
}

// Quit goes to the Port, with no Effect.
func TestExitGoesToPort(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.out.ui.(*testFront)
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

// The pull request's URL is copied when it could not be opened; a plain
// URL opened some other way (a language server asks for it) that fails afterwards is an error.
func TestOpenPRURLCopiesOnFail(t *testing.T) {
	const url = "https://github.com/o/r/pull/7"
	for name, err := range map[string]error{"remote": event.RemoteSessionError{}, "other": errors.New("boom")} {
		a := newCoreWithText(t, "x\n")
		f := a.out.ui.(*testFront)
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
		*gitdiff.PartsForTest(a.desk.Diff()).Pr = &info
		a.webPages().OpenPR(a.desk.Diff().Pr().URL)
		if len(f.urls) != 1 || f.urls[0].URL != url {
			t.Fatalf("%s: urls %v", name, f.urls)
		}
		a.Update(event.OpenURLResult{Asked: f.urls[0], Err: err})
		if a.editKeys.Register() != url || a.status.Bad() {
			t.Fatalf("%s: clip %q err %v msg %q", name, a.editKeys.Register(), a.status.Bad(), a.status.Msg())
		}
	}
	a := newCoreWithText(t, "x\n")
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
	*gitdiff.PartsForTest(a.desk.Diff()).Pr = &info2
	a.webPages().OpenPR(a.desk.Diff().Pr().URL)
	a.webPages().Open(url)
	f := a.out.ui.(*testFront)
	a.Update(event.OpenURLResult{Asked: f.urls[1], Err: errors.New("boom")})
	if a.editKeys.Register() != "" || !a.status.Bad() {
		t.Fatalf("plain open copied: clip %q err %v", a.editKeys.Register(), a.status.Bad())
	}
	a.Update(event.OpenURLResult{Asked: f.urls[0], Err: errors.New("boom")})
	if a.editKeys.Register() != url || a.status.Bad() {
		t.Fatalf("the pull request's answer came last: clip %q err %v", a.editKeys.Register(), a.status.Bad())
	}
}

// The terminal panel is the UI's: the core only says what it wants of it.
func TestTerminalGoesToPort(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	f := a.out.ui.(*testFront)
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
	f := a.out.ui.(*testFront)
	f.inPane = true
	f.push()

	a.stage().ToggleTerm()
	if f.termToggled != 1 || f.term || a.regions.Focus() != regions.FocusEditor {
		t.Fatalf("toggled %d, panel %v, focus %v", f.termToggled, f.term, a.regions.Focus())
	}
	a.ExecCommand("sh make")
	if len(f.termRuns) != 1 || f.termRuns[0] != "make" || f.term || f.termFocused {
		t.Fatalf("runs %v panel %v focused %v", f.termRuns, f.term, f.termFocused)
	}
	a.ExecCommand("sh hide")
	if len(f.termRuns) != 1 || f.termShows != "hide" {
		t.Fatalf("hide: runs %v shows %q", f.termRuns, f.termShows)
	}
	a.link.Agent().OfferContext("ctx")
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
		f := a.out.ui.(*testFront)
		a.webPages().Open(bad)
		if len(f.urls) != 0 || !a.status.Bad() {
			t.Fatalf("%q must be rejected: urls %v err %v", bad, f.urls, a.status.Bad())
		}
	}
}
