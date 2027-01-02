package cli_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// Claude Code の呼び方（#717 で確かめたもの）が通る。
func TestArecord(t *testing.T) {
	t.Parallel()
	const sound = "the sound"
	sh := clitest.InPane(t, `{"ok":true}`+"\n"+sound)
	if r := sh.Kisui("arecord", "--version"); r.Code != 0 || !strings.HasPrefix(r.Out, "arecord: version 1.") || sh.Requests() != nil {
		t.Errorf("--version: %+v", r)
	}
	// with /dev/null, it only asks whether a window is there
	sh.CheckAsks(`{"cmd":"mic","probe":true}`, "arecord", "-f", "S16_LE", "-r", "16000", "-c", "1", "-t", "raw", "/dev/null")

	cmd := sh.Command(strings.Fields("arecord -f S16_LE -r 16000 -c 1 -t raw -q -")...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// it is there while it is recorded, and the recording goes on until it is stopped
	got := make([]byte, len(sound))
	if _, err := io.ReadFull(out, got); err != nil || string(got) != sound {
		t.Errorf("the sound: %q %v", got, err)
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Errorf("stopped: %v", err)
	}
	if got := sh.Requests(); len(got) != 1 || !strings.Contains(got[0], `"cmd":"mic"`) || strings.Contains(got[0], "probe") {
		t.Errorf("recording asked for %q", got)
	}
}

// -d ends the recording by itself. The options are read in every way arecord
// takes them, and the sound may go to a file.
func TestArecordDuration(t *testing.T) {
	t.Parallel()
	const sound = "the sound"
	sh := clitest.InPane(t, `{"ok":true}`+"\n"+sound)
	start := time.Now()
	if r := sh.Kisui("arecord", "--format=S16_LE", "--rate", "16000", "-c1", "-d", "1", "-D", "default", "out.raw"); r != (clitest.Result{Code: 0, Out: "", Err: ""}) {
		t.Errorf("%+v", r)
	}
	if d := time.Since(start); d < time.Second {
		t.Errorf("recorded for %v", d)
	}
	if b, err := os.ReadFile(filepath.Join(sh.Cwd, "out.raw")); err != nil || string(b) != sound {
		t.Errorf("the file: %q %v", b, err)
	}
}

func TestArecordRefuses(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true}`)
	format := dict.Current().ArecordFormat()
	good := []string{"-f", "S16_LE", "-r", "16000"}
	for _, c := range []struct {
		args []string
		why  string
	}{
		{nil, format}, // the format of arecord without options is another one
		{[]string{"-f", "S16_LE"}, format},
		{append(good, "-c", "2"), format},
		{append(good, "-t", "wav"), format},
		{[]string{"-f"}, "-f needs a value"},
		{[]string{"-r", "x"}, `"x"`},
		{append(good, "--vumeter=mono"), "--vumeter=mono"},
	} {
		if r := sh.Kisui(append([]string{"arecord"}, c.args...)...); r.Code != 1 || r.Out != "" || !strings.HasPrefix(r.Err, "arecord: ") || !strings.Contains(r.Err, c.why) {
			t.Errorf("arecord %q: %+v, want %q", c.args, r, c.why)
		}
	}
	if got := sh.Requests(); got != nil {
		t.Errorf("asked for %q", got)
	}
}
