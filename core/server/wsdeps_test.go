package server

import (
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// fakeWSHost は、ワークスペースの表（wsManager）だけを動かすための、wsDeps の中身。ソケットも PTY も使わない。
type fakeWSHost struct {
	panes *paneTable
	// kinds は、出せる欄の種類
	kinds []string
	// loses は、ペインの id -> 閉じると失うもの
	loses map[string]apphost.Loss
	// did は、頼まれたこと（順に）
	did []string
}

func newFakeWSHost() *fakeWSHost {
	return &fakeWSHost{panes: newPaneTable(), kinds: nil, loses: map[string]apphost.Loss{}, did: nil}
}

func (h *fakeWSHost) deps() wsDeps {
	return wsDeps{
		log: slog.New(slog.DiscardHandler), panes: h.panes, shells: h, contents: h, window: h, serving: h,
		defaultDir: func() string { return "/" }, statePath: "", cwdInterval: 0,
	}
}

// program は、フォルダ dir で動いている、ペイン id の中のもの。
func (h *fakeWSHost) program(id, dir string) *apphost.Program {
	return &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: 0, Title: "", Folder: dir, Loses: h.loses[id]}
		},
		ReadFolder: func() (string, bool) { return dir, true },
		End:        func() {},
		Discard:    func() { h.did = append(h.did, "discard "+id) },
		Screen:     nil, Input: nil, Restart: nil, Handover: nil,
	}
}

func (h *fakeWSHost) startPane(a paneStart) (*pane, error) {
	return h.panes.add(a.id, func(id string) (*pane, error) {
		return &pane{
			id: id, wsID: a.wsID, token: "", ancestors: a.ancestors, prog: h.program(id, a.dir),
			mu: sync.Mutex{}, name: a.name, keepOnExit: a.keepOnExit, standIn: false,
		}, nil
	})
}

func (h *fakeWSHost) dropPane(id string) {
	h.panes.remove(id)
	h.did = append(h.did, "drop "+id)
}

func (h *fakeWSHost) releaseWorkspace(wsID string) {
	h.panes.removeIn(wsID)
	h.did = append(h.did, "release")
}

func (h *fakeWSHost) knownExtras(extras []extraPane) []extraPane {
	return slices.DeleteFunc(slices.Clone(extras), func(e extraPane) bool { return !slices.Contains(h.kinds, e.Kind) })
}

func (h *fakeWSHost) reopen(p savedExtra) (extraPane, error) {
	return testExtra(p.ID, ""), errors.New("no file")
}

func (h *fakeWSHost) notifyOwner(method string, _ any) bool {
	h.did = append(h.did, method)
	return true
}

func (h *fakeWSHost) AskedShell(asked string) (string, error) { return asked, nil }
func (h *fakeWSHost) RememberedShell(v string) string         { return v }
func (h *fakeWSHost) programOf(e extraPane) *apphost.Program  { return h.program(e.ID, "/") }
func (h *fakeWSHost) closeApp(id string)                      { h.did = append(h.did, "close "+id) }
func (h *fakeWSHost) needWindow() error                       { return nil }
func (h *fakeWSHost) windowTakesBare() bool                   { return true }
func (h *fakeWSHost) isClosed() bool                          { return false }
func (h *fakeWSHost) whileServing(f func())                   { f() }

// testExtra は、ターミナル over の場所に出す App の欄。
func testExtra(id, over string) extraPane {
	return extraPane{ID: id, Kind: kindApp, Path: "/", MIME: "", Size: 0, App: "a", Over: over, EnvPath: "", Launch: nil, Ancestors: nil}
}

// fakeWS は、ターミナル 1 つのワークスペースがある表。
func fakeWS(t *testing.T) (h *fakeWSHost, w *wsManager, id, term string) {
	t.Helper()
	h = newFakeWSHost()
	w = newWSManager(h.deps())
	id, term, err := w.create("", "/", "", false, tabCommand{paneID: "", argv: nil, env: nil, name: "", shell: "", closeOnExit: false, ancestors: nil})
	if err != nil {
		t.Fatal(err)
	}
	h.did = nil
	return h, w, id, term
}

// 保存していないもの・動いているプログラムのあるワークスペースは、force が無ければ何も終わらせずに断る。閉じるときは、中身を終わらせて
// から Window に知らせる。
func TestWSManagerClosesContentsBeforeTelling(t *testing.T) {
	h, w, id, term := fakeWS(t)
	for _, loses := range []apphost.Loss{apphost.LosesRunning, apphost.LosesUnsaved} {
		h.loses[term] = loses
		if err := w.closeWorkspace(id, false, false); err == nil || !w.has(id) || len(h.did) != 0 {
			t.Errorf("loses %v: err %v, has %v, did %v", loses, err, w.has(id), h.did)
		}
	}
	if err := w.closeWorkspace(id, true, false); err != nil {
		t.Fatal(err)
	}
	if want := []string{"release", "workspace.changed"}; w.has(id) || !slices.Equal(h.did, want) {
		t.Errorf("has %v, did %v, want %v", w.has(id), h.did, want)
	}
}

// ターミナルの場所に出す App を始められなければ、欄を足さなかったことにする。始められたら、2 つ目は断る。
func TestWSManagerAddOver(t *testing.T) {
	_, w, id, term := fakeWS(t)
	failed := errors.New("cannot start")
	if err := w.addOver(id, testExtra("", term), func(extraPane) error { return failed }); !errors.Is(err, failed) || w.hasExtraBeside(id, "") {
		t.Errorf("a failed start: err %v, extras %v", err, w.reg[id].extras)
	}
	var got string
	start := func(e extraPane) error { got = e.ID; return nil }
	if err := w.addOver(id, testExtra("", term), start); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.extraOf(id, got); !ok {
		t.Errorf("no extra %q", got)
	}
	if err := w.addOver(id, testExtra("", term), func(extraPane) error { t.Error("started twice"); return nil }); err == nil {
		t.Error("the second app over a terminal is accepted")
	}
}
