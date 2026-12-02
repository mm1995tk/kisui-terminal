package server

import (
	"os"
	"path/filepath"
	"testing"
)

// kisui が自分で動かす git は、リポジトリの設定にあるコマンド（core.fsmonitor）を動かさない。
func TestReadGitDoesNotRunRepositoryCommands(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	write(t, filepath.Join(root, "a.txt"), "a")
	gitDo(t, root, "add", "a.txt")
	gitDo(t, root, "commit", "-qm", "init")
	marker := filepath.Join(t.TempDir(), "ran")
	gitDo(t, root, "config", "core.fsmonitor", "touch "+marker+"; true")
	write(t, filepath.Join(root, "b.txt"), "b")

	if _, ok := readGit(root); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, _, ok := aheadBehind(root); ok {
		t.Fatal("aheadBehind: no upstream, want ok == false")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
}
