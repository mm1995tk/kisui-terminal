package cli

import "testing"

func TestVersionLabel(t *testing.T) {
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
		if got := labelOf(c.v, c.commit, c.ch); got != c.want {
			t.Errorf("labelOf(%q, %q, %q) = %q, want %q", c.v, c.commit, c.ch, got, c.want)
		}
	}
}
