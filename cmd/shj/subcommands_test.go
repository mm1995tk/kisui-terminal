package main_test

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// editor is the control socket of an editor that answers reply to everything.
// asked gets the lines that were asked.
func editor(t *testing.T, path, reply string) (asked <-chan string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	lines := make(chan string, 10)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if l, err := bufio.NewReader(c).ReadString('\n'); err == nil { // else it only looked whether the editor is there
				lines <- strings.TrimSpace(l)
				fmt.Fprintln(c, reply)
			}
			c.Close()
		}
	}()
	return lines
}

// runtimeDir is a folder for XDG_RUNTIME_DIR, and the one of the sockets in it.
func runtimeDir(t *testing.T) (env, sockets string) {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "shj") // the path of a socket has to be short
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return "XDG_RUNTIME_DIR=" + dir, filepath.Join(dir, fmt.Sprintf("shijimi-%d", os.Getuid()))
}

// What each way to write a command asks the editor for. $PWD is the current folder.
func TestSubcommandsAsk(t *testing.T) {
	runtime, sockets := runtimeDir(t)
	socket := filepath.Join(sockets, "1.sock")
	asked := editor(t, socket, `{"ok":true,"message":"done"}`)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const tour = `[{"path": "a.go", "line": "35-37", "text": "the words"}, {"path": "/abs/b.go", "line": 12}]`
	const stops = `{"cmd":"tour","stops":[{"path":"$PWD/a.go","line":"35-37","text":"the words"},{"path":"/abs/b.go","line":"12"}]}`
	if err := os.WriteFile(filepath.Join(dir, "tour.json"), []byte(tour), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ args, want string }{
		{args: "diff", want: `{"cmd":"diff"}`},
		{args: "diff a.go", want: `{"cmd":"diff","path":"$PWD/a.go"}`},
		{args: "diff -- -a.go", want: `{"cmd":"diff","path":"$PWD/-a.go"}`},
		{args: "exec :grep -x foo", want: `{"cmd":"exec","line":":grep -x foo"}`},
		{args: "point a.go 4", want: `{"cmd":"point","path":"$PWD/a.go","line":"4"}`},
		{args: "point a.go 3-5 the -- words -x", want: `{"cmd":"point","path":"$PWD/a.go","line":"3-5","text":"the -- words -x"}`},
		{args: "tour tour.json", want: stops},
		{args: "tour -", want: stops},
		{args: "mark add a.go 37 check this", want: `{"cmd":"mark","op":"add","path":"$PWD/a.go","line":"37","text":"check this"}`},
		{args: "mark list", want: `{"cmd":"mark","op":"list"}`},
		{args: "mark clear", want: `{"cmd":"mark","op":"clear"}`},
		{args: "mark clear a.go", want: `{"cmd":"mark","op":"clear","path":"$PWD/a.go"}`},
	} {
		got := run(t, dir, []string{runtime, "SHIJIMI_SOCKET=" + socket}, tour, strings.Fields(c.args)...)
		if got != (said{code: 0, out: "done\n", err: ""}) {
			t.Errorf("shj %s: %+v", c.args, got)
			continue
		}
		if rq := <-asked; rq != strings.ReplaceAll(c.want, "$PWD", dir) {
			t.Errorf("shj %s asked for %s", c.args, rq)
		}
	}
}

// Arguments a command does not take give how it is written, and nothing is asked.
func TestSubcommandsUsage(t *testing.T) {
	runtime, _ := runtimeDir(t)
	for _, args := range []string{
		"diff a b", "diff -x", "exec", "point", "point a.go", "tour", "tour a b",
		"mark", "mark add a.go 37", "mark list x", "mark clear a b", "mark remove",
		"skill", "skill install a b", "skill remove",
	} {
		words := strings.Fields(args)
		got := run(t, t.TempDir(), []string{runtime}, "", words...)
		if got.code != 2 || got.out != "" || !strings.HasPrefix(got.err, "usage: shj "+words[0]) {
			t.Errorf("shj %s: %+v", args, got)
		}
	}
}

