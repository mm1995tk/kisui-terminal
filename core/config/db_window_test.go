package config

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/mm1995tk/kisui-terminal/core/i18n"
)

// The window checks a [[db.connections]] entry before it writes one to
// config.local.toml (ui/gui/src-tauri/src/config_db.rs, #486), so that it
// refuses what LoadDB would leave out, for the same reason. Both tests read
// the same cases: an entry without variants, and the problems (key, code and
// the arguments of the message) dbConnection gives for it.
func TestDBConnectionSameAsWindow(t *testing.T) {
	data, err := os.ReadFile("../../ui/gui/src-tauri/src/config_db_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Entry    string     `json:"entry"`
		Problems [][]string `json:"problems"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var e map[string]any
		if _, err := toml.Decode(c.Entry, &e); err != nil {
			t.Fatalf("%q: %v", c.Entry, err)
		}
		_, probs := dbConnection(e, dbPermissions{byName: nil, broken: nil})
		d := i18n.NewDict(i18n.En)
		var got []string
		for _, p := range probs {
			got = append(got, p.Key+": "+p.Reason(d))
		}
		var want []string
		for _, p := range c.Problems {
			want = append(want, p[0]+": "+windowReason(t, p[1], p[2:])(d))
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q:\n got %q\nwant %q", c.Entry, got, want)
		}
	}
}

// windowReason is the sentence of a code of the cases, with its arguments. The
// window has the codes and its own sentences for them.
func windowReason(t *testing.T, code string, args []string) i18n.Sentence {
	t.Helper()
	plain := map[string]i18n.Sentence{
		"config.err.abspath":  i18n.Dictionary.ConfigErrAbsPath,
		"config.err.bool":     i18n.Dictionary.ConfigErrBool,
		"config.err.control":  i18n.Dictionary.ConfigErrControl,
		"config.err.int":      i18n.Dictionary.ConfigErrInt,
		"config.err.password": i18n.Dictionary.ConfigErrPassword,
		"config.err.port":     i18n.Dictionary.ConfigErrPort,
		"config.err.required": i18n.Dictionary.ConfigErrRequired,
		"config.err.string":   i18n.Dictionary.ConfigErrString,
	}
	one := map[string]func(i18n.Dictionary, string) string{
		"config.err.oneof":     i18n.Dictionary.ConfigErrOneOf,
		"config.err.tlsca":     i18n.Dictionary.ConfigErrTLSCA,
		"config.err.tlssocket": i18n.Dictionary.ConfigErrTLSSocket,
		"config.err.toolong": func(d i18n.Dictionary, limit string) string {
			n, err := strconv.Atoi(limit)
			if err != nil {
				t.Fatalf("%s: %v", code, err)
			}
			return d.ConfigErrTooLong(n)
		},
		"config.err.unknown": i18n.Dictionary.ConfigErrUnknown,
	}
	if s := plain[code]; s != nil && len(args) == 0 {
		return s
	}
	if s := one[code]; s != nil && len(args) == 1 {
		return with(s, args[0])
	}
	t.Fatalf("no sentence for %s with %q", code, args)
	return nil
}
