package buildinfo_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/support/buildinfo"
)

func TestLabel(t *testing.T) {
	for _, c := range []struct{ v, commit, ch, want string }{
		{"0.1", "", "", "v0.1"},
		{"v1.2.3", "", "", "v1.2.3"},
		{"", "", "", "dev"},
		{"0.1", "be64521", "", "v0.1 (be64521)"},
		{"0.1", "be64521e0123456789abcdef0123456789abcdef", "", "v0.1 (be64521)"},
		{"0.1", "be64521e0123456789abcdef0123456789abcdef-dirty", "", "v0.1 (be64521-dirty)"},
		{"", "be64521-dirty", "", "dev (be64521-dirty)"},
		{"0.6.1", "be64521", buildinfo.Nightly, "v0.6.1-nightly (be64521)"},
		{"0.6.1", "", buildinfo.Nightly, "v0.6.1-nightly"},
		{"", "be64521", buildinfo.Nightly, "dev-nightly (be64521)"},
	} {
		if got := buildinfo.Label(c.v, c.commit, c.ch); got != c.want {
			t.Errorf("Label(%q, %q, %q) = %q, want %q", c.v, c.commit, c.ch, got, c.want)
		}
	}
}

func TestCutPseudoVersion(t *testing.T) {
	for _, c := range []struct {
		v, base, sep, commit string
		ok                   bool
	}{
		{"v0.2.1-0.20261018160725-a2c02cb46b0c", "v0.2.1", "-0.", "a2c02cb46b0c", true},
		{"v1.0.0-rc.1.0.20261018160725-a2c02cb46b0c", "v1.0.0-rc.1", ".0.", "a2c02cb46b0c", true},
		{"v0.0.0-20261018160725-a2c02cb46b0c", "v0.0.0", "-", "a2c02cb46b0c", true},
		{"v0.2.0", "", "", "", false},
		{"", "", "", "", false},
	} {
		base, sep, commit, ok := buildinfo.CutPseudoVersion(c.v)
		if base != c.base || sep != c.sep || commit != c.commit || ok != c.ok {
			t.Errorf("CutPseudoVersion(%q) = %q, %q, %q, %v", c.v, base, sep, commit, ok)
		}
	}
}
