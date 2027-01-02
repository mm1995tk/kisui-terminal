package search_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// never is the search that nothing newer stops.
func never() bool { return false }

// found is what o finds in files (path to content) that are open and not on the disk.
func found(t *testing.T, o search.Opts, files map[string]string) search.Result {
	t.Helper()
	root, open := t.TempDir(), map[string][]string{}
	for name, text := range files {
		open[filepath.Join(root, name)] = strings.Split(text, "\n")
	}
	res := search.Project(root, o, open, never)
	for _, h := range res.Hits {
		h.Path, _ = filepath.Rel(root, h.Path)
	}
	return res
}

func TestGlobs(t *testing.T) {
	files := map[string]bool{ // whether the globs match each
		"a.go": true, "x/y/a.go": true, "README.md": false,
		"dist/a/b.txt": true, "vendor/x/y.txt": true, "src/vendor/z": true, "src/a.txt": false,
	}
	globs := []string{"*.go", "dist/**", "vendor"}
	with := func(include, exclude []string) map[string]bool {
		t.Helper()
		texts := map[string]string{}
		for name := range files {
			texts[name] = "needle"
		}
		got := map[string]bool{}
		for _, h := range found(t, search.Opts{Query: "needle", Repl: "", Include: include, Exclude: exclude, CaseSens: false, Word: false, Regex: false, KeepCase: false}, texts).Hits {
			got[h.Path] = true
		}
		return got
	}
	included, excluded, all := with(globs, nil), with(nil, globs), with(nil, nil)
	for name, match := range files {
		if included[name] != match || excluded[name] == match || !all[name] {
			t.Errorf("%s: found %v when included, %v when excluded, %v with no globs", name, included[name], excluded[name], all[name])
		}
	}
}

func mustPlan(t *testing.T, o search.Opts, line string) *search.Hit {
	t.Helper()
	res := found(t, o, map[string]string{"a.txt": line})
	if res.Err != nil || len(res.Hits) != 1 {
		t.Fatalf("%q must match %+v: %+v", line, o, res)
	}
	return res.Hits[0]
}

func noMatch(t *testing.T, o search.Opts, line string) {
	t.Helper()
	if res := found(t, o, map[string]string{"a.txt": line}); res.Err != nil || len(res.Hits) != 0 {
		t.Fatalf("%q must not match %+v: %+v", line, o, res)
	}
}

