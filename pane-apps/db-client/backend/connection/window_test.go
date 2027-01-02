package connection_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
)

// The window checks a [[db.connections]] entry before it writes one to
// config.local.toml (pane-apps/db-client/native/src/config_db.rs, #486), so that it
// refuses what LoadDB would leave out, for the same reason. Both tests read
// the same cases: an entry without variants, and the problems (key, code and
// the arguments of the message) it has.
func TestDBConnectionSameAsWindow(t *testing.T) {
	data, err := os.ReadFile("../../native/src/config_db_cases.json")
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
	dir := userDir(t)
	for _, c := range cases {
		if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[[db.connections]]\n"+c.Entry), 0o600); err != nil {
			t.Fatal(err)
		}
		_, probs := connection.LoadDB("")
		d := dict.New(dict.En)
		var got []string
		for _, p := range probs {
			got = append(got, strings.TrimPrefix(p.Key, "db.connections[0].")+": "+p.Reason(d))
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
func windowReason(t *testing.T, code string, args []string) dict.Sentence {
	t.Helper()
	plain := map[string]dict.Sentence{
		"config.err.abspath":  dict.Dict.ConfigErrAbsPath,
		"config.err.bool":     dict.Dict.ConfigErrBool,
		"config.err.control":  dict.Dict.ConfigErrControl,
		"config.err.int":      dict.Dict.ConfigErrInt,
		"config.err.password": dict.Dict.ConfigErrPassword,
		"config.err.port":     dict.Dict.ConfigErrPort,
		"config.err.required": dict.Dict.ConfigErrRequired,
		"config.err.string":   dict.Dict.ConfigErrString,
	}
	one := map[string]func(dict.Dict, string) string{
		"config.err.oneof":     dict.Dict.ConfigErrOneOf,
		"config.err.tlsca":     dict.Dict.ConfigErrTLSCA,
		"config.err.tlssocket": dict.Dict.ConfigErrTLSSocket,
		"config.err.toolong": func(d dict.Dict, limit string) string {
			n, err := strconv.Atoi(limit)
			if err != nil {
				t.Fatalf("%s: %v", code, err)
			}
			return d.ConfigErrTooLong(n)
		},
		"config.err.unknown": dict.Dict.ConfigErrUnknown,
	}
	if s := plain[code]; s != nil && len(args) == 0 {
		return s
	}
	if s := one[code]; s != nil && len(args) == 1 {
		return settings.With(s, args[0])
	}
	t.Fatalf("no sentence for %s with %q", code, args)
	return nil
}
