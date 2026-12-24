package buildinfo

import (
	"regexp"
	"testing"
)

func TestFormatVersion(t *testing.T) {
	for _, c := range []struct{ v, commit, ch, want string }{
		{v: "0.1.0", commit: "", ch: "", want: "v0.1.0"},
		{v: "0.1.0", commit: "be64521", ch: "", want: "v0.1.0 (be64521)"},
		{v: "0.1.0", commit: "be64521e0123456789abcdef0123456789abcdef", ch: "", want: "v0.1.0 (be64521)"},
		{v: "0.1.0", commit: "be64521e0123456789abcdef0123456789abcdef-dirty", ch: "", want: "v0.1.0 (be64521-dirty)"},
		{v: "0.6.1", commit: "be64521", ch: Nightly, want: "v0.6.1-nightly (be64521)"},
		{v: "0.6.1", commit: "", ch: Nightly, want: "v0.6.1-nightly"},
	} {
		if got := formatVersion(c.v, c.commit, c.ch); got != c.want {
			t.Errorf("formatVersion(%q, %q, %q) = %q, want %q", c.v, c.commit, c.ch, got, c.want)
		}
	}
}

func TestPseudoVersionCommit(t *testing.T) {
	for v, want := range map[string]string{
		"v0.2.1-0.20261018160725-a2c02cb46b0c":      "a2c02cb46b0c",
		"v1.0.0-rc.1.0.20261018160725-a2c02cb46b0c": "a2c02cb46b0c",
		"v0.0.0-20261018160725-a2c02cb46b0c":        "a2c02cb46b0c",
		"v0.2.0":                                    "",
		"(devel)":                                   "",
		"":                                          "",
	} {
		if got := pseudoVersionCommit(v); got != want {
			t.Errorf("pseudoVersionCommit(%q) = %q, want %q", v, got, want)
		}
	}
}

// The release workflows raise the version in the file and read it back, so it
// is X.Y.Z and nothing else.
func TestVersionFile(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+\n$`).MatchString(version) {
		t.Errorf("VERSION is %q, want X.Y.Z and a newline", version)
	}
}
