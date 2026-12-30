package state

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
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
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	if !a.openTransient(ps[0]) || !a.openTransient(ps[1]) {
		t.Fatal("openTransient failed")
	}
	if len(a.tabs.All()) != 2 || a.tabs.Cur() != a.tabs.All()[1] || a.tabs.All()[1].Path() != ps[1] || !a.tabs.All()[1].Transient {
		t.Fatalf("tabs = %d active = %s", len(a.tabs.All()), a.Cur().Path())
	}
	if a.tabs.All()[0].Transient {
		t.Fatal("a tab opened normally became transient")
	}
}

// A replaced transient tab keeps its place among the tabs.
func TestTransientTabKeepsPosition(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt", "d.txt")
	a.openTransient(ps[0])
	a.OpenFile(ps[1])
	a.openTransient(ps[2])
	if len(a.tabs.All()) != 3 || a.tabs.All()[1].Path() != ps[2] || a.tabs.Cur() != a.tabs.All()[1] {
		t.Fatalf("tabs = %d tab1 = %s active = %s", len(a.tabs.All()), a.tabs.All()[1].Path(), a.Cur().Path())
	}
}

func TestTransientTabKeptByEditOrOpen(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt", "d.txt")

	a.openTransient(ps[0])
	a.regions.SetFocus(regions.FocusEditor)
	a.editKeys.StartInsert()
	a.Update(keys.Key{
		Code:        'x',
		Text:        "x",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if a.tabs.All()[1].Transient {
		t.Fatal("an edit did not keep the tab")
	}

	a.openTransient(ps[1])
	a.OpenFile(ps[1])
	if a.tabs.All()[2].Transient {
		t.Fatal("opening normally did not keep the tab")
	}

	// a file already open normally stays as it is
	a.openTransient(ps[0])
	if a.tabs.Cur() != a.tabs.All()[1] || a.tabs.All()[1].Transient {
		t.Fatalf("active = %s transient = %v", a.Cur().Path(), a.tabs.All()[1].Transient)
	}
	a.openTransient(ps[2])
	if len(a.tabs.All()) != 4 {
		t.Fatalf("tabs = %d", len(a.tabs.All()))
	}
}

func TestTransientTabKeptOnDiskChange(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt")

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
	if !a.tabs.All()[1].Transient {
		t.Fatal("a change on disk made the tab normal")
	}
}

func TestCloseAllAndOthers(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	a.OpenFile(ps[0])
	a.OpenFile(ps[1])
	if len(a.tabs.All()) != 3 {
		t.Fatalf("tabs=%d", len(a.tabs.All()))
	}
	a.tabs.All()[0].Buf.Dirty = true
	a.ExecCommand("bco")
	if len(a.tabs.All()) != 3 || !a.status.Bad() {
		t.Fatalf("bco with unsaved changes: tabs=%d err=%v", len(a.tabs.All()), a.status.Bad())
	}
	a.ExecCommand("bca")
	if len(a.tabs.All()) != 3 {
		t.Fatalf("bca with unsaved changes: tabs=%d", len(a.tabs.All()))
	}
	a.ExecCommand("bco!")
	if len(a.tabs.All()) != 1 || a.Cur() == nil || a.Cur().Path() != ps[1] {
		t.Fatalf("bco!: tabs=%d", len(a.tabs.All()))
	}
	a.OpenFile(ps[0])
	a.ExecCommand("bca")
	if len(a.tabs.All()) != 0 {
		t.Fatalf("bca: tabs=%d", len(a.tabs.All()))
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
	pic := filepath.Join(a.root, "a.png")
	if err := os.WriteFile(pic, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	ps := writeFiles(t, a.root, "b.txt")
	if !a.openTransient(pic) {
		t.Fatal("openTransient of the image failed")
	}
	if cur := a.tabs.Cur(); cur.Kind() != TabImage || !cur.Transient {
		t.Fatalf("kind = %v transient = %v", cur.Kind(), cur.Transient)
	}
	a.KeepTransients()
	if !a.tabs.Cur().Transient {
		t.Fatal("an image tab was kept without being opened")
	}
	if !a.openTransient(ps[0]) {
		t.Fatal("openTransient of the text failed")
	}
	if len(a.tabs.All()) != 2 || a.tabs.Cur().Path() != ps[0] || !a.tabs.Cur().Transient {
		t.Fatalf("tabs = %d active = %s", len(a.tabs.All()), a.Cur().Path())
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
	pic := filepath.Join(a.root, "a.png")
	if err := os.WriteFile(pic, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	ps := writeFiles(t, a.root, "b.txt")
	if !a.openTransient(pic) || !a.OpenFile(pic) {
		t.Fatal("opening the image failed")
	}
	if a.tabs.Cur().Transient {
		t.Fatal("an image opened explicitly stayed transient")
	}
	if !a.openTransient(ps[0]) || len(a.tabs.All()) != 3 {
		t.Fatalf("the kept image was replaced: %d tabs", len(a.tabs.All()))
	}
}
