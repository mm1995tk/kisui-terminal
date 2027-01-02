package state_test

import (
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
)

func TestCopyPathActiveTab(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.CurPath().CopyRel()
	if inside(a).EditKeys.Register() != "a.txt" || inside(a).Status.Bad() {
		t.Fatalf("relative: clipboard=%q msg=%q", inside(a).EditKeys.Register(), inside(a).Status.Msg())
	}
	a.CurPath().CopyAbs()
	if want := filepath.Join(a.Facts().Root, "a.txt"); inside(a).EditKeys.Register() != want {
		t.Fatalf("absolute: clipboard=%q want %q", inside(a).EditKeys.Register(), want)
	}
	if inside(a).Status.Msg().IsZero() {
		t.Fatal("copied path is not shown")
	}
}

func TestCopyPathNoFile(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Copies().Path("", false)
	if !inside(a).Status.Bad() {
		t.Fatalf("expected error message, got %q", inside(a).Status.Msg())
	}
}

func TestCopyPathExplorerKeys(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	inside(a).Explorer.Reveal(filepath.Join(a.Facts().Root, "a.txt"))
	inside(a).Regions.SetFocus(regions.FocusExplorer)
	pressKeys(a, "y")
	if inside(a).EditKeys.Register() != "a.txt" {
		t.Fatalf("y -> %q", inside(a).EditKeys.Register())
	}
	pressKeys(a, "Y")
	if want := filepath.Join(a.Facts().Root, "a.txt"); inside(a).EditKeys.Register() != want {
		t.Fatalf("Y -> %q want %q", inside(a).EditKeys.Register(), want)
	}
}

func TestCopyPathColonCommands(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.ExecCommand("copy-rel")
	if inside(a).EditKeys.Register() != "a.txt" {
		t.Fatalf(":copy-rel -> %q", inside(a).EditKeys.Register())
	}
	a.ExecCommand("copy-abs")
	if want := filepath.Join(a.Facts().Root, "a.txt"); inside(a).EditKeys.Register() != want {
		t.Fatalf(":copy-abs -> %q want %q", inside(a).EditKeys.Register(), want)
	}
}
