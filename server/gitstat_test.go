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

	if _, ok := readGit(root, false); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, _, ok := aheadBehind(root, false); ok {
		t.Fatal("aheadBehind: no upstream, want ok == false")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
}

// shj がフォルダを制限モードで開いているときは、kisui の git もリポジトリの filter を動かさない（#581）。
// filter は git を動かすたびに config から読むので、あとから足したものも切る。
func TestRestrictedReadGitRunsNoFilter(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	write(t, filepath.Join(root, ".gitattributes"), "*.txt filter=Mark\n")
	write(t, filepath.Join(root, "a.txt"), "a")
	gitDo(t, root, "add", ".")
	gitDo(t, root, "commit", "-qm", "init")
	marker := filepath.Join(t.TempDir(), "ran")
	gitDo(t, root, "config", "filter.Mark.clean", "touch "+marker+"; cat")
	write(t, filepath.Join(root, "a.txt"), "b")

	if _, ok := readGit(root, true); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the repository's filter ran in restricted mode")
	}
	if _, ok := readGit(root, false); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the filter does not run outside restricted mode")
	}
}

// 制限モードでは、サブモジュールの中も見ない。サブモジュールの filter は親の config に無く、切れないため。
// 親の config の submodule.<名前>.ignore が見るように言っていても同じ。
func TestRestrictedReadGitSkipsSubmodules(t *testing.T) {
	sub := t.TempDir()
	gitInit(t, sub)
	write(t, filepath.Join(sub, ".gitattributes"), "*.txt filter=Mark\n")
	write(t, filepath.Join(sub, "a.txt"), "a")
	gitDo(t, sub, "add", ".")
	gitDo(t, sub, "commit", "-qm", "init")
	root := t.TempDir()
	gitInit(t, root)
	gitDo(t, root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", sub, "sub")
	gitDo(t, root, "commit", "-qm", "sub")
	gitDo(t, root, "config", "submodule.sub.ignore", "none")
	marker := filepath.Join(t.TempDir(), "ran")
	gitDo(t, filepath.Join(root, "sub"), "config", "filter.Mark.clean", "touch "+marker+"; cat")
	write(t, filepath.Join(root, "sub", "a.txt"), "b")

	if _, ok := readGit(root, true); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the submodule's filter ran in restricted mode")
	}
	if _, ok := readGit(root, false); !ok {
		t.Fatal("readGit: not a repository")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("setup: the filter does not run outside restricted mode")
	}
}
