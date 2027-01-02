package contextrule_test

import (
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/contextrule"
)

//go:embed cases.json
var casesJSON []byte

// The table the window and the native side are tested with too: kisui must
// judge every value of it as they do.
func TestCases(t *testing.T) {
	var f struct {
		Cases []struct {
			Kind string `json:"kind"`
			Note string `json:"note"`
			In   string `json:"in"`
			OK   bool   `json:"ok"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(casesJSON, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("cases.json has no cases")
	}
	judge := map[string]func(string) bool{"url": contextrule.ValidURL, "path": contextrule.ValidPath, "title": contextrule.ValidTitle, "name": contextrule.ValidName}
	for _, c := range f.Cases {
		valid, ok := judge[c.Kind]
		if !ok {
			t.Errorf("%s: unknown kind %q", c.Note, c.Kind)
			continue
		}
		if got := valid(c.In); got != c.OK {
			t.Errorf("%s (%s) %q: got %v, want %v", c.Kind, c.Note, c.In, got, c.OK)
		}
	}
}

func TestInvalidUTF8(t *testing.T) {
	for _, s := range []string{"a\xffb", "/srv/\xc3", "\xed\xa0\x80"} {
		if contextrule.ValidTitle(s) || contextrule.ValidName(s) || contextrule.ValidPath(s) || contextrule.ValidURL("https://example.com/"+s) {
			t.Errorf("%q has the form", s)
		}
	}
}
