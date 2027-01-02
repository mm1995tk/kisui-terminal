package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestUpdate(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct {
		answer string
		want   result
	}{
		{`{"status":"available","current":"0.1.0","version":"0.2.0"}`, result{code: 0, out: d.UpdateAvailable("0.2.0", "0.1.0") + "\n", err: ""}},
		{`{"status":"latest","current":"0.1.0"}`, result{code: 0, out: d.UpdateLatest("0.1.0") + "\n", err: ""}},
		{`{"status":"manual"}`, result{code: 0, out: d.UpdateManual() + "\n", err: ""}},
		{`{"status":"failed","error":"offline"}`, result{code: 1, out: "", err: d.UpdateCheckFailed("offline") + "\n"}},
		{`null`, result{code: 1, out: "", err: "kisui update: no answer\n"}},
	} {
		sh := inPane(t, `{"ok":true,"update":`+c.answer+`}`)
		if got := sh.kisui("update"); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.answer, got, c.want)
		}
		sh.checkAsked([]string{"update"}, `{"cmd":"update"}`)
	}
	checkUsage(t, "update", d.UpdateUsage(), []string{"now"})
}
