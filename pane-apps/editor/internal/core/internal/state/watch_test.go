package state_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
)

func touchLater(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Minute)
	os.Chtimes(path, future, future)
}

func TestWatchReloadsCleanBuffer(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.Facts().Cur.Text()
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if got := tb.Buf.Text(); got != "agent\n" || tb.Dirty() {
		t.Fatalf("not reloaded: %q dirty=%v", got, tb.Dirty())
	}
	if inside(a).Status.Bad() || inside(a).Status.Msg().IsZero() {
		t.Fatalf("no info message: %q", inside(a).Status.Msg())
	}
}

func TestWatchKeepsUnsavedEdits(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.Facts().Cur.Text()
	pressKeys(a, "i", "x")
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if got := tb.Buf.Text(); got != "xone\n" || !inside(a).Status.Bad() {
		t.Fatalf("edits lost or no warning: %q", got)
	}
	// auto-save must not overwrite the other process's change
	a.Update(event.AutoSaveDue{SaveDue: desk.Due(tb)})
	if b, _ := os.ReadFile(tb.Buf.Path); string(b) != "agent\n" {
		t.Fatalf("auto-save overwrote disk: %q", b)
	}
	// :reload takes the disk version
	a.ExecCommand("reload")
	if got := tb.Buf.Text(); got != "agent\n" || tb.Buf.DiskChanged() {
		t.Fatalf("reload: %q", got)
	}
}

func TestWatchDisabled(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	inside(a).Cfg.Editor.WatchFiles = false
	tb := a.Facts().Cur.Text()
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if tb.Buf.Text() != "one\n" {
		t.Fatal("reloaded while disabled")
	}
}

func TestWatchIgnoresDeletedFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.Facts().Cur.Text()
	os.Remove(tb.Buf.Path)
	a.Update(event.WatchTick{})
	if got := tb.Buf.Text(); got != "one\n" || tb.Dirty() {
		t.Fatalf("buffer changed after delete: %q", got)
	}
}

func TestWatchRefreshesTreeAfterExternalChange(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	a := newCoreWithText(t, "one\n")
	dir := a.Facts().Root
	// b.txt is not open in a tab, so only the periodic refresh can notice it.
	path := filepath.Join(dir, "b.txt")
	os.WriteFile(path, []byte("b\n"), 0o644)
	if out, err := extcmd.Run(dir, nil, "git", "init", "-q"); err != nil {
		t.Skipf("git unavailable: %v %s", err, out)
	}
	git := []string{"-c", "user.name=t", "-c", "user.email=t@t"}
	if out, err := extcmd.Run(dir, nil, "git", append(git, "add", "a.txt", "b.txt")...); err != nil {
		t.Skipf("git add failed: %v %s", err, out)
	}
	if out, err := extcmd.Run(dir, nil, "git", append(git, "commit", "-qm", "init")...); err != nil {
		t.Skipf("git commit failed: %v %s", err, out)
	}
	inside(a).Explorer.Refresh()
	if inside(a).Explorer.Git()[path] != "" {
		t.Fatalf("clean file marked: %q", inside(a).Explorer.Git()[path])
	}
	tick := func(n int) {
		for range n {
			a.Update(event.WatchTick{})
		}
	}
	hasNode := func(name string) bool {
		for _, n := range inside(a).Explorer.Flat() {
			if n.Name == name {
				return true
			}
		}
		return false
	}

	// The time of the folder is put back, so that the new file changes it even on a
	// disk with coarse times.
	past := time.Now().Add(-time.Minute)
	if err := os.Chtimes(dir, past, past); err != nil {
		t.Fatal(err)
	}
	inside(a).Explorer.Refresh()
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644)
	os.WriteFile(path, []byte("changed\n"), 0o644)
	tick(1)
	if !hasNode("new.txt") {
		t.Fatal("externally created file not in tree at the next tick")
	}
	tick(explorer.RefreshTicks - 2)
	if inside(a).Explorer.Git()[path] != "" {
		t.Fatal("marks refreshed before they were due")
	}
	tick(1)
	if inside(a).Explorer.Git()[path] != "M" {
		t.Fatalf("modified mark missing: %q", inside(a).Explorer.Git()[path])
	}

	extcmd.Run(dir, nil, "git", "checkout", ".")
	tick(explorer.RefreshTicks - 1)
	if inside(a).Explorer.Git()[path] != "M" {
		t.Fatalf("mark cleared before the reload was due: %q", inside(a).Explorer.Git()[path])
	}
	tick(1)
	if inside(a).Explorer.Git()[path] != "" {
		t.Fatalf("stale mark: %q", inside(a).Explorer.Git()[path])
	}
}
