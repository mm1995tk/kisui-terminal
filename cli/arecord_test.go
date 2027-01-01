package cli

import "testing"

// Claude Code の呼び方（#717 で確かめたもの）を読める。
func TestParseArecordArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want arecordArgs
	}{
		{[]string{"--version"}, arecordArgs{
			version:  true,
			format:   "U8",
			rate:     8000,
			channels: 1,
			fileType: "raw",
			duration: 0,
			target:   "",
		}},
		{[]string{"-f", "S16_LE", "-r", "16000", "-c", "1", "-t", "raw", "/dev/null"}, arecordArgs{
			format:   "S16_LE",
			rate:     16000,
			channels: 1,
			fileType: "raw",
			target:   "/dev/null",
			version:  false,
			duration: 0,
		}},
		{[]string{"-f", "S16_LE", "-r", "16000", "-c", "1", "-t", "raw", "-q", "-"}, arecordArgs{
			format:   "S16_LE",
			rate:     16000,
			channels: 1,
			fileType: "raw",
			target:   "-",
			version:  false,
			duration: 0,
		}},
		{[]string{"--format=S16_LE", "--rate", "16000", "-c1", "-d", "3", "-D", "default", "out.raw"}, arecordArgs{
			format:   "S16_LE",
			rate:     16000,
			channels: 1,
			fileType: "raw",
			duration: 3,
			target:   "out.raw",
			version:  false,
		}},
	} {
		got, err := parseArecordArgs(tc.args)
		if err != nil || got != tc.want {
			t.Errorf("%v: got %+v, %v; want %+v", tc.args, got, err, tc.want)
		}
	}
	for _, bad := range [][]string{{"-f"}, {"-r", "x"}, {"--vumeter=mono"}} {
		if _, err := parseArecordArgs(bad); err == nil {
			t.Errorf("%v: want an error", bad)
		}
	}
}
