package state

import (
	"os"
	"path/filepath"
	"testing"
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

func TestCloseAllAndOthers(t *testing.T) {
	a := newCoreWithText(t, "one\n")
	ps := writeFiles(t, a.root, "b.txt", "c.txt")
	a.OpenFile(ps[0])
	a.OpenFile(ps[1])
	if len(a.desk.All()) != 3 {
		t.Fatalf("tabs=%d", len(a.desk.All()))
	}
	a.desk.All()[0].Buf.Dirty = true
	a.ExecCommand("bco")
	if len(a.desk.All()) != 3 || !a.status.Bad() {
		t.Fatalf("bco with unsaved changes: tabs=%d err=%v", len(a.desk.All()), a.status.Bad())
	}
	a.ExecCommand("bca")
	if len(a.desk.All()) != 3 {
		t.Fatalf("bca with unsaved changes: tabs=%d", len(a.desk.All()))
	}
	a.ExecCommand("bco!")
	if len(a.desk.All()) != 1 || a.Cur() == nil || a.Cur().Path() != ps[1] {
		t.Fatalf("bco!: tabs=%d", len(a.desk.All()))
	}
	a.OpenFile(ps[0])
	a.ExecCommand("bca")
	if len(a.desk.All()) != 0 {
		t.Fatalf("bca: tabs=%d", len(a.desk.All()))
	}
}
