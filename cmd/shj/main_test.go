package main_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// shj is the command, built for these tests.
var shj string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "shj-build")
	if err != nil {
		panic(err)
	}
	shj = filepath.Join(dir, "shj")
	build := []string{"build", "-buildvcs=false", "-o", shj}
	if testing.CoverMode() != "" {
		build = append(build, "-cover")
	}
	if out, err := exec.Command("go", append(build, ".")...).CombinedOutput(); err != nil {
		panic(fmt.Sprintf("go build: %v\n%s", err, out))
	}
	// Keep the developer's own config out of the editors.
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// said is what a command gave.
type said struct {
	code     int
	out, err string
}

// run runs shj in the folder dir with only the environment env and stdin.
func run(t *testing.T, dir string, env []string, stdin string, args ...string) said {
	t.Helper()
	cmd := exec.Command(shj, args...)
	cmd.Dir, cmd.Env, cmd.Stdin = dir, env, bytes.NewBufferString(stdin)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	_ = cmd.Run()
	return said{code: cmd.ProcessState.ExitCode(), out: out.String(), err: errs.String()}
}
