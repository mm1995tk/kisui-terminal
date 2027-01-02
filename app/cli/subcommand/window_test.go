package subcommand_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
)

func TestParseFlags(t *testing.T) {
	value, toggle := []string{"--workspace"}, []string{"--up", "--force"}
	for _, tc := range []struct {
		args  []string
		value map[string]string
		on    []string
		rest  []string
		ok    bool
	}{
		{[]string{"a", "b"}, nil, nil, []string{"a", "b"}, true},
		{[]string{"--workspace", "w", "a"}, map[string]string{"--workspace": "w"}, nil, []string{"a"}, true},
		{[]string{"a", "--workspace=x y", "--up"}, map[string]string{"--workspace": "x y"}, []string{"--up"}, []string{"a"}, true},
		{[]string{"a", ""}, nil, nil, []string{"a", ""}, true},
		{[]string{"--force", "--", "--up", "-x"}, nil, []string{"--force"}, []string{"--up", "-x"}, true},
		{[]string{"-"}, nil, nil, []string{"-"}, true},
		{[]string{"--workspace"}, nil, nil, nil, false},
		{[]string{"--workspace", " "}, nil, nil, nil, false},
		{[]string{"--workspace", "a", "--workspace", "b"}, nil, nil, nil, false},
		{[]string{"--up", "--up"}, nil, nil, nil, false},
		{[]string{"--up=1"}, nil, nil, nil, false},
		{[]string{"--bogus"}, nil, nil, nil, false},
		{[]string{"-f"}, nil, nil, nil, false},
	} {
		f, ok := subcommand.ParseFlags(tc.args, value, toggle)
		if ok != tc.ok {
			t.Errorf("ParseFlags(%q) ok = %v, want %v", tc.args, ok, tc.ok)
			continue
		}
		if !ok {
			continue
		}
		on := slices.Sorted(maps.Keys(f.On))
		if (len(tc.value) != 0 || len(f.Value) != 0) && !maps.Equal(f.Value, tc.value) || !slices.Equal(on, tc.on) || !slices.Equal(f.Rest, tc.rest) {
			t.Errorf("ParseFlags(%q) = %+v, want value %v on %v rest %q", tc.args, f, tc.value, tc.on, tc.rest)
		}
	}
}
