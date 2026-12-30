package state

import (
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
)

func TestCopyPathActiveTab(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.copyPath(a.activePath(), false)
	if a.editKeys.Register() != "a.txt" || a.status.Bad() {
		t.Fatalf("relative: clipboard=%q msg=%q", a.editKeys.Register(), a.status.Msg())
	}
	a.copyPath(a.activePath(), true)
	if want := filepath.Join(a.root, "a.txt"); a.editKeys.Register() != want {
		t.Fatalf("absolute: clipboard=%q want %q", a.editKeys.Register(), want)
	}
	if a.status.Msg().IsZero() {
		t.Fatal("copied path is not shown")
	}
}

func TestCopyPathNoFile(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.copyPath("", false)
	if !a.status.Bad() {
		t.Fatalf("expected error message, got %q", a.status.Msg())
	}
}

func TestCopyPathExplorerKeys(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.explorer.Reveal(filepath.Join(a.root, "a.txt"))
	a.regions.SetFocus(regions.FocusExplorer)
	pressKeys(a, "y")
	if a.editKeys.Register() != "a.txt" {
		t.Fatalf("y -> %q", a.editKeys.Register())
	}
	pressKeys(a, "Y")
	if want := filepath.Join(a.root, "a.txt"); a.editKeys.Register() != want {
		t.Fatalf("Y -> %q want %q", a.editKeys.Register(), want)
	}
}

func TestCopyPathColonCommands(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.ExecCommand("copy-rel")
	if a.editKeys.Register() != "a.txt" {
		t.Fatalf(":copy-rel -> %q", a.editKeys.Register())
	}
	a.ExecCommand("copy-abs")
	if want := filepath.Join(a.root, "a.txt"); a.editKeys.Register() != want {
		t.Fatalf(":copy-abs -> %q want %q", a.editKeys.Register(), want)
	}
}
