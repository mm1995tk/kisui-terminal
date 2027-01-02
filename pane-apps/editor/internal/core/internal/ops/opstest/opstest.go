// Package opstest is what the operations (internal/core/internal/ops) are tested on without a
// State: the files of a folder, with what shows and writes them, and a UI that records what it
// is told. A part that only some operations use is made by their tests. Only test files import
// it.
package opstest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/yanks"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// UI is a UI that records what it is told, in order.
type UI struct {
	event.Port // does nothing with the rest
	Told       []string
}

func (u *UI) tell(format string, a ...any) { u.Told = append(u.Told, fmt.Sprintf(format, a...)) }

// WriteClipboard records "copy <text>".
func (u *UI) WriteClipboard(text string) { u.tell("copy %s", text) }

// OpenURL records "open <url>".
func (u *UI) OpenURL(to event.URLToOpen) { u.tell("open %s", to.URL) }

// TermPaste records "paste <text>".
func (u *UI) TermPaste(s string) { u.tell("paste %s", s) }

// TermCd records "cd <folder>".
func (u *UI) TermCd(dir string) { u.tell("cd %s", dir) }

// ImageClosed records "image closed <id>".
func (u *UI) ImageClosed(id uint32) { u.tell("image closed %d", id) }

// SetPalette records "theme <name>".
func (u *UI) SetPalette(t *theme.Theme) { u.tell("theme %s", t.Name) }

// ConfigRead records "settings read".
func (u *UI) ConfigRead(*settings.Config) { u.tell("settings read") }

// SelectionCopied records "selection copied".
func (u *UI) SelectionCopied() { u.tell("selection copied") }

// Folder is a folder with what shows and writes its files. The keys are in the editor.
type Folder struct {
	Root    string
	Desk    *desk.State
	Lang    *language.State // with no server
	Keys    *editkeys.State
	Tree    *explorer.Tree
	Status  *statusline.State
	Regions *regions.State // of a screen of 100 x 30 cells
	History *yanks.History
	Stage   stage.Stage
	Disk    stage.Disk
	Files   stage.Files
	UI      *UI
}

// Open is a new folder that holds files, by their names, with none of them open.
func Open(t *testing.T, files map[string]string) Folder {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var cfg settings.Config
	d, lang := desk.New(desk.Place{Root: root, Top: root, Single: false}, nil), language.New(&cfg, root)
	t.Cleanup(lang.Stop)
	r := regions.Start(regions.FocusEditor)
	r.Resize(frame.Sizes{
		ScreenW: 100, ScreenH: 30, EditRows: 28, EditorCols: 80, TextCols: 80, DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
	})
	status, tree, keys := new(statusline.State), explorer.New(root), new(editkeys.State)
	ui := &UI{Port: event.PortOrNop(nil), Told: nil}
	s := stage.Stage{Regions: &r, UI: ui, Single: false}
	disk := stage.Disk{
		Desk: &d, Servers: stage.Servers{Lang: &lang, Status: status, Single: false}, Tree: tree, Status: status, Root: root,
	}
	return Folder{
		Root: root, Desk: &d, Lang: &lang, Keys: keys, Tree: tree, Status: status, Regions: &r,
		History: new(yanks.History), Stage: s, Disk: disk, Files: stage.NewFiles(s, disk, keys, ui.ImageClosed), UI: ui,
	}
}

// At is the path of the file name.
func (f Folder) At(name string) string { return filepath.Join(f.Root, name) }

// Show opens the file name, whose tab is the current one then.
func (f Folder) Show(t *testing.T, name string) *desk.Tab {
	t.Helper()
	if !f.Files.Show(f.At(name), nil) {
		t.Fatalf("%s is not shown: %s", name, f.Status.Msg())
	}
	return f.Desk.CurTab()
}

// Copies is what copies a text, to UI and History.
func (f Folder) Copies() ops.Copies { return ops.NewCopies(f.History, f.Keys, f.UI, f.Status, f.Root) }

// Shows fails unless the file name is the one shown, with the cursor on row.
func (f Folder) Shows(t *testing.T, name string, row int) {
	t.Helper()
	tab := f.Desk.CurText()
	if tab == nil {
		t.Errorf("no text is shown, want %s", name)
		return
	}
	if tab.Path() != f.At(name) || tab.Buf.Cur.Row != row {
		t.Errorf("%s is shown at row %d, want %s at %d", tab.Path(), tab.Buf.Cur.Row, name, row)
	}
}

// Holds fails unless the file name holds want on the disk.
func (f Folder) Holds(t *testing.T, name, want string) {
	t.Helper()
	if b, err := os.ReadFile(f.At(name)); err != nil || string(b) != want {
		t.Errorf("%s holds %q (%v), want %q", name, b, err, want)
	}
}

// Says fails unless the status line shows want, as an error when bad.
func (f Folder) Says(t *testing.T, want string, bad bool) {
	t.Helper()
	if got := f.Status.Msg().String(); got != want || f.Status.Bad() != bad {
		t.Errorf("the status line says %q (error %v), want %q (error %v)", got, f.Status.Bad(), want, bad)
	}
}

// Only is the one effect of effs, which must be a T.
func Only[T event.Effect](t *testing.T, effs []event.Effect) T {
	t.Helper()
	if len(effs) == 1 {
		if e, ok := effs[0].(T); ok {
			return e
		}
	}
	t.Fatalf("the effects are %#v", effs)
	panic("unreachable")
}

// ItemAt is where the item of the key is in the popup p, as a UI says what was pressed: its list
// among the lists of the body, from the top, and its row in that list.
func ItemAt(t *testing.T, p view.Popup, key string) (list, row int) {
	t.Helper()
	for _, v := range p.Body {
		switch v := v.(type) {
		case view.List:
			if row = slices.IndexFunc(v.Items, func(it view.Item) bool { return it.Key == key }); row >= 0 {
				return list, row
			}
			list++
		case view.Split:
			if _, ok := v.First.(view.List); ok {
				list++
			}
		case view.Text, view.Tree:
			// has no items to press
		}
	}
	t.Fatalf("no item of the popup has the key %q", key)
	panic("unreachable")
}
