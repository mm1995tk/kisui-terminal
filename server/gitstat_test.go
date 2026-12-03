package server

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/internal/ctl"
)

// kisui は git を動かさない。git の印は shj が知らせる git status から作る（フォルダの設定のコマンドを、shj の信頼の
// 確かめの外で動かさないため）。
func TestServerRunsNoGit(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	runsGit := regexp.MustCompile(`exec\.Command(Context)?\([^)]*"git"`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if runsGit.Match(b) {
			t.Errorf("%s runs git", f)
		}
	}
}

// shj が知らせた git status（絶対パス）を、ワークスペースのルートからの印にする。ルートの外は捨てる。
func TestGitFromShj(t *testing.T) {
	root := t.TempDir()
	// shj がいない（知らせていない）ときは、印の無い状態（あとで届いた印を差として送れるように）
	if g, ok := gitFromShj(root, nil); !ok || len(g.marks) != 0 || len(g.ignored) != 0 {
		t.Fatalf("without a shj: %+v", g)
	}
	g, ok := gitFromShj(root, &ctl.PrimaryGit{
		Status: map[string]string{
			filepath.Join(root, "a.txt"):        " M",
			filepath.Join(root, "dir", "b.txt"): "??",
			filepath.Join(root, "c.txt"):        "UU",
			filepath.Join(root, "d.txt"):        "R ",
			filepath.Dir(root) + "/out.txt":     " M",
			"rel.txt":                           " M",
			filepath.Join(root, "bad.txt"):      "M",
		},
		Ignored: []string{filepath.Join(root, "build"), filepath.Join(filepath.Dir(root), "x")},
	})
	if !ok {
		t.Fatal("no marks")
	}
	want := map[string]string{"a.txt": "M", "dir/b.txt": "?", "c.txt": "U", "d.txt": "R"}
	if !maps.Equal(g.marks, want) {
		t.Errorf("marks: %v", g.marks)
	}
	if !g.dirs["dir"] || len(g.dirs) != 1 {
		t.Errorf("dirs: %v", g.dirs)
	}
	if !g.isIgnored("build/x.o") || len(g.ignored) != 1 {
		t.Errorf("ignored: %v", g.ignored)
	}
}

// shj のパスがシンボリックリンクを通る書き方でも、ルートの中なら印にする。
func TestGitFromShjThroughSymlink(t *testing.T) {
	real := normalizePath(t.TempDir())
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	os.Mkdir(filepath.Join(real, "dir"), 0o755)
	g, _ := gitFromShj(real, &ctl.PrimaryGit{Status: map[string]string{
		filepath.Join(link, "a.txt"):         " M",
		filepath.Join(link, "dir", "b.txt"):  "??",
		filepath.Join(link, "gone", "c.txt"): " D", // 消したフォルダの中
	}})
	if g.marks["a.txt"] != "M" || g.marks["dir/b.txt"] != "?" || g.marks["gone/c.txt"] != "D" {
		t.Errorf("marks: %v", g.marks)
	}
}
