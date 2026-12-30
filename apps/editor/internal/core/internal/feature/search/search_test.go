package search

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

func TestSplitReplaceArgs(t *testing.T) {
	for _, c := range []struct {
		in, q, r string
		ok       bool
	}{
		{in: "foo => bar", q: "foo", r: "bar", ok: true},
		{in: "-x *.lock foo bar => baz qux", q: "-x *.lock foo bar", r: "baz qux", ok: true},
		{in: "foo =>", q: "foo", r: "", ok: true},
		{in: "foo", q: "foo", r: "", ok: false},
	} {
		q, r, ok := splitReplaceArgs(c.in)
		if q != c.q || r != c.r || ok != c.ok {
			t.Errorf("splitReplaceArgs(%q) = %q, %q, %v", c.in, q, r, ok)
		}
	}
}

func TestGlobMatcher(t *testing.T) {
	m := globMatcher([]string{"*.go", "dist/**", "vendor"})
	for p, want := range map[string]bool{
		"a.go": true, "x/y/a.go": true, "README.md": false,
		"dist/a/b.txt": true, "vendor/x/y.txt": true, "src/vendor/z": true, "src/a.txt": false,
	} {
		if got := m(p); got != want {
			t.Errorf("match(%q) = %v, want %v", p, got, want)
		}
	}
	if globMatcher(nil)("a.go") {
		t.Error("empty matcher must not match")
	}
}

func mustPlan(t *testing.T, o Opts, line string) *Hit {
	t.Helper()
	re, err := o.cond().Compile()
	if err != nil {
		t.Fatal(err)
	}
	h, ok := planHit(re, o, line)
	if !ok {
		t.Fatalf("%q must match %+v", line, o)
	}
	return h
}

func noMatch(t *testing.T, o Opts, line string) {
	t.Helper()
	re, err := o.cond().Compile()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := planHit(re, o, line); ok {
		t.Fatalf("%q must not match %+v", line, o)
	}
}

