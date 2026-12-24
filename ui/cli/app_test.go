package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// "kisui app" gives the app the standard streams. The output has only what the
// app writes to out, and its exit code at the end.
func TestRunApp(t *testing.T) {
	stdin, stdout, stderr, apps := os.Stdin, os.Stdout, os.Stderr, installed
	t.Cleanup(func() { os.Stdin, os.Stdout, os.Stderr, installed = stdin, stdout, stderr, apps })
	dir := t.TempDir()
	open := func(name, text string) *os.File {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(p, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	os.Stdin, os.Stdout, os.Stderr = open("in", "{}\n"), open("out", ""), open("err", "")
	installed = Apps{"cat": func(args []string, in io.Reader, out io.Writer) int {
		fmt.Println("a stray line")
		if b, err := io.ReadAll(os.Stdin); err != nil || len(b) > 0 {
			t.Errorf("os.Stdin has the messages: %q %v", b, err)
		}
		_, _ = io.Copy(out, in)
		return len(args)
	}}
	if code := runApp("cat", []string{"a", "b", "c"}); code != 3 {
		t.Errorf("exit code %d", code)
	}
	if got, want := read("out"), "{}\n"+server.AppExitLine(3); got != want {
		t.Errorf("stdout %q, want %q", got, want)
	}
	if got := read("err"); got != "a stray line\n" {
		t.Errorf("stderr %q", got)
	}
	if code := runApp("nope", nil); code != 1 || !strings.Contains(read("err"), dict.Current().AppUnknown("nope")) {
		t.Errorf("an unknown app: %d, stderr %q", code, read("err"))
	}
}

// The commands for the apps are not in the help.
func TestAppIsNotInHelp(t *testing.T) {
	var out strings.Builder
	usage(&out, commands, "kisui")
	if strings.Contains(out.String(), "kisui app") || strings.Contains(out.String()+dict.Current().OpenUsage(), "--app") {
		t.Errorf("the help shows the apps:\n%s", out.String())
	}
}
