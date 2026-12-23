package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/ctl"
)

// kisui は git を動かさない。git の印は shj が知らせる git status から作る（フォルダの設定のコマンドを、shj の信頼の
// 確かめの外で動かさないため）。リポジトリの Go のファイル（テストを除く）で、exec.Command / exec.CommandContext に
// コマンドの名前として "git"（か、…/git）を渡しているところが無いことを確かめる。
func TestServerRunsNoGit(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "target" || (strings.HasPrefix(n, ".") && n != "..") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "Command" && sel.Sel.Name != "CommandContext") {
				return true
			}
			if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "exec" {
				return true
			}
			i := 0
			if sel.Sel.Name == "CommandContext" {
				i = 1
			}
			if i < len(call.Args) {
				if lit, ok := call.Args[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if name, err := strconv.Unquote(lit.Value); err == nil && (name == "git" || strings.HasSuffix(name, "/git")) {
						t.Errorf("%s runs git", fset.Position(call.Pos()))
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// shj が知らせた git status（絶対パス）を、ワークスペースのルートからの印にする。ルートの外は捨てる。
func TestGitFromShj(t *testing.T) {
	root := t.TempDir()
	// shj がいない（知らせていない）ときは、印の無い状態（あとで届いた印を差として送れるように）
	if g := gitFromShj(root, nil); len(g.marks) != 0 || len(g.ignored) != 0 {
		t.Fatalf("without a shj: %+v", g)
	}
	g := gitFromShj(root, &ctl.PrimaryGit{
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
	g := gitFromShj(real, &ctl.PrimaryGit{Status: map[string]string{
		filepath.Join(link, "a.txt"):         " M",
		filepath.Join(link, "dir", "b.txt"):  "??",
		filepath.Join(link, "gone", "c.txt"): " D", // 消したフォルダの中
	}, Ignored: nil})
	if g.marks["a.txt"] != "M" || g.marks["dir/b.txt"] != "?" || g.marks["gone/c.txt"] != "D" {
		t.Errorf("marks: %v", g.marks)
	}
}

// ワークスペースのフォルダそのもの、またはその親が無視されているときは、中が全部無視になる。
func TestGitFromShjIgnoredRoot(t *testing.T) {
	parent := normalizePath(t.TempDir())
	root := filepath.Join(parent, "build", "out")
	os.MkdirAll(root, 0o755)
	for _, ig := range []string{filepath.Join(parent, "build"), root} {
		g := gitFromShj(root, &ctl.PrimaryGit{Ignored: []string{ig}, Status: nil})
		if !g.isIgnored("a.txt") || !g.isIgnored("dir/b.txt") {
			t.Errorf("%s ignored: %v", ig, g.ignored)
		}
	}
	if g := gitFromShj(root, &ctl.PrimaryGit{Ignored: []string{filepath.Join(parent, "bu")}, Status: nil}); g.isIgnored("a.txt") {
		t.Errorf("a folder whose name begins the same: %v", g.ignored)
	}
}
