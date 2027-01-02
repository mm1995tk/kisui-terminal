package cli_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creack/pty"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestOpen(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":true}`)
	sh.checkAsks(
		"open",
		asks{[]string{"a.pdf"}, `{"cmd":"open","target":"$PWD/a.pdf"}`},
		asks{[]string{"https://example.com/a"}, `{"cmd":"open","target":"https://example.com/a"}`},
		asks{[]string{"--pane", "a.png"}, `{"cmd":"open","target":"$PWD/a.png"}`},
		asks{[]string{"--app", "editor", "."}, `{"cmd":"open-app","name":"editor","target":"$PWD","env":["PATH=$DIR/bin"]}`},
		asks{[]string{"a.go", "--text"}, `{"cmd":"open-app","name":"editor","target":"$PWD/a.go","env":["PATH=$DIR/bin"]}`},
	)
	checkUsage(t, "open", dict.Current().OpenUsage(), nil, []string{""}, []string{"a", "b"})
}

// An image is shown in the terminal the command writes to, and asks for a pane
// only with --pane, or where there is no terminal.
func TestOpenImageInTheTerminal(t *testing.T) {
	t.Parallel()
	ptmx, slave, err := pty.Open()
	if err != nil {
		t.Skip("no pty:", err)
	}
	t.Cleanup(func() { ptmx.Close(); slave.Close() })
	sh := inPane(t, `{"ok":true}`)
	f, err := os.Create(filepath.Join(sh.cwd, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	cmd := sh.command("open", "a.png")
	cmd.Stdout = slave
	if r := sh.run(cmd); r.code != 0 || r.err != "" || sh.requests() != nil {
		t.Errorf("%+v", r)
	}
	got := make([]byte, 4096)
	n, err := ptmx.Read(got)
	if err != nil || !strings.HasPrefix(string(got[:n]), "\x1b_Ga=T,f=100,") {
		t.Errorf("the terminal got %q %v", got[:n], err)
	}
	sh.checkAsks("open", asks{[]string{"a.png"}, `{"cmd":"open","target":"$PWD/a.png"}`})
}
