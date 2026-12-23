package core

import (
	"path/filepath"
	"testing"
)

func TestCopyPathActiveTab(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.copyPath(a.activePath(), false)
	if a.Clipboard != "a.txt" || a.Status.Err {
		t.Fatalf("relative: clipboard=%q msg=%q", a.Clipboard, a.Status.Msg)
	}
	a.copyPath(a.activePath(), true)
	if want := filepath.Join(a.Root, "a.txt"); a.Clipboard != want {
		t.Fatalf("absolute: clipboard=%q want %q", a.Clipboard, want)
	}
	if a.Status.Msg.IsZero() {
		t.Fatal("copied path is not shown")
	}
}

func TestCopyPathNoFile(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.copyPath("", false)
	if !a.Status.Err {
		t.Fatalf("expected error message, got %q", a.Status.Msg)
	}
}

func TestCopyPathExplorerKeys(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.Explorer.Reveal(filepath.Join(a.Root, "a.txt"))
	a.Focus = FocusExplorer
	pressKeys(a, "y")
	if a.Clipboard != "a.txt" {
		t.Fatalf("y -> %q", a.Clipboard)
	}
	pressKeys(a, "Y")
	if want := filepath.Join(a.Root, "a.txt"); a.Clipboard != want {
		t.Fatalf("Y -> %q want %q", a.Clipboard, want)
	}
}

func TestCopyPathColonCommands(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.ExecCommand("copy-rel")
	if a.Clipboard != "a.txt" {
		t.Fatalf(":copy-rel -> %q", a.Clipboard)
	}
	a.ExecCommand("copy-abs")
	if want := filepath.Join(a.Root, "a.txt"); a.Clipboard != want {
		t.Fatalf(":copy-abs -> %q want %q", a.Clipboard, want)
	}
}
