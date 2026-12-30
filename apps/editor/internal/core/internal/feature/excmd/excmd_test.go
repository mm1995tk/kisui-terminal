package excmd

import "testing"

func TestParse(t *testing.T) {
	for _, c := range []struct {
		line string
		want Command
	}{
		{line: "12", want: Command{Do: GoToLine, Name: "12", Arg: "", Force: false, Line: 12}},
		{line: "w", want: Command{Do: Save, Name: "w", Arg: "", Force: false, Line: 0}},
		{line: "write  a b.txt ", want: Command{Do: Save, Name: "write", Arg: "a b.txt", Force: false, Line: 0}},
		{line: "q!", want: Command{Do: Quit, Name: "q!", Arg: "", Force: true, Line: 0}},
		{line: "x!", want: Command{Do: SaveQuit, Name: "x!", Arg: "", Force: true, Line: 0}},
		{line: "! ls -l", want: Command{Do: Shell, Name: "!", Arg: "ls -l", Force: false, Line: 0}},
		{line: "12 x", want: Command{Do: Unknown, Name: "12", Arg: "x", Force: false, Line: 0}},
		{line: "wqa!", want: Command{Do: Unknown, Name: "wqa!", Arg: "", Force: false, Line: 0}},
		{line: "nosuch thing", want: Command{Do: Unknown, Name: "nosuch", Arg: "thing", Force: false, Line: 0}},
	} {
		if got := Parse(c.line); got != c.want {
			t.Errorf(":%s is %+v, want %+v", c.line, got, c.want)
		}
	}
}

// Every command has a name, and no name stands for two.
func TestNames(t *testing.T) {
	count := 0
	for do := Unknown; do <= Tree; do++ {
		n := commands[do]
		if len(n.plain) == 0 && do != Unknown && do != GoToLine {
			t.Errorf("command %d has no name", do)
		}
		count += len(n.plain) + len(n.forced)
	}
	if count != len(byName) {
		t.Errorf("%d names, of which %d are different", count, len(byName))
	}
}

func TestNumber(t *testing.T) {
	for line, want := range map[string]int{"pr 12": 12, "pr #12": 12, "pr": -1, "pr foo": -1} {
		n, ok := Parse(line).Number()
		if !ok {
			n = -1
		}
		if n != want {
			t.Errorf(":%s is given %d, want %d", line, n, want)
		}
	}
}
