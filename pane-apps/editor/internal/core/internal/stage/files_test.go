package stage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// shelf shows the files of a folder and writes them.
type shelf struct {
	stage.Files
	stage.Disk
	on   stage.Stage
	keys *editkeys.State
}

// filesIn is what shows and writes the files of a new folder, which holds a.txt and b.txt of three lines
// each. The keys are in f.
func filesIn(t *testing.T, f regions.Focus, single bool) shelf {
	t.Helper()
	root := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(root, n), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var cfg settings.Config
	d, lang := desk.New(desk.Place{Root: root, Top: root, Single: single}, nil), language.New(&cfg, root)
	t.Cleanup(lang.Stop)
	s, _ := on(f, laid(true, false, false), single)
	status := new(statusline.State)
	disk := stage.Disk{
		Desk: &d, Servers: stage.Servers{Lang: &lang, Status: status, Single: single}, Tree: explorer.New(root), Status: status, Root: root,
	}
	keys := new(editkeys.State)
	return shelf{Files: stage.NewFiles(s, disk, keys, func(uint32) {}), Disk: disk, on: s, keys: keys}
}

func (f shelf) at(name string) string { return filepath.Join(f.Root, name) }

// A file that is shown takes the keys; one that cannot be leaves them where they are.
func TestShowGivesTheKeysToWhatIsShown(t *testing.T) {
	f := filesIn(t, regions.FocusExplorer, false)
	if err := os.Mkdir(f.at("folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	if f.Show(f.at("folder"), func(*desk.Tab) { t.Error("the cursor is put in a file that is not shown") }) {
		t.Error("a folder is shown")
	}
	if got := f.on.Regions.Focus(); got != regions.FocusExplorer {
		t.Errorf("the keys went to %v", got)
	}
	if !f.Show(f.at("a.txt"), func(tab *desk.Tab) { f.PutAt(tab, 2, 99) }) {
		t.Fatal("a.txt is not shown")
	}
	if got, want := f.Desk.CurText().Buf.Cur, (buffer.Pos{Row: 1, Col: 3}); got != want {
		t.Errorf("the cursor is at %v, want %v", got, want)
	}
	if got := f.on.Regions.Focus(); got != regions.FocusEditor {
		t.Errorf("the keys are in %v", got)
	}
}

// Going to another file is gone back on, to the line that it was left on.
func TestGoToIsGoneBackOn(t *testing.T) {
	f := filesIn(t, regions.FocusEditor, false)
	f.Show(f.at("a.txt"), func(tab *desk.Tab) { f.PutAt(tab, 3, 0) })
	f.GoTo(f.at("b.txt"), nil)
	f.on.Focus(regions.FocusExplorer)
	f.Jump(f.Desk.Cur(), -1, func(*desk.Tab) (none desk.Hang) { return none })
	if tab := f.Desk.CurText(); tab.Path() != f.at("a.txt") || tab.Buf.Cur.Row != 2 {
		t.Errorf("back in %s at %v", tab.Path(), tab.Buf.Cur)
	}
	if got := f.on.Regions.Focus(); got != regions.FocusEditor {
		t.Errorf("the keys are in %v", got)
	}
}

// With the last file closed the file tree has the keys, where there is one.
func TestClosingTheLastFile(t *testing.T) {
	for single, want := range map[bool]regions.Focus{false: regions.FocusExplorer, true: regions.FocusEditor} {
		f := filesIn(t, regions.FocusEditor, single)
		f.Open(f.at("a.txt"))
		f.Close(f.Desk.CurTab())
		if got := f.on.Regions.Focus(); got != want {
			t.Errorf("single %v: the keys are in %v, want %v", single, got, want)
		}
	}
}

// Single-file mode has no language server, and the indent of the language all the same.
func TestSingleFileModeHasTheIndentOfTheLanguage(t *testing.T) {
	f := filesIn(t, regions.FocusEditor, true)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg, err := settings.Load(f.Root, settings.Options{DirSuffix: "", Sections: nil, NoProject: false})
	if err != nil {
		t.Fatal(err)
	}
	f.Servers.Lang.Configure(cfg)
	if err := os.WriteFile(f.at("a.ts"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tab, ok := f.OpenText(f.at("a.ts"))
	if !ok {
		t.Fatal("a.ts is not shown")
	}
	if got := tab.Buf.IndentUnit(); got != "  " || tab.Lang() != nil {
		t.Errorf("one level is %q, and the language servers are of %v", got, tab.Lang())
	}
}

// A file that cannot be written keeps its changes, and the caller and the person are told.
func TestSaveSaysHowItWent(t *testing.T) {
	f := filesIn(t, regions.FocusEditor, false)
	tab, ok := f.OpenText(f.at("a.txt"))
	if !ok {
		t.Fatal("a.txt is not shown")
	}
	edit := buffer.Edit{Start: buffer.Pos{Row: 0, Col: 0}, End: buffer.Pos{Row: 0, Col: 0}, Text: "x"}
	tab.Buf.ApplyEdits([]buffer.Edit{edit})
	if err := f.Save(tab); err != nil || tab.Dirty() || f.Status.Bad() {
		t.Errorf("saved: %v, dirty %v, told %v", err, tab.Dirty(), f.Status.Msg())
	}
	tab.Buf.ApplyEdits([]buffer.Edit{edit})
	if err := os.RemoveAll(f.Root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.Root, nil, 0o644); err != nil { // a file where the folder was
		t.Fatal(err)
	}
	for how, save := range map[string]func() error{"one": func() error { return f.Save(tab) }, "all": f.SaveAll} {
		f.Status.Clear()
		if err := save(); err == nil || !tab.Dirty() || !f.Status.Bad() {
			t.Errorf("%s: not saved: %v, dirty %v, told %v", how, err, tab.Dirty(), f.Status.Msg())
		}
	}
}
