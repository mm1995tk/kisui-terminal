package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestUpdate(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct {
		answer string
		want   clitest.Result
	}{
		{`{"status":"available","current":"0.1.0","version":"0.2.0"}`, clitest.Result{Code: 0, Out: d.UpdateAvailable("0.2.0", "0.1.0") + "\n", Err: ""}},
		{`{"status":"latest","current":"0.1.0"}`, clitest.Result{Code: 0, Out: d.UpdateLatest("0.1.0") + "\n", Err: ""}},
		{`{"status":"manual"}`, clitest.Result{Code: 0, Out: d.UpdateManual() + "\n", Err: ""}},
		{`{"status":"failed","error":"offline"}`, clitest.Result{Code: 1, Out: "", Err: d.UpdateCheckFailed("offline") + "\n"}},
		{`null`, clitest.Result{Code: 1, Out: "", Err: "kisui update: no answer\n"}},
	} {
		sh := clitest.InPane(t, `{"ok":true,"update":`+c.answer+`}`)
		if got := sh.Kisui("update"); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.answer, got, c.want)
		}
		sh.CheckAsked([]string{"update"}, `{"cmd":"update"}`)
	}
	clitest.CheckUsage(t, "update", d.UpdateUsage(), []string{"now"})
}
