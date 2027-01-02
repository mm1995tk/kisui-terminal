package workspace_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const testSHA = "9e11274aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func write(t *testing.T, p, s string) {
	t.Helper()
	mkdir(t, filepath.Dir(p))
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

type headResult struct{ branch, sha string }

// gitFileMax・packedRefsFileMax は、読む大きさの上限（cwd.go と同じ値）。
const (
	gitFileMax        = 8 << 10
	packedRefsFileMax = 64 << 20
)

// headSoon は、フォルダ root のブランチと HEAD のコミット。すぐに戻らなければテストを止める（戻らない読みは、メモリを使い続けることが
// あるため）。
func headSoon(t *testing.T, root string) headResult {
	t.Helper()
	done := make(chan headResult, 1)
	go func() {
		x := folderInfo(root)
		done <- headResult{x.Branch, x.Sha}
	}()
	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		panic("the branch of the folder is never known")
	}
}

// .git の中のどのファイルが普通のファイルでなくても、大きすぎても、ブランチはすぐに分かり、そのファイルは無いものとして扱う。
func TestGitHeadReadsOnlySmallRegularFiles(t *testing.T) {
	none := headResult{"", ""}
	noSHA := headResult{"main", ""}
	// worktree の形: root/.git（ファイル）→ gitdir、ref と packed-refs は common
	files := []struct {
		name string
		path func(root, gitdir, common string) string
		max  int64
		want headResult
	}{
		{".git", func(root, _, _ string) string { return filepath.Join(root, ".git") }, gitFileMax, none},
		{"HEAD", func(_, gitdir, _ string) string { return filepath.Join(gitdir, "HEAD") }, gitFileMax, none},
		{"commondir", func(_, gitdir, _ string) string { return filepath.Join(gitdir, "commondir") }, gitFileMax, noSHA},
		{"ref", func(_, _, common string) string { return filepath.Join(common, "refs", "heads", "main") }, gitFileMax, noSHA},
		{"packed-refs", func(_, _, common string) string { return filepath.Join(common, "packed-refs") }, packedRefsFileMax, noSHA},
	}
	fifo := func(t *testing.T, p string) {
		if err := syscall.Mkfifo(p, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	large := func(t *testing.T, p string, limit int64) {
		write(t, p, "")
		if err := os.Truncate(p, limit+1); err != nil {
			t.Fatal(err)
		}
	}
	link := func(t *testing.T, to, p string) {
		if err := os.Symlink(to, p); err != nil {
			t.Fatal(err)
		}
	}
	kinds := []struct {
		name string
		put  func(t *testing.T, p string, limit int64)
	}{
		{"device", func(t *testing.T, p string, _ int64) { link(t, "/dev/zero", p) }},
		{"FIFO", func(t *testing.T, p string, _ int64) { fifo(t, p) }},
		{"link to nothing", func(t *testing.T, p string, _ int64) { link(t, p+".to", p) }},
		{"link to a FIFO", func(t *testing.T, p string, _ int64) { fifo(t, p+".to"); link(t, p+".to", p) }},
		{"large", large},
		{"link to a large file", func(t *testing.T, p string, limit int64) { large(t, p+".to", limit); link(t, p+".to", p) }},
	}
	for _, f := range files {
		for _, k := range kinds {
			t.Run(f.name+"/"+k.name, func(t *testing.T) {
				root, gitdir, common := t.TempDir(), t.TempDir(), t.TempDir()
				write(t, filepath.Join(root, ".git"), "gitdir: "+gitdir+"\n")
				write(t, filepath.Join(gitdir, "HEAD"), "ref: refs/heads/main\n")
				write(t, filepath.Join(gitdir, "commondir"), common+"\n")
				if f.name != "packed-refs" {
					write(t, filepath.Join(common, "refs", "heads", "main"), testSHA+"\n")
				}
				p := f.path(root, gitdir, common)
				mkdir(t, filepath.Dir(p))
				if err := os.RemoveAll(p); err != nil {
					t.Fatal(err)
				}
				k.put(t, p, f.max)
				if got := headSoon(t, root); got != f.want {
					t.Errorf("head = %+v, want %+v", got, f.want)
				}
			})
		}
	}
}

// HEAD の ref が ref の名前の形でなければ、ファイルの名前として使わない。
func TestGitHeadIgnoresInvalidRef(t *testing.T) {
	for _, c := range []struct{ name, ref string }{
		{"parent", "../outside"},
		{"parent under refs", "refs/heads/../../../outside"},
		{"absolute", "/outside"},
		{"not under refs", "config"},
		{"control character", "refs/heads/a\x1bb"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, filepath.Join(root, "outside"), testSHA+"\n")
			write(t, filepath.Join(root, ".git", "config"), testSHA+"\n")
			mkdir(t, root, ".git", "refs", "heads")
			write(t, filepath.Join(root, ".git", "HEAD"), "ref: "+c.ref+"\n")
			if got := headSoon(t, root); got != (headResult{"", ""}) {
				t.Errorf("head = %+v, want nothing", got)
			}
		})
	}
}

// packed-refs は、変わるまで読み直さず、変われば読み直す。1 つのファイルから探す ref は 1 つとは限らない（worktree）。
func TestPackedRefFollowsTheFile(t *testing.T) {
	const other = "bbbbbbbcccccccccccccccccccccccccccccccc"
	root := t.TempDir()
	p := filepath.Join(root, ".git", "packed-refs")
	want := func(ref, sha string) {
		t.Helper()
		write(t, filepath.Join(root, ".git", "HEAD"), "ref: "+ref+"\n")
		if got := headSoon(t, root).sha; got != sha[:min(len(sha), 7)] {
			t.Errorf("the commit of %q = %q, want %q", ref, got, sha)
		}
	}
	write(t, p, testSHA+" refs/heads/a\n"+other+" refs/heads/b\n")
	want("refs/heads/a", testSHA)
	want("refs/heads/b", other)
	want("refs/heads/c", "")
	// git と同じように、別のファイルに書いてから置き換える
	write(t, p+".lock", other+" refs/heads/a\n"+testSHA+" refs/heads/c\n")
	if err := os.Rename(p+".lock", p); err != nil {
		t.Fatal(err)
	}
	want("refs/heads/a", other)
	want("refs/heads/b", "")
	want("refs/heads/c", testSHA)
	// 長すぎる行は、ref の行として読まない
	write(t, p, strings.Repeat("x", 1<<20)+"\n"+testSHA+" refs/heads/a\n")
	want("refs/heads/a", "")
}
