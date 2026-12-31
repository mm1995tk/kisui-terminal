package workspace

import (
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// fakeWSHost は、ワークスペースの表（Manager）だけを動かすための、Deps の中身。ソケットも PTY も使わない。
type fakeWSHost struct {
	panes *Panes
	// kinds は、出せる欄の種類
	kinds []string
	// loses は、ペインの id -> 閉じると失うもの
	loses map[string]apphost.Loss
	// did は、頼まれたこと（順に）
	did []string
}

func newFakeWSHost() *fakeWSHost {
	return &fakeWSHost{panes: NewPanes(), kinds: nil, loses: map[string]apphost.Loss{}, did: nil}
}

func (h *fakeWSHost) deps() Deps {
	return Deps{
		Log: slog.New(slog.DiscardHandler), Panes: h.panes, Shells: h, Contents: h, Window: h, Serving: h,
		DefaultDir: func() string { return "/" }, StatePath: "", CwdInterval: 0,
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

func (h *fakeWSHost) StartPane(a PaneStart) (*Pane, error) {
	return h.panes.Add(a.ID, func(id string) (*Pane, error) {
		return NewPane(id, a.WorkspaceID, "", a.Name, a.Ancestors, a.KeepOnExit, h.program(id, a.Dir)), nil
	})
}

func (h *fakeWSHost) DropPane(id string) {
	h.panes.Remove(id)
	h.did = append(h.did, "drop "+id)
}

func (h *fakeWSHost) ReleaseWorkspace(wsID string) {
	h.panes.RemoveIn(wsID)
	h.did = append(h.did, "release")
}

func (h *fakeWSHost) KnownExtras(extras []Extra) []Extra {
	return slices.DeleteFunc(slices.Clone(extras), func(e Extra) bool { return !slices.Contains(h.kinds, e.Kind) })
}

func (h *fakeWSHost) Reopen(p SavedExtra) (Extra, error) {
	return testExtra(p.ID, ""), errors.New("no file")
}

func (h *fakeWSHost) NotifyOwner(method string, _ any) bool {
	h.did = append(h.did, method)
	return true
}

func (h *fakeWSHost) AskedShell(asked string) (string, error) { return asked, nil }

func (h *fakeWSHost) RememberedShell(v string) string { return v }

func (h *fakeWSHost) ProgramOf(e Extra) *apphost.Program { return h.program(e.ID, "/") }

func (h *fakeWSHost) CloseApp(id string) { h.did = append(h.did, "close "+id) }

func (h *fakeWSHost) NeedWindow() error { return nil }

func (h *fakeWSHost) WindowTakesBare() bool { return true }

func (h *fakeWSHost) IsClosed() bool { return false }

func (h *fakeWSHost) WhileServing(f func()) { f() }

// testExtra は、ターミナル over の場所に出す App の欄。
func testExtra(id, over string) Extra {
	return Extra{ID: id, Kind: KindApp, Path: "/", MIME: "", Size: 0, App: "a", Over: over, EnvPath: "", Launch: nil, Ancestors: nil}
}

// fakeWS は、ターミナル 1 つのワークスペースがある表。
func fakeWS(t *testing.T) (h *fakeWSHost, w *Manager, id, term string) {
	t.Helper()
	h = newFakeWSHost()
	w = New(h.deps())
	id, term, err := w.Create("", "/", "", false, TabCommand{PaneID: "", Argv: nil, Env: nil, Name: "", Shell: "", CloseOnExit: false, Ancestors: nil})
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
		if err := w.CloseWorkspace(id, false, false); err == nil || !w.Has(id) || len(h.did) != 0 {
			t.Errorf("loses %v: err %v, has %v, did %v", loses, err, w.Has(id), h.did)
		}
	}
	if err := w.CloseWorkspace(id, true, false); err != nil {
		t.Fatal(err)
	}
	if want := []string{"release", "workspace.changed"}; w.Has(id) || !slices.Equal(h.did, want) {
		t.Errorf("has %v, did %v, want %v", w.Has(id), h.did, want)
	}
}

// ターミナルの場所に出す App を始められなければ、欄を足さなかったことにする。始められたら、2 つ目は断る。
func TestWSManagerAddOver(t *testing.T) {
	_, w, id, term := fakeWS(t)
	failed := errors.New("cannot start")
	if err := w.AddOver(id, testExtra("", term), func(Extra) error { return failed }); !errors.Is(err, failed) || w.hasExtraBeside(id, "") {
		t.Errorf("a failed start: err %v, extras %v", err, w.reg[id].extras)
	}
	var got string
	start := func(e Extra) error { got = e.ID; return nil }
	if err := w.AddOver(id, testExtra("", term), start); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.ExtraOf(id, got); !ok {
		t.Errorf("no extra %q", got)
	}
	if err := w.AddOver(id, testExtra("", term), func(Extra) error { t.Error("started twice"); return nil }); err == nil {
		t.Error("the second app over a terminal is accepted")
	}
}

// 前の serve から受け取った表。知らない種類の欄は受け取らず、並びを serve が持っていた版の木は、そのまま Window と次の serve に渡す。
func TestAdoptFromOldServe(t *testing.T) {
	const layout = `{"dir":"right","ratio":0.3,"a":{"pane":"t1"},"b":{"pane":"t2"}}`
	var old HandoverWorkspace
	data := `{"id":"w1","seq":1,"primary":"t1","root":"/x","kind":"git","layout":` + layout + `,"shj":{"socket":"/run/a.sock","pid":11,"panes":["t2"],"extras":[]},
		"extras":[{"id":"x1","kind":"pdf","path":"/x/a.pdf"},{"id":"x2","kind":"text","path":"/x/a.go"}]}`
	if err := json.Unmarshal([]byte(data), &old); err != nil {
		t.Fatal(err)
	}
	host := newFakeWSHost()
	host.kinds = []string{"pdf"}
	w := New(host.deps())
	w.Adopt(HandoverTable{Next: 1, NextExtra: 2, Focus: "", Workspaces: []HandoverWorkspace{old}})
	x := w.reg["w1"]
	if x == nil {
		t.Fatal("no workspace")
	}
	if len(x.extras) != 1 || x.extras[0].ID != "x1" {
		t.Errorf("extras: %+v", x.extras)
	}
	if got := string(buildWorkspaces([]*wsState{x}, nil, "/")["w1"].Layout); got != layout {
		t.Errorf("the layout for the window: %s", got)
	}
	if next := w.Handover().Workspaces; len(next) != 1 || string(next[0].Layout) != layout {
		t.Errorf("the layout for the next serve: %+v", next)
	}
}
