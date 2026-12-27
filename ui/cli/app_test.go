package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
	"github.com/mm1995tk/kisui-terminal/core/server"
	"github.com/mm1995tk/kisui-terminal/dict"
	"github.com/mm1995tk/kisui-terminal/ui/cli/subcommand"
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
	installed = Apps{"noprogram": {Run: nil, Backend: nil, Terminal: nil, Commands: nil}, "cat": {Backend: nil, Terminal: nil, Commands: nil, Run: func(args []string, left []byte, in io.Reader, out io.Writer) int {
		fmt.Println("a stray line")
		if b, err := io.ReadAll(os.Stdin); err != nil || len(b) > 0 {
			t.Errorf("os.Stdin has the messages: %q %v", b, err)
		}
		_, _ = out.Write(left)
		_, _ = io.Copy(out, in)
		return len(args)
	}}}
	if code := runApp([]string{"cat", "a", "b", "c"}); code != 3 {
		t.Errorf("exit code %d", code)
	}
	if got, want := read("out"), "{}\n"+server.AppExitLine(3); got != want {
		t.Errorf("stdout %q, want %q", got, want)
	}
	if got := read("err"); got != "a stray line\n" {
		t.Errorf("stderr %q", got)
	}
	if code := runApp([]string{"noprogram"}); code != 1 {
		t.Errorf("an app without a program: %d", code)
	}
	// one that takes the place of another gets what that one left before the messages
	installed["again"] = App{Backend: nil, Terminal: nil, Commands: nil, Run: func(args []string, left []byte, in io.Reader, out io.Writer) int {
		rest, _ := io.ReadAll(in)
		fmt.Fprintf(out, "%q then %q, %q\n", left, rest, args)
		return 0
	}}
	os.Stdin, os.Stdout = open("in", "{\"was\":1}\n{}\n"), open("out", "")
	if code := runApp([]string{server.AppResumeFlag, "again", "a"}); code != 0 {
		t.Errorf("exit code %d", code)
	}
	if got, want := read("out"), `"{\"was\":1}\n" then "{}\n", ["a"]`+"\n"+server.AppExitLine(0); got != want {
		t.Errorf("an app that takes the place of another wrote %q, want %q", got, want)
	}
	if code := runApp([]string{"nope"}); code != 1 || !strings.Contains(read("err"), dict.Current().AppUnknown("nope")) {
		t.Errorf("an unknown app: %d, stderr %q", code, read("err"))
	}
}

// What an App has reaches kisui: its commands are in the help after those of
// kisui on the tabs, and only the ones with a program or a backend are listed.
func TestAppsParts(t *testing.T) {
	run := func([]string, []byte, io.Reader, io.Writer) int { return 0 }
	apps := Apps{
		"b": {Run: run, Backend: nil, Terminal: nil, Commands: nil},
		"a": {Run: nil, Backend: &apphost.Spec{Name: "a", Capabilities: nil, Files: nil, New: nil}, Terminal: nil, Commands: []subcommand.Command{
			{Name: "mine", Args: "", Help: dict.Dict.HelpServe, Run: func([]string) int { return 7 }, Sub: nil},
		}},
	}
	if got := apps.programs(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("programs: %v", got)
	}
	if got := apps.backends(); len(got) != 1 || got[0].Name != "a" {
		t.Errorf("backends: %v", got)
	}
	all := withApps(apps)
	at := slices.IndexFunc(all, func(c subcommand.Command) bool { return c.Name == "mine" })
	if len(all) != len(commands)+1 || at < 0 || all[at+1].Name != afterApps {
		t.Errorf("the command of an app is not before %q", afterApps)
	}
	if code := dispatch(all, "kisui", []string{"mine"}, io.Discard, io.Discard); code != 7 {
		t.Errorf("exit code %d", code)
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
