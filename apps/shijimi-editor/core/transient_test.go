package core

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
)

func writeFiles(t *testing.T, dir string, names ...string) []string {
	t.Helper()
	ps := make([]string, len(names))
	for i, n := range names {
		ps[i] = filepath.Join(dir, n)
		if err := os.WriteFile(ps[i], []byte(n+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return ps
}

// The next transient tab takes the place of the previous one.
func TestTransientTabReplacesPrevious(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt")
	if !a.openTransient(ps[0]) || !a.openTransient(ps[1]) {
		t.Fatal("openTransient failed")
	}
	if len(a.Tabs) != 2 || a.Active != 1 || a.Tabs[1].Path() != ps[1] || !a.Tabs[1].Transient {
		t.Fatalf("tabs = %d active = %d", len(a.Tabs), a.Active)
	}
	if a.Tabs[0].Transient {
		t.Fatal("a tab opened normally became transient")
	}
}

// A replaced transient tab keeps its place among the tabs.
func TestTransientTabKeepsPosition(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt", "d.txt")
	a.openTransient(ps[0])
	a.OpenFile(ps[1])
	a.openTransient(ps[2])
	if len(a.Tabs) != 3 || a.Tabs[1].Path() != ps[2] || a.Active != 1 {
		t.Fatalf("tabs = %d tab1 = %s active = %d", len(a.Tabs), a.Tabs[1].Path(), a.Active)
	}
}

func TestTransientTabKeptByEditOrOpen(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt", "d.txt")

	a.openTransient(ps[0])
	a.Focus = FocusEditor
	a.Helix.Mode = ModeInsert
	a.Update(keys.Key{
		Code:        'x',
		Text:        "x",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if a.Tabs[1].Transient {
		t.Fatal("an edit did not keep the tab")
	}

	a.openTransient(ps[1])
	a.OpenFile(ps[1])
	if a.Tabs[2].Transient {
		t.Fatal("opening normally did not keep the tab")
	}

	// a file already open normally stays as it is
	a.openTransient(ps[0])
	if a.Active != 1 || a.Tabs[1].Transient {
		t.Fatalf("active = %d transient = %v", a.Active, a.Tabs[1].Transient)
	}
	a.openTransient(ps[2])
	if len(a.Tabs) != 4 {
		t.Fatalf("tabs = %d", len(a.Tabs))
	}
}

func TestExplorerKeysTransient(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt")
	a.Explorer.Refresh()
	a.Explorer.Reveal(ps[0])
	a.Focus = FocusExplorer
	pressKeys(a, "l")
	if len(a.Tabs) != 2 || !a.Tabs[1].Transient || a.Focus != FocusExplorer {
		t.Fatalf("l: tabs = %d focus = %v", len(a.Tabs), a.Focus)
	}
	pressKeys(a, "enter")
	if len(a.Tabs) != 2 || a.Tabs[1].Transient || a.Focus != FocusEditor {
		t.Fatalf("enter: tabs = %d focus = %v", len(a.Tabs), a.Focus)
	}
}

func TestTransientTabKeptOnDiskChange(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt")

	a.openTransient(ps[0])
	if err := os.WriteFile(ps[0], []byte("changed outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Minute)
	os.Chtimes(ps[0], future, future)
	if !a.checkDiskChanges() {
		t.Fatal("the change on disk was not picked up")
	}
	a.KeepTransients()
	if !a.Tabs[1].Transient {
		t.Fatal("a change on disk made the tab normal")
	}
}

func TestCloseAllAndOthers(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.Root, "b.txt", "c.txt")
	a.OpenFile(ps[0])
	a.OpenFile(ps[1])
	if len(a.Tabs) != 3 {
		t.Fatalf("tabs=%d", len(a.Tabs))
	}
	a.Tabs[0].Buf.Dirty = true
	a.ExecCommand("bco")
	if len(a.Tabs) != 3 || !a.Status.Err {
		t.Fatalf("bco with unsaved changes: tabs=%d err=%v", len(a.Tabs), a.Status.Err)
	}
	a.ExecCommand("bca")
	if len(a.Tabs) != 3 {
		t.Fatalf("bca with unsaved changes: tabs=%d", len(a.Tabs))
	}
	a.ExecCommand("bco!")
	if len(a.Tabs) != 1 || a.Cur() == nil || a.Cur().Path() != ps[1] {
		t.Fatalf("bco!: tabs=%d", len(a.Tabs))
	}
	a.OpenFile(ps[0])
	a.ExecCommand("bca")
	if len(a.Tabs) != 0 {
		t.Fatalf("bca: tabs=%d", len(a.Tabs))
	}
}

// An image can be the transient tab too, and the next transient tab, an image
// or a text, takes its place.
func TestTransientImageTab(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	pic := filepath.Join(a.Root, "a.png")
	if err := os.WriteFile(pic, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	ps := writeFiles(t, a.Root, "b.txt")
	if !a.openTransient(pic) {
		t.Fatal("openTransient of the image failed")
	}
	if cur := a.Tabs[a.Active]; cur.Kind() != TabImage || !cur.Transient {
		t.Fatalf("kind = %v transient = %v", cur.Kind(), cur.Transient)
	}
	a.KeepTransients()
	if !a.Tabs[a.Active].Transient {
		t.Fatal("an image tab was kept without being opened")
	}
	if !a.openTransient(ps[0]) {
		t.Fatal("openTransient of the text failed")
	}
	if len(a.Tabs) != 2 || a.Tabs[a.Active].Path() != ps[0] || !a.Tabs[a.Active].Transient {
		t.Fatalf("tabs = %d active = %d", len(a.Tabs), a.Active)
	}
}

// Opening a previewed image explicitly keeps it, as it does a text tab.
func TestTransientImageKeptByOpen(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	pic := filepath.Join(a.Root, "a.png")
	if err := os.WriteFile(pic, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	ps := writeFiles(t, a.Root, "b.txt")
	if !a.openTransient(pic) || !a.OpenFile(pic) {
		t.Fatal("opening the image failed")
	}
	if a.Tabs[a.Active].Transient {
		t.Fatal("an image opened explicitly stayed transient")
	}
	if !a.openTransient(ps[0]) || len(a.Tabs) != 3 {
		t.Fatalf("the kept image was replaced: %d tabs", len(a.Tabs))
	}
}
