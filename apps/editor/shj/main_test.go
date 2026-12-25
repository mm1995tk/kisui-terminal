package shj

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv(inPaneEnv) != "" { // the shj of hidden_test.go
		code, problem, ok := runInPane(os.Args[1:])
		if !ok {
			code, problem = notInPane, ""
		}
		exitAfterPane(code, problem)
	}
	// Keep the developer's own config out of the cores.
	dir, err := os.MkdirTemp("", "shijimi-cli-test")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
