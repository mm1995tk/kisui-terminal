package prhost_test

import (
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// standInEnv, with the name of a command after it, is where the stand-in of
// that command finds the test that answers for it.
const standInEnv = "PRHOST_TEST_STAND_IN_"

// TestMain is the stand-in of a command (standIn) when the tests run as one,
// under its name.
func TestMain(m *testing.M) {
	if addr := os.Getenv(standInEnv + filepath.Base(os.Args[0])); addr != "" {
		os.Exit(beStandIn(addr))
	}
	os.Exit(m.Run())
}

// run is one run of a command in a test.
type run struct {
	Args  []string
	Dir   string
	Stdin string
}

func (r run) line() string { return strings.Join(r.Args, " ") }

// printed is what a command prints, and its exit status.
type printed struct {
	Out, Err string
	Status   int
}

// said is a command that prints out and ends well.
func said(out string) printed { return printed{Out: out, Err: "", Status: 0} }

// standIn puts a command of this name at the front of PATH for the test:
// every run of it prints what answer gives. The command is these tests
// themselves under another name, which hand the run to the test.
func standIn(t *testing.T, name string, answer func(r run) printed) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	file := filepath.Join(bin, name)
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	if err := os.Link(self, file); err != nil {
		// another file system
		if err := os.Symlink(self, file); err != nil {
			t.Fatal(err)
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			var r run
			if json.NewDecoder(c).Decode(&r) == nil {
				// The test that started the command waits for it, so what
				// answer reads and writes of the test is not used at the
				// same time. The race detector does not see that through
				// another process: it does through the lock that starting
				// one takes.
				syscall.ForkLock.Lock()
				syscall.ForkLock.Unlock() //nolint:staticcheck // nothing to do in between
				json.NewEncoder(c).Encode(answer(r))
			}
			c.Close()
		}
	}()
	t.Setenv(standInEnv+name, l.Addr().String())
	// under -race a program waits for a second before it ends
	t.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// beStandIn hands this run of a command to the test at addr, prints what it
// answers, and returns the exit status.
func beStandIn(addr string) int {
	stdin, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	c, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer c.Close()
	if err := json.NewEncoder(c).Encode(run{Args: os.Args[1:], Dir: dir, Stdin: string(stdin)}); err != nil {
		panic(err)
	}
	var p printed
	if err := json.NewDecoder(c).Decode(&p); err != nil {
		panic(err)
	}
	os.Stdout.WriteString(p.Out)
	os.Stderr.WriteString(p.Err)
	return p.Status
}
