package cli_test

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli"
	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// say is a command that prints name and its arguments, and ends with code.
func say(name string, code int) func([]string) int {
	return func(args []string) int {
		fmt.Printf("%s %q\n", name, args)
		return code
	}
}

// apps are the Apps of the kisui of these tests.
var apps = cli.Apps{
	"noprogram": {Run: nil, Backend: nil, Terminal: nil, Commands: nil},
	// cat gives back the messages, and its exit code is the number of its arguments.
	"cat": {Backend: nil, Terminal: nil, Commands: nil, Run: func(args []string, left []byte, in io.Reader, out io.Writer) int {
		fmt.Println("a stray line")
		if b, err := io.ReadAll(os.Stdin); err != nil || len(b) > 0 {
			fmt.Printf("os.Stdin has the messages: %q %v\n", b, err)
		}
		_, _ = out.Write(left)
		_, _ = io.Copy(out, in)
		return len(args)
	}},
	// again is one that takes the place of another.
	"again": {Backend: nil, Terminal: nil, Commands: nil, Run: func(args []string, left []byte, in io.Reader, out io.Writer) int {
		rest, _ := io.ReadAll(in)
		fmt.Fprintf(out, "%q then %q, %q\n", left, rest, args)
		return 0
	}},
	"mine": {Run: nil, Backend: nil, Terminal: nil, Commands: []subcommand.Command{
		{Name: "both", Args: "[-v]", Help: dict.Dict.HelpProxy, Run: say("both", 7), Sub: []subcommand.Command{
			{Name: "stop", Args: "<tab>", Help: dict.Dict.HelpProxyStop, Run: say("stop", 0), Sub: nil},
		}},
		{Name: "group", Args: "", Help: nil, Run: nil, Sub: []subcommand.Command{
			{Name: "inner", Args: "", Help: dict.Dict.HelpOpen, Run: say("inner", 3), Sub: nil},
		}},
	}},
}

// "kisui app" gives the app the standard streams. The output has only what the
// app writes to out, and its exit code at the end.
func TestApp(t *testing.T) {
	t.Parallel()
	sh := clitest.Outside(t)
	for _, c := range []struct {
		args []string
		in   string
		want clitest.Result
	}{
		{[]string{"cat", "a", "b", "c"}, "{}\n", clitest.Result{Code: 3, Out: "{}\n" + apphost.AppExitLine(3), Err: "a stray line\n"}},
		// one that takes the place of another gets what that one left before the messages
		{[]string{apphost.AppResumeFlag, "again", "a"}, "{\"was\":1}\n{}\n", clitest.Result{
			Code: 0, Out: `"{\"was\":1}\n" then "{}\n", ["a"]` + "\n" + apphost.AppExitLine(0), Err: "",
		}},
		{[]string{"noprogram"}, "", clitest.Result{Code: 1, Out: "", Err: dict.Current().AppUnknown("noprogram") + "\n"}},
		{[]string{"nope"}, "", clitest.Result{Code: 1, Out: "", Err: dict.Current().AppUnknown("nope") + "\n"}},
	} {
		cmd := sh.Command(append([]string{"app"}, c.args...)...)
		cmd.Stdin = strings.NewReader(c.in)
		if got := sh.Run(cmd); got != c.want {
			t.Errorf("kisui app %q: %+v, want %+v", c.args, got, c.want)
		}
	}
}
