package cli_test

import (
	"os"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli"
)

// asShj in the environment makes the test binary the shj command.
const asShj = "SHJ_TEST_AS_SHJ"

func TestMain(m *testing.M) {
	if os.Getenv(asShj) != "" {
		cli.Main()
		return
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
