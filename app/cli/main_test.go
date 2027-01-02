package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli"
	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

// The environment variables with the values that a build sets with ldflags.
const (
	kisuiVersion  = "KISUI_TEST_VERSION"
	kisuiRevision = "KISUI_TEST_REVISION" // <commit> <channel>
)

func TestMain(m *testing.M) {
	clitest.Main(m, func() {
		cli.Version = os.Getenv(kisuiVersion)
		buildinfo.Commit, buildinfo.Channel, _ = strings.Cut(os.Getenv(kisuiRevision), " ")
		cli.Main(apps)
	})
}
