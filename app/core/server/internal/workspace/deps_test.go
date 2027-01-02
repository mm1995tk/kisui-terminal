package workspace_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// fakeWSHost は、ワークスペースの表（Manager）だけを動かすための、Deps の中身。ソケットも PTY も使わない。
type fakeWSHost struct {
	panes *workspace.Panes
	// kinds は、出せる欄の種類
	kinds []string
	// loses は、ペインの id -> 閉じると失うもの
	loses map[string]apphost.Loss
	// did は、頼まれたこと（順に）
	did []string
}

func newFakeWSHost() *fakeWSHost {
	return &fakeWSHost{panes: workspace.NewPanes(), kinds: nil, loses: map[string]apphost.Loss{}, did: nil}
}

func (h *fakeWSHost) deps() workspace.Deps {
	return workspace.Deps{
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

func (h *fakeWSHost) StartPane(a workspace.PaneStart) (*workspace.Pane, error) {
	return h.panes.Add(a.ID, func(id string) (*workspace.Pane, error) {
		return workspace.NewPane(id, a.WorkspaceID, "", a.Name, a.Ancestors, a.KeepOnExit, h.program(id, a.Dir)), nil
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

func (h *fakeWSHost) KnownExtras(extras []workspace.Extra) []workspace.Extra {
	return slices.DeleteFunc(slices.Clone(extras), func(e workspace.Extra) bool { return !slices.Contains(h.kinds, e.Kind) })
}

func (h *fakeWSHost) Reopen(p workspace.SavedExtra) (workspace.Extra, error) {
	return testExtra(p.ID, ""), errors.New("no file")
}

func (h *fakeWSHost) NotifyOwner(method string, _ any) bool {
	h.did = append(h.did, method)
	return true
}

func (h *fakeWSHost) AskedShell(asked string) (string, error) { return asked, nil }

func (h *fakeWSHost) RememberedShell(v string) string { return v }

func (h *fakeWSHost) ProgramOf(e workspace.Extra) *apphost.Program { return h.program(e.ID, "/") }

func (h *fakeWSHost) CloseApp(id string) { h.did = append(h.did, "close "+id) }

func (h *fakeWSHost) NeedWindow() error { return nil }

func (h *fakeWSHost) WindowTakesBare() bool { return true }

func (h *fakeWSHost) IsClosed() bool { return false }

func (h *fakeWSHost) WhileServing(f func()) { f() }

// testExtra は、ターミナル over の場所に出す App の欄。
func testExtra(id, over string) workspace.Extra {
	return workspace.Extra{ID: id, Kind: workspace.KindApp, Path: "/", MIME: "", Size: 0, App: "a", Over: over, EnvPath: "", Launch: nil, Ancestors: nil}
}

// fakeWS は、ターミナル 1 つのワークスペースがある表。
func fakeWS(t *testing.T) (h *fakeWSHost, w *workspace.Manager, id, term string) {
	t.Helper()
	h = newFakeWSHost()
	w = workspace.New(h.deps())
	id, term, err := w.Create("", "/", "", false, workspace.TabCommand{PaneID: "", Argv: nil, Env: nil, Name: "", Shell: "", CloseOnExit: false, Ancestors: nil})
	if err != nil {
		t.Fatal(err)
	}
	h.did = nil
	return h, w, id, term
}

// infoOf は、Window に渡すワークスペース id。無ければ nil。
func infoOf(w *workspace.Manager, id string) *workspace.Info {
	l, _ := w.Snapshot()
	if i := slices.IndexFunc(l, func(x *workspace.Info) bool { return x.ID == id }); i >= 0 {
		return l[i]
	}
	return nil
}

// folderInfo は、フォルダ dir（無いフォルダでもよい）にいるシェル 1 つのワークスペース。ホームは $HOME。
func folderInfo(dir string) *workspace.Info {
	h := newFakeWSHost()
	h.panes.Adopt(1, []*workspace.Pane{workspace.NewPane("t1", "w1", "", "", nil, false, h.program("t1", dir))})
	w := workspace.New(h.deps())
	var old workspace.HandoverWorkspace
	old.ID, old.Seq = "w1", 1
	w.Adopt(workspace.HandoverTable{Next: 1, NextExtra: 0, Focus: "", Workspaces: []workspace.HandoverWorkspace{old}})
	w.Recompute()
	return infoOf(w, "w1")
}

// str は、未定なら ""。
func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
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
	if err := w.AddOver(id, testExtra("", term), func(workspace.Extra) error { return failed }); !errors.Is(err, failed) || len(infoOf(w, id).Extras) != 0 {
		t.Errorf("a failed start: err %v, extras %v", err, infoOf(w, id).Extras)
	}
	var got string
	start := func(e workspace.Extra) error { got = e.ID; return nil }
	if err := w.AddOver(id, testExtra("", term), start); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.ExtraOf(id, got); !ok {
		t.Errorf("no extra %q", got)
	}
	if err := w.AddOver(id, testExtra("", term), func(workspace.Extra) error { t.Error("started twice"); return nil }); err == nil {
		t.Error("the second app over a terminal is accepted")
	}
}

// 前の serve から受け取った表。知らない種類の欄は受け取らず、並びを serve が持っていた版の木は、そのまま Window と次の serve に渡す。
func TestAdoptFromOldServe(t *testing.T) {
	const layout = `{"dir":"right","ratio":0.3,"a":{"pane":"t1"},"b":{"pane":"t2"}}`
	var old workspace.HandoverWorkspace
	data := `{"id":"w1","seq":1,"primary":"t1","root":"/x","kind":"git","layout":` + layout + `,"shj":{"socket":"/run/a.sock","pid":11,"panes":["t2"],"extras":[]},
		"extras":[{"id":"x1","kind":"pdf","path":"/x/a.pdf"},{"id":"x2","kind":"text","path":"/x/a.go"}]}`
	if err := json.Unmarshal([]byte(data), &old); err != nil {
		t.Fatal(err)
	}
	host := newFakeWSHost()
	host.kinds = []string{"pdf"}
	w := workspace.New(host.deps())
	w.Adopt(workspace.HandoverTable{Next: 1, NextExtra: 2, Focus: "", Workspaces: []workspace.HandoverWorkspace{old}})
	w.Recompute()
	x := infoOf(w, "w1")
	if x == nil {
		t.Fatal("no workspace")
	}
	if len(x.Extras) != 1 || x.Extras[0].ID != "x1" {
		t.Errorf("extras: %+v", x.Extras)
	}
	if got := string(x.Layout); got != layout {
		t.Errorf("the layout for the window: %s", got)
	}
	if next := w.Handover().Workspaces; len(next) != 1 || string(next[0].Layout) != layout {
		t.Errorf("the layout for the next serve: %+v", next)
	}
}
