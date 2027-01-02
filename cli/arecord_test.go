package cli_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/dict"
)

// Claude Code の呼び方（#717 で確かめたもの）が通る。
func TestArecord(t *testing.T) {
	t.Parallel()
	const sound = "the sound"
	sh := inPane(t, `{"ok":true}`+"\n"+sound)
	if r := sh.kisui("arecord", "--version"); r.code != 0 || !strings.HasPrefix(r.out, "arecord: version 1.") || sh.requests() != nil {
		t.Errorf("--version: %+v", r)
	}
	// with /dev/null, it only asks whether a window is there
	sh.checkAsks("arecord", asks{strings.Fields("-f S16_LE -r 16000 -c 1 -t raw /dev/null"), `{"cmd":"mic","probe":true}`})

	cmd := sh.command(strings.Fields("arecord -f S16_LE -r 16000 -c 1 -t raw -q -")...)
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
	if got := sh.requests(); len(got) != 1 || !strings.Contains(got[0], `"cmd":"mic"`) || strings.Contains(got[0], "probe") {
		t.Errorf("recording asked for %q", got)
	}
}

// -d ends the recording by itself. The options are read in every way arecord
// takes them, and the sound may go to a file.
func TestArecordDuration(t *testing.T) {
	t.Parallel()
	const sound = "the sound"
	sh := inPane(t, `{"ok":true}`+"\n"+sound)
	start := time.Now()
	if r := sh.kisui("arecord", "--format=S16_LE", "--rate", "16000", "-c1", "-d", "1", "-D", "default", "out.raw"); r != (result{code: 0, out: "", err: ""}) {
		t.Errorf("%+v", r)
	}
	if d := time.Since(start); d < time.Second {
		t.Errorf("recorded for %v", d)
	}
	if b, err := os.ReadFile(filepath.Join(sh.cwd, "out.raw")); err != nil || string(b) != sound {
		t.Errorf("the file: %q %v", b, err)
	}
}

func TestArecordRefuses(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":true}`)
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
		if r := sh.kisui(append([]string{"arecord"}, c.args...)...); r.code != 1 || r.out != "" || !strings.HasPrefix(r.err, "arecord: ") || !strings.Contains(r.err, c.why) {
			t.Errorf("arecord %q: %+v, want %q", c.args, r, c.why)
		}
	}
	if got := sh.requests(); got != nil {
		t.Errorf("asked for %q", got)
	}
}