func TestPlanHitAndApply(t *testing.T) {
	h := mustPlan(t, Opts{
		Query:    "foo",
		Repl:     "X",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, "あ Foo foo.bar")
	if h.New != "あ X X.bar" || len(h.Spans) != 2 {
		t.Fatalf("plan = %+v", h)
	}
	noMatch(t, Opts{
		Query:    "Foo",
		CaseSens: true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, "foo")
	noMatch(t, Opts{
		Query:    "a.c",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, "abc")

	b := buffer.New()
	b.Insert("あ Foo foo.bar")
	b.Dirty = false
	edits, n, stale := HitEdits([]*Hit{h}, b.Lines)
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
	noMatch(t, Opts{
		Query:    "foo",
		Word:     true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Regex:    false,
		KeepCase: false,
	}, "foobar")
	mustPlan(t, Opts{
		Query:    "検索",
		Word:     true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Regex:    false,
		KeepCase: false,
	}, "全文 検索 窓")
	noMatch(t, Opts{
		Query:    "検索",
		Word:     true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Regex:    false,
		KeepCase: false,
	}, "全文検索")
	noMatch(t, Opts{
		Query:    "cafe",
		Word:     true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Regex:    false,
		KeepCase: false,
	}, "cafeé")
	mustPlan(t, Opts{
		Query:    "foo",
		Word:     true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Regex:    false,
		KeepCase: false,
	}, "a foo b")

	h := mustPlan(t, Opts{
		Query:    `(\w+)@(\w+)`,
		Repl:     "$2:$1",
		Regex:    true,
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		KeepCase: false,
	}, "x a@b y")
	if h.New != "x b:a y" {
		t.Fatalf("capture = %q", h.New)
	}
	// `$1` is literal when the regex toggle is off
	h = mustPlan(t, Opts{
		Query:    "a",
		Repl:     "$1",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, "a")
	if h.New != "$1" {
		t.Fatalf("literal = %q", h.New)
	}

	h = mustPlan(t, Opts{
		Query:    "hello",
		Repl:     "world",
		KeepCase: true,
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
	}, "hello Hello HELLO hElLo")
	if h.New != "world World WORLD world" {
		t.Fatalf("keep case = %q", h.New)
	}

	if _, err := (Opts{
		Query:    "(",
		Regex:    true,
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		KeepCase: false,
	}).cond().Compile(); err == nil {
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
	cancel := func() bool { return false }

	res := Project(dir, Opts{
		Query:    "test",
		Exclude:  []string{"gen/**", "*.lock"},
		Repl:     "",
		Include:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, cancel)
	if res.Err != nil || res.Files != 2 || len(res.Hits) != 2 {
		t.Fatalf("res = %+v", res)
	}
	res = Project(dir, Opts{
		Query:    "test",
		Include:  []string{"*.go"},
		Repl:     "",
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, cancel)
	if res.Files != 3 {
		t.Fatalf("include files = %d", res.Files)
	}
	// unsaved buffer content wins over the disk
	open := map[string][]string{filepath.Join(dir, "b.go"): {"nothing here"}}
	res = Project(dir, Opts{
		Query:    "TestB",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, open, cancel)
	if len(res.Hits) != 0 {
		t.Fatalf("hits = %+v", res.Hits)
	}
	res = Project(dir, Opts{
		Query:    "(",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, cancel)
	if len(res.Hits) == 0 {
		t.Fatal("literal parenthesis must match")
	}
	if res := Project(dir, Opts{
		Query:    "(",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, func() bool { return true }); len(res.Hits) != 0 {
		t.Fatal("cancelled search must stop")
	}
}

func TestPreserveCase(t *testing.T) {
	for _, c := range []struct{ matched, repl, want string }{
		{matched: "foo", repl: "bar", want: "bar"},
		{matched: "FOO", repl: "bar", want: "BAR"},
		{matched: "Foo", repl: "bar", want: "Bar"},
		{matched: "fOo", repl: "bar", want: "bar"},
		{matched: "A", repl: "bar", want: "Bar"},
		{matched: "123", repl: "bar", want: "bar"},
	} {
		if got := preserveCase(c.matched, c.repl); got != c.want {
			t.Errorf("preserveCase(%q, %q) = %q, want %q", c.matched, c.repl, got, c.want)
		}
	}
}

// Only regular files are read: a device or a FIFO, also behind a symlink, is
// refused instead of read without end or waited on.
func TestReadOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	zero := filepath.Join(dir, "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if _, ok := readTextLines(zero); ok {
		t.Error("/dev/zero behind a symlink was read")
	}
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err == nil {
		// with no writer, opening it would wait for ever
		done := make(chan bool)
		go func() {
			_, ok := readTextLines(fifo)
			done <- ok
		}()
		select {
		case ok := <-done:
			if ok {
				t.Error("a FIFO was read")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("reading a FIFO waited for a writer")
		}
	}
	text := filepath.Join(dir, "a.txt")
	os.WriteFile(text, []byte("hello\n"), 0o644)
	if lines, ok := readTextLines(text); !ok || lines[0] != "hello" {
		t.Errorf("a regular file: %q, %v", lines, ok)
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
	res := Project(root, Opts{
		Query:    "needle",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, func() bool { return false })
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
	res := Project(root, Opts{
		Query:    "needle",
		Repl:     "",
		Include:  nil,
		Exclude:  nil,
		CaseSens: false,
		Word:     false,
		Regex:    false,
		KeepCase: false,
	}, nil, func() bool { return false })
	var got []string
	for _, h := range res.Hits {
		got = append(got, h.Path)
	}
	if len(got) != 1 || filepath.Base(got[0]) != "in.txt" {
		t.Fatalf("hits = %v", got)
	}
}

// A name inside the folder that starts with two dots is inside.
func TestInRootTwoDots(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "p")
	for p, want := range map[string]bool{
		"/p/..notes.txt": true,
		"/p/a/..b":       true,
		"/p":             true,
		"/q":             false,
		"/p/../q":        false,
		"/":              false,
	} {
		if got := inRoot(root, filepath.FromSlash(p)); got != want {
			t.Errorf("inRoot(%s) = %v, want %v", p, got, want)
		}
	}
}

func TestGitGlobs(t *testing.T) {
	for in, want := range map[string][]string{
		"*.lock":   {"**/*.lock", "**/*.lock/**"},
		"dist/**":  {"dist/**"},
		"/a/b":     {"a/b", "a/b/**"},
		"internal": {"**/internal", "**/internal/**"},
	} {
		if got := GitGlobs(in); !reflect.DeepEqual(got, want) {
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
	if files := ProjectFiles(root); len(files) != 1 || files[0] != "a.txt" {
		t.Fatalf("files = %v", files)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a command in the repository's config ran")
	}
}

func TestPlanHitInALongLineIsQuick(t *testing.T) {
	const n = 300_000
	o := Opts{Query: ".", Repl: "", Include: nil, Exclude: nil, CaseSens: false, Word: false, Regex: true, KeepCase: false}
	start := time.Now()
	h := mustPlan(t, o, strings.Repeat("あb", n/2))
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if last := [2]int{n - 1, n}; len(h.Spans) != n || h.Spans[n-1] != last {
		t.Errorf("%d matches, the last %v", len(h.Spans), h.Spans[len(h.Spans)-1])
	}
}
