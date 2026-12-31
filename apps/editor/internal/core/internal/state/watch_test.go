package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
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
	tb := a.desk.CurText()
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if got := tb.Buf.Text(); got != "agent\n" || tb.Dirty() {
		t.Fatalf("not reloaded: %q dirty=%v", got, tb.Dirty())
	}
	if a.status.Bad() || a.status.Msg().IsZero() {
		t.Fatalf("no info message: %q", a.status.Msg())
	}
}

func TestWatchKeepsUnsavedEdits(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.desk.CurText()
	pressKeys(a, "i", "x")
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if got := tb.Buf.Text(); got != "xone\n" || !a.status.Bad() {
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
	a.settings.Config.Editor.WatchFiles = false
	tb := a.desk.CurText()
	touchLater(t, tb.Buf.Path, "agent\n")
	a.Update(event.WatchTick{})
	if tb.Buf.Text() != "one\n" {
		t.Fatal("reloaded while disabled")
	}
}

func TestWatchIgnoresDeletedFile(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	tb := a.desk.CurText()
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
	dir := a.root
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
	a.explorer.Refresh()
	if a.explorer.Git()[path] != "" {
		t.Fatalf("clean file marked: %q", a.explorer.Git()[path])
	}
	tick := func(n int) {
		for range n {
			a.Update(event.WatchTick{})
		}
	}
	hasNode := func(name string) bool {
		for _, n := range a.explorer.Flat() {
			if n.Name == name {
				return true
			}
		}
		return false
	}

	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644)
	os.WriteFile(path, []byte("changed\n"), 0o644)
	tick(explorer.RefreshTicks - 1)
	if a.explorer.Git()[path] != "" || hasNode("new.txt") {
		t.Fatal("tree refreshed before it was due")
	}
	tick(1)
	if a.explorer.Git()[path] != "M" {
		t.Fatalf("modified mark missing: %q", a.explorer.Git()[path])
	}
	if !hasNode("new.txt") {
		t.Fatal("externally created file not in tree")
	}

	extcmd.Run(dir, nil, "git", "checkout", ".")
	tick(explorer.RefreshTicks - 1)
	if a.explorer.Git()[path] != "M" {
		t.Fatalf("mark cleared before the reload was due: %q", a.explorer.Git()[path])
	}
	tick(1)
	if a.explorer.Git()[path] != "" {
		t.Fatalf("stale mark: %q", a.explorer.Git()[path])
	}
}