func TestPlanHitAndApply(t *testing.T) {
	h := mustPlan(t, search.Opts{Query: "foo", Repl: "X", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, "あ Foo foo.bar")
	if h.New != "あ X X.bar" || len(h.Spans) != 2 {
		t.Fatalf("plan = %+v", h)
	}
	noMatch(t, search.Opts{Query: "Foo", Repl: "", Include: nil, Exclude: nil, CaseSens: true, Word: false, Regex: false, KeepCase: false}, "foo")
	noMatch(t, search.Opts{Query: "a.c", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, "abc")

	b := buffer.New()
	b.Insert("あ Foo foo.bar")
	b.Dirty = false
	edits, n, stale := search.HitEdits([]*search.Hit{h}, b.Lines)
	if n != 1 || stale != 0 {
		t.Fatalf("n=%d stale=%d", n, stale)
	}
	b.ApplyEdits(edits)
	if got := b.Text(); got != h.New || !b.Dirty {
		t.Fatalf("text = %q dirty=%v", got, b.Dirty)
	}
	b.Undo()
	if got := b.Text(); got != "あ Foo foo.bar" {
		t.Fatalf("after undo = %q", got)
	}
}

func TestSearchWordRegexKeepCase(t *testing.T) {
	noMatch(t, search.Opts{Query: "foo", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: true, Regex: false, KeepCase: false}, "foobar")
	mustPlan(t, search.Opts{Query: "検索", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: true, Regex: false, KeepCase: false}, "全文 検索 窓")
	noMatch(t, search.Opts{Query: "検索", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: true, Regex: false, KeepCase: false}, "全文検索")
	noMatch(t, search.Opts{Query: "cafe", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: true, Regex: false, KeepCase: false}, "cafeé")
	mustPlan(t, search.Opts{Query: "foo", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: true, Regex: false, KeepCase: false}, "a foo b")

	h := mustPlan(t, search.Opts{Query: `(\w+)@(\w+)`, Repl: "$2:$1", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: true, KeepCase: false}, "x a@b y")
	if h.New != "x b:a y" {
		t.Fatalf("capture = %q", h.New)
	}
	// `$1` is literal when the regex toggle is off
	h = mustPlan(t, search.Opts{Query: "a", Repl: "$1", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, "a")
	if h.New != "$1" {
		t.Fatalf("literal = %q", h.New)
	}

	h = mustPlan(t, search.Opts{Query: "hello", Repl: "world", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: true}, "hello Hello HELLO hElLo")
	if h.New != "world World WORLD world" {
		t.Fatalf("keep case = %q", h.New)
	}

	if res := found(t, search.Opts{Query: "(", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: true, KeepCase: false}, map[string]string{"a.txt": "("}); res.Err == nil {
		t.Fatal("invalid regex must fail")
	}
}

func TestRunSearch(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	write("a.go", "package a\nfunc TestA() {}\n")
	write("b.go", "func TestB() {}\n")
	write("gen/c.go", "func TestC() {}\n")
	write("d.lock", "TestD\n")
	write("bin.dat", "Test\x00\x01")

	res := search.Project(dir, search.Opts{Query: "test", Repl: "", Include: nil, Exclude: []string{"gen/**", "*.lock"}, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	if res.Err != nil || res.Files != 2 || len(res.Hits) != 2 {
		t.Fatalf("res = %+v", res)
	}
	res = search.Project(dir, search.Opts{Query: "test", Repl: "", Include: []string{"*.go"}, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	if res.Files != 3 {
		t.Fatalf("include files = %d", res.Files)
	}
	// unsaved buffer content wins over the disk
	open := map[string][]string{filepath.Join(dir, "b.go"): {"nothing here"}}
	res = search.Project(dir, search.Opts{Query: "TestB", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, open, never)
	if len(res.Hits) != 0 {
		t.Fatalf("hits = %+v", res.Hits)
	}
	res = search.Project(dir, search.Opts{Query: "(", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	if len(res.Hits) == 0 {
		t.Fatal("literal parenthesis must match")
	}
	if res := search.Project(dir, search.Opts{Query: "(", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, func() bool { return true }); len(res.Hits) != 0 {
		t.Fatal("cancelled search must stop")
	}
}

func TestReplacementKeepsTheCase(t *testing.T) {
	for _, c := range []struct{ matched, repl, want string }{
		{matched: "foo", repl: "bar", want: "bar"},
		{matched: "FOO", repl: "bar", want: "BAR"},
		{matched: "Foo", repl: "bar", want: "Bar"},
		{matched: "fOo", repl: "bar", want: "bar"},
		{matched: "A", repl: "bar", want: "Bar"},
		{matched: "123", repl: "bar", want: "bar"},
	} {
		o := search.Opts{Query: c.matched, Repl: c.repl, Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: true}
		if got := mustPlan(t, o, c.matched).New; got != c.want {
			t.Errorf("%q replaced with %q is %q, want %q", c.matched, c.repl, got, c.want)
		}
	}
}

// Only regular files are read: a device or a FIFO, also behind a symlink, is
// passed over instead of read without end or waited on.
func TestReadOnlyRegularFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink("/dev/zero", filepath.Join(root, "zero")); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(root, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		if err := os.Symlink(fifo, filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	done := make(chan search.Result, 1)
	go func() {
		done <- search.Project(root, search.Opts{Query: "hello", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	}()
	select {
	case res := <-done:
		if len(res.Hits) != 1 || res.Hits[0].Line != "hello" {
			t.Errorf("found %+v", res)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a file that never ends, or that nobody writes to, is read") // with no writer, opening a FIFO would wait for ever
	}
}

// A symlink that points out of the folder is neither searched nor replaced.
func TestSearchSkipsSymlinksOutOfTheFolder(t *testing.T) {
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("needle\n"), 0o644)
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "in.txt"), []byte("needle\n"), 0o644)
	os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "out.txt"))
	os.Symlink(filepath.Join(root, "in.txt"), filepath.Join(root, "alias.txt"))
	res := search.Project(root, search.Opts{Query: "needle", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	var got []string
	for _, h := range res.Hits {
		got = append(got, filepath.Base(h.Path))
	}
	joined := strings.Join(got, ",")
	if strings.Contains(joined, "out.txt") || !strings.Contains(joined, "in.txt") || !strings.Contains(joined, "alias.txt") {
		t.Fatalf("hits = %v", got)
	}
}

// A folder that git lists from its index but that is a symlink out of the
// folder in the working tree is not searched.
func TestSearchSkipsFoldersLinkedOutOfTheFolder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "x.txt"), []byte("needle\n"), 0o644)
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "d"), 0o755)
	os.WriteFile(filepath.Join(root, "d", "x.txt"), []byte("other\n"), 0o644)
	os.WriteFile(filepath.Join(root, "in.txt"), []byte("needle\n"), 0o644)
	for _, args := range [][]string{{"init", "-q"}, {"add", "d/x.txt", "in.txt"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	os.RemoveAll(filepath.Join(root, "d"))
	if err := os.Symlink(outside, filepath.Join(root, "d")); err != nil {
		t.Fatal(err)
	}
	res := search.Project(root, search.Opts{Query: "needle", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, nil, never)
	var got []string
	for _, h := range res.Hits {
		got = append(got, h.Path)
	}
	if len(got) != 1 || filepath.Base(got[0]) != "in.txt" {
		t.Fatalf("hits = %v", got)
	}
}

// A name inside the folder that starts with two dots is inside; what is open from
// elsewhere is not searched.
func TestSearchStaysInTheFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "p")
	for _, name := range []string{"..notes.txt", "a/..b"} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("needle\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	open := map[string][]string{}
	for _, p := range []string{filepath.Join(root, "..unsaved"), filepath.Join(root, "a", "unsaved"), filepath.Join(filepath.Dir(root), "q"), "/q"} {
		open[p] = []string{"needle"}
	}
	res := search.Project(root, search.Opts{Query: "needle", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: false, KeepCase: false}, open, never)
	var got []string
	for _, h := range res.Hits {
		got = append(got, h.Path)
	}
	slices.Sort(got)
	if want := []string{filepath.Join(root, "..notes.txt"), filepath.Join(root, "..unsaved"), filepath.Join(root, "a", "..b"), filepath.Join(root, "a", "unsaved")}; !slices.Equal(got, want) {
		t.Errorf("searched %v, want %v", got, want)
	}
}

func TestGitGlobs(t *testing.T) {
	for in, want := range map[string][]string{
		"*.lock":   {"**/*.lock", "**/*.lock/**"},
		"dist/**":  {"dist/**"},
		"/a/b":     {"a/b", "a/b/**"},
		"internal": {"**/internal", "**/internal/**"},
	} {
		if got := search.GitGlobs(in); !reflect.DeepEqual(got, want) {
			t.Errorf("GitGlobs(%q) = %v, want %v", in, got, want)
		}
	}
}

// The git the editor runs does not run a command named in the repository's
// config (core.fsmonitor), whether through extcmd.Run or ProjectFiles.
func TestGitDoesNotRunRepositoryCommands(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	for _, a := range [][]string{
		{"init", "-q"},
		{"config", "user.email", "t@example.com"},
		{"config", "user.name", "t"},
		{"config", "core.fsmonitor", "touch " + marker + "; true"},
	} {
		cmd := exec.Command("git", a...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := extcmd.Run(root, nil, "git", "status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	if files := search.ProjectFiles(root); len(files) != 1 || files[0] != "a.txt" {
		t.Fatalf("files = %v", files)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
}

func TestPlanHitInALongLineIsQuick(t *testing.T) {
	const n = 300_000
	o := search.Opts{Query: ".", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: true, KeepCase: false}
	start := time.Now()
	h := mustPlan(t, o, strings.Repeat("あb", n/2))
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if last := [2]int{n - 1, n}; len(h.Spans) != n || h.Spans[n-1] != last {
		t.Errorf("%d matches, the last %v", len(h.Spans), h.Spans[len(h.Spans)-1])
	}
}
