package buildinfo

import "testing"

func TestFormatVersion(t *testing.T) {
	for _, c := range []struct{ v, commit, want string }{
		{v: "0.1", commit: "", want: "v0.1"},
		{v: "v1.2.3", commit: "", want: "v1.2.3"},
		{v: "", commit: "", want: "dev"},
		{v: "0.1", commit: "be64521", want: "v0.1 (be64521)"},
		{v: "0.1", commit: "be64521e0123456789abcdef0123456789abcdef", want: "v0.1 (be64521)"},
		{v: "0.1", commit: "be64521e0123456789abcdef0123456789abcdef-dirty", want: "v0.1 (be64521-dirty)"},
		{v: "", commit: "be64521-dirty", want: "dev (be64521-dirty)"},
		{v: "v0.2.1-0.20261018160725-a2c02cb46b0c", commit: "", want: "v0.2.0+ (a2c02cb)"},
		{v: "v0.2.1-0.20261018160725-a2c02cb46b0c", commit: "a2c02cb", want: "v0.2.0+ (a2c02cb)"},
		{v: "v1.0.0-rc.1.0.20261018160725-a2c02cb46b0c", commit: "", want: "v1.0.0-rc.1+ (a2c02cb)"},
		{v: "v0.0.0-20261018160725-a2c02cb46b0c", commit: "", want: "dev (a2c02cb)"},
		{v: "v0.2.0", commit: "", want: "v0.2.0"},
		{v: "0.2.0", commit: "1dfbcec", want: "v0.2.0 (1dfbcec)"},
	} {
		if got := formatChannelVersion(c.v, c.commit, ""); got != c.want {
			t.Errorf("formatChannelVersion(%q, %q, \"\") = %q, want %q", c.v, c.commit, got, c.want)
		}
	}
}

func TestFormatVersionNightly(t *testing.T) {
	for _, c := range []struct{ v, commit, want string }{
		{v: "0.6.1", commit: "be64521", want: "v0.6.1-nightly (be64521)"},
		{v: "0.6.1", commit: "", want: "v0.6.1-nightly"},
		{v: "", commit: "be64521", want: "dev-nightly (be64521)"},
	} {
		if got := formatChannelVersion(c.v, c.commit, "nightly"); got != c.want {
			t.Errorf("formatChannelVersion(%q, %q, \"nightly\") = %q, want %q", c.v, c.commit, got, c.want)
		}
	}
}
