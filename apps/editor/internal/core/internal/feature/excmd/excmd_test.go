package excmd

import "testing"

func TestParse(t *testing.T) {
	for _, c := range []struct {
		line string
		want Written
	}{
		{line: "12", want: Written{Command: GoTo{Line: 12}, Name: "12", Folder: false}},
		{line: "w", want: Written{Command: Files{Do: Save, Arg: "", Force: false}, Name: "w", Folder: false}},
		{line: "write  a b.txt ", want: Written{Command: Files{Do: Save, Arg: "a b.txt", Force: false}, Name: "write", Folder: false}},
		{line: "bc!", want: Written{Command: Files{Do: Close, Arg: "", Force: true}, Name: "bc!", Folder: false}},
		{line: "q!", want: Written{Command: Leave{Do: Quit, Force: true}, Name: "q!", Folder: false}},
		{line: "x!", want: Written{Command: Leave{Do: SaveQuit, Force: true}, Name: "x!", Folder: false}},
		{line: "! ls -l", want: Written{Command: Layout{Do: Shell, Arg: "ls -l"}, Name: "!", Folder: true}},
		{line: "rep a", want: Written{Command: Search{Arg: "a", Replace: true}, Name: "rep", Folder: true}},
		{line: "sym", want: Written{Command: Language{Do: Symbols}, Name: "sym", Folder: false}},
		{line: "theme nord", want: Written{Command: Settings{Do: Theme, Arg: "nord"}, Name: "theme", Folder: false}},
		{line: "gd off", want: Written{Command: Diff{Arg: "off"}, Name: "gd", Folder: true}},
		{line: "12 x", want: Written{Command: Unknown{}, Name: "12", Folder: false}},
		{line: "wqa!", want: Written{Command: Unknown{}, Name: "wqa!", Folder: false}},
		{line: "nosuch thing", want: Written{Command: Unknown{}, Name: "nosuch", Folder: false}},
	} {
		if got := Parse(c.line); got != c.want {
			t.Errorf(":%s is %+v, want %+v", c.line, got, c.want)
		}
	}
}

// Every command has a name, no name stands for two, and no two commands ask for the same.
func TestNames(t *testing.T) {
	count := 0
	asked := map[Command]bool{}
	for _, e := range commands {
		if len(e.plain) == 0 {
			t.Errorf("a command has no name: %+v", e.read("", false))
		}
		count += len(e.plain) + len(e.forced)
		asked[e.read("", false)] = true
	}
	if count != len(byName) {
		t.Errorf("%d names, of which %d are different", count, len(byName))
	}
	if len(asked) != len(commands) {
		t.Errorf("%d commands ask for %d things", len(commands), len(asked))
	}
}

func TestNumber(t *testing.T) {
	for arg, want := range map[string]int{"12": 12, "#12": 12, "": -1, "foo": -1} {
		n, ok := PullRequest{Arg: arg}.Number()
		if !ok {
			n = -1
		}
		if n != want {
			t.Errorf(":pr %s is given %d, want %d", arg, n, want)
		}
	}
}