// What the editor refuses, and what cannot be asked, is an error.
func TestSubcommandsFail(t *testing.T) {
	runtime, sockets := runtimeDir(t)
	socket := filepath.Join(sockets, "1.sock")
	asked := editor(t, socket, `{"ok":false,"error":"outside"}`)
	env := []string{runtime, "SHIJIMI_SOCKET=" + socket}
	if got := run(t, t.TempDir(), env, "", "point", "a.go", "99"); got != (said{code: 1, out: "", err: "outside\n"}) {
		t.Errorf("refused: %+v", got)
	}
	<-asked
	for _, c := range []struct{ name, tour string }{{"no file", "none.json"}, {"not a tour", "-"}} {
		if got := run(t, t.TempDir(), env, `{"path": "a.go"}`, "tour", c.tour); got.code != 1 || got.err == "" || len(asked) > 0 {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

// Which editor the environment names.
func TestSubcommandsFindTheEditor(t *testing.T) {
	runtime, sockets := runtimeDir(t)
	at := map[string]<-chan string{}
	for _, name := range []string{"1.sock", "2.sock", "gui-w1/primary.sock", "herdr-h1/p1.sock", "herdr-h1/p2.sock"} {
		at[name] = editor(t, filepath.Join(sockets, name), `{"ok":true}`)
	}
	socket := "SHIJIMI_SOCKET=" + filepath.Join(sockets, "1.sock")
	for _, c := range []struct {
		env  []string
		want string // "" for none
	}{
		{env: []string{socket}, want: "1.sock"},
		{env: []string{socket, "HERDR_WORKSPACE_ID=h1", "HERDR_PANE_ID=p2"}, want: "1.sock"},
		{env: []string{socket, "SHIJIMI_GUI_WORKSPACE=w1"}, want: "gui-w1/primary.sock"},
		{env: []string{socket, "SHIJIMI_GUI_WORKSPACE=w2"}, want: "1.sock"}, // no editor there
		{env: []string{"HERDR_WORKSPACE_ID=h1", "HERDR_PANE_ID=p2"}, want: "herdr-h1/p2.sock"},
		{env: nil, want: ""}, // two run
	} {
		got := run(t, t.TempDir(), append([]string{runtime}, c.env...), "", "diff")
		if (got.code == 0) != (c.want != "") {
			t.Errorf("%q: %+v", c.env, got)
		}
		for name, asked := range at {
			if (len(asked) > 0) != (name == c.want) {
				t.Errorf("%q: %s was asked %d times", c.env, name, len(asked))
			}
			for len(asked) > 0 {
				<-asked
			}
		}
	}
}

func TestSkillInstall(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	for _, c := range []struct {
		args []string
		want string
	}{
		{args: nil, want: filepath.Join(home, ".claude", "skills", "shijimi", "SKILL.md")},
		{args: []string{filepath.Join(dir, "x")}, want: filepath.Join(dir, "x", "SKILL.md")},
	} {
		got := run(t, dir, []string{"HOME=" + home}, "", append([]string{"skill", "install"}, c.args...)...)
		if got.code != 0 || !strings.Contains(got.out, c.want) {
			t.Errorf("%q: %+v", c.args, got)
		}
		if b, err := os.ReadFile(c.want); err != nil || !strings.HasPrefix(string(b), "---\nname: shijimi\n") {
			t.Errorf("SKILL.md: %v %q", err, b)
		}
	}
}

func TestVersionAndHelp(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		out  string
		err  string
	}{
		{args: []string{"--version"}, code: 0, out: "shijimi v", err: ""},
		{args: []string{"-h"}, code: 0, out: "shj mark", err: ""},
		{args: []string{"--nope"}, code: 2, out: "", err: "--nope"},
	} {
		got := run(t, t.TempDir(), nil, "", c.args...)
		if got.code != c.code || !strings.Contains(got.out, c.out) || !strings.Contains(got.err, c.err) {
			t.Errorf("%q: %+v", c.args, got)
		}
	}
}
