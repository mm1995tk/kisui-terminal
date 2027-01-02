package cli_test

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creack/pty"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestOpen(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true}`)
	sh.CheckAsks(`{"cmd":"open","target":"$PWD/a.pdf"}`, "open", "a.pdf")
	sh.CheckAsks(`{"cmd":"open","target":"https://example.com/a"}`, "open", "https://example.com/a")
	sh.CheckAsks(`{"cmd":"open","target":"$PWD/a.png"}`, "open", "--pane", "a.png")
	sh.CheckAsks(`{"cmd":"open-app","name":"editor","target":"$PWD","env":["PATH=$DIR/bin"]}`, "open", "--app", "editor", ".")
	sh.CheckAsks(`{"cmd":"open-app","name":"editor","target":"$PWD/a.go","env":["PATH=$DIR/bin"]}`, "open", "a.go", "--text")
	clitest.CheckUsage(t, "open", dict.Current().OpenUsage(), nil, []string{""}, []string{"a", "b"})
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
	sh := clitest.InPane(t, `{"ok":true}`)
	f, err := os.Create(filepath.Join(sh.Cwd, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	cmd := sh.Command("open", "a.png")
	cmd.Stdout = slave
	if r := sh.Run(cmd); r.Code != 0 || r.Err != "" || sh.Requests() != nil {
		t.Errorf("%+v", r)
	}
	got := make([]byte, 4096)
	n, err := ptmx.Read(got)
	if err != nil || !strings.HasPrefix(string(got[:n]), "\x1b_Ga=T,f=100,") {
		t.Errorf("the terminal got %q %v", got[:n], err)
	}
	sh.CheckAsks(`{"cmd":"open","target":"$PWD/a.png"}`, "open", "a.png")
}
