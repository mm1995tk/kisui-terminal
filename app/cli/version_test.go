package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
)

// The version of a commit after the latest tag (a pseudo-version) is shown as
// that tag and "+".
func TestVersion(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ v, commit, ch, want string }{
		{"0.1", "be64521", "", "v0.1 (be64521)"},
		{"0.6.1", "be64521", "nightly", "v0.6.1-nightly (be64521)"},
		{"", "", "", "dev"},
		{"v0.2.1-0.20261018160725-a2c02cb46b0c", "", "", "v0.2.0+ (a2c02cb)"},
		{"v0.2.1-0.20261018160725-a2c02cb46b0c", "a2c02cb", "", "v0.2.0+ (a2c02cb)"},
		{"v1.0.0-rc.1.0.20261018160725-a2c02cb46b0c", "", "", "v1.0.0-rc.1+ (a2c02cb)"},
		{"v0.0.0-20261018160725-a2c02cb46b0c", "", "", "dev (a2c02cb)"},
		{"v0.2.0", "", "", "v0.2.0"},
		{"0.2.0", "1dfbcec", "", "v0.2.0 (1dfbcec)"},
	} {
		sh := clitest.Outside(t)
		sh.Env = append(sh.Env, kisuiVersion+"="+c.v, kisuiRevision+"="+c.commit+" "+c.ch)
		for _, flag := range []string{"-v", "--version"} {
			if r := sh.Kisui(flag); r != (clitest.Result{Code: 0, Out: "kisui " + c.want + "\n", Err: ""}) {
				t.Errorf("%+v: %s prints %+v", c, flag, r)
			}
		}
	}
}
