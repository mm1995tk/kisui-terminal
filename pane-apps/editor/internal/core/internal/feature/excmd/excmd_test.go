package excmd_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
)

func TestParse(t *testing.T) {
	for _, c := range []struct {
		line string
		want excmd.Written
	}{
		{line: "12", want: excmd.Written{What: excmd.GoTo{Line: 12}, Name: "12", Folder: false}},
		{line: "w", want: excmd.Written{What: excmd.Files{Do: excmd.Save, Arg: "", Force: false}, Name: "w", Folder: false}},
		{line: "write  a b.txt ", want: excmd.Written{What: excmd.Files{Do: excmd.Save, Arg: "a b.txt", Force: false}, Name: "write", Folder: false}},
		{line: "bc!", want: excmd.Written{What: excmd.Files{Do: excmd.Close, Arg: "", Force: true}, Name: "bc!", Folder: false}},
		{line: "q!", want: excmd.Written{What: excmd.Leave{Do: excmd.Quit, Force: true}, Name: "q!", Folder: false}},
		{line: "x!", want: excmd.Written{What: excmd.Leave{Do: excmd.SaveQuit, Force: true}, Name: "x!", Folder: false}},
		{line: "! ls -l", want: excmd.Written{What: excmd.Layout{Do: excmd.Shell, Arg: "ls -l"}, Name: "!", Folder: true}},
		{line: "rep a", want: excmd.Written{What: excmd.Search{Arg: "a", Replace: true}, Name: "rep", Folder: true}},
		{line: "sym", want: excmd.Written{What: excmd.Language{Do: excmd.Symbols}, Name: "sym", Folder: false}},
		{line: "theme nord", want: excmd.Written{What: excmd.Settings{Do: excmd.Theme, Arg: "nord"}, Name: "theme", Folder: false}},
		{line: "gd off", want: excmd.Written{What: excmd.Diff{Arg: "off"}, Name: "gd", Folder: true}},
		{line: "12 x", want: excmd.Written{What: excmd.Unknown{}, Name: "12", Folder: false}},
		{line: "wqa!", want: excmd.Written{What: excmd.Unknown{}, Name: "wqa!", Folder: false}},
		{line: "nosuch thing", want: excmd.Written{What: excmd.Unknown{}, Name: "nosuch", Folder: false}},
	} {
		if got := excmd.Parse(c.line); got != c.want {
			t.Errorf(":%s is %+v, want %+v", c.line, got, c.want)
		}
	}
}

// What each name of a command asks for, and whether that needs a folder.
func TestNames(t *testing.T) {
	for _, c := range []struct {
		names  string // separated by a space
		want   excmd.Command
		folder bool
	}{
		{names: "w write", want: excmd.Files{Do: excmd.Save, Arg: "", Force: false}, folder: false},
		{names: "w! write!", want: excmd.Files{Do: excmd.Save, Arg: "", Force: true}, folder: false},
		{names: "wa write-all", want: excmd.Files{Do: excmd.SaveAll, Arg: "", Force: false}, folder: false},
		{names: "q quit qa quit-all", want: excmd.Leave{Do: excmd.Quit, Force: false}, folder: false},
		{names: "q! quit! qa! quit-all!", want: excmd.Leave{Do: excmd.Quit, Force: true}, folder: false},
		{names: "wq x write-quit", want: excmd.Leave{Do: excmd.SaveQuit, Force: false}, folder: false},
		{names: "wq! x!", want: excmd.Leave{Do: excmd.SaveQuit, Force: true}, folder: false},
		{names: "wqa xa write-quit-all", want: excmd.Leave{Do: excmd.SaveAllQuit, Force: false}, folder: false},
		{names: "o open e edit", want: excmd.Files{Do: excmd.Open, Arg: "", Force: false}, folder: true},
		{names: "n new", want: excmd.Files{Do: excmd.New, Arg: "", Force: false}, folder: true},
		{names: "bc bclose buffer-close", want: excmd.Files{Do: excmd.Close, Arg: "", Force: false}, folder: false},
		{names: "bc! bclose! buffer-close!", want: excmd.Files{Do: excmd.Close, Arg: "", Force: true}, folder: false},
		{names: "bca bclose-all buffer-close-all", want: excmd.Files{Do: excmd.CloseAll, Arg: "", Force: false}, folder: false},
		{names: "bca! bclose-all! buffer-close-all!", want: excmd.Files{Do: excmd.CloseAll, Arg: "", Force: true}, folder: false},
		{names: "bco bclose-others buffer-close-others", want: excmd.Files{Do: excmd.CloseOthers, Arg: "", Force: false}, folder: false},
		{names: "bco! bclose-others! buffer-close-others!", want: excmd.Files{Do: excmd.CloseOthers, Arg: "", Force: true}, folder: false},
		{names: "fmt format", want: excmd.Language{Do: excmd.Format}, folder: false},
		{names: "signature sig", want: excmd.Language{Do: excmd.Signature}, folder: false},
		{names: "action code-action ca", want: excmd.Language{Do: excmd.CodeAction}, folder: false},
		{names: "symbol sym", want: excmd.Language{Do: excmd.Symbols}, folder: false},
		{names: "symbol-all sym-all", want: excmd.Language{Do: excmd.AllSymbols}, folder: false},
		{names: "copy-rel", want: excmd.Files{Do: excmd.CopyRel, Arg: "", Force: false}, folder: false},
		{names: "copy-abs", want: excmd.Files{Do: excmd.CopyAbs, Arg: "", Force: false}, folder: false},
		{names: "reload rl", want: excmd.Files{Do: excmd.Reload, Arg: "", Force: false}, folder: false},
		{names: "sh run !", want: excmd.Layout{Do: excmd.Shell, Arg: ""}, folder: true},
		{names: "preview md", want: excmd.Layout{Do: excmd.Preview, Arg: ""}, folder: false},
		{names: "vsplit vs split sp", want: excmd.Layout{Do: excmd.Split, Arg: ""}, folder: true},
		{names: "only on", want: excmd.Layout{Do: excmd.Unsplit, Arg: ""}, folder: true},
		{names: "gitdiff gd review", want: excmd.Diff{Arg: ""}, folder: true},
		{names: "pr", want: excmd.PullRequest{Arg: ""}, folder: true},
		{names: "grep rg", want: excmd.Search{Arg: "", Replace: false}, folder: true},
		{names: "replace rep", want: excmd.Search{Arg: "", Replace: true}, folder: true},
		{names: "lsp-restart", want: excmd.Language{Do: excmd.RestartLSP}, folder: true},
		{names: "trust", want: excmd.Settings{Do: excmd.Trust, Arg: ""}, folder: false},
		{names: "config-reload", want: excmd.Settings{Do: excmd.ReloadConfig, Arg: ""}, folder: false},
		{names: "theme", want: excmd.Settings{Do: excmd.Theme, Arg: ""}, folder: false},
		{names: "tree explorer", want: excmd.Layout{Do: excmd.Tree, Arg: ""}, folder: true},
	} {
		for name := range strings.FieldsSeq(c.names) {
			if got, want := excmd.Parse(name), (excmd.Written{What: c.want, Name: name, Folder: c.folder}); got != want {
				t.Errorf(":%s is %+v, want %+v", name, got, want)
			}
		}
	}
}

func TestNumber(t *testing.T) {
	for arg, want := range map[string]int{"12": 12, "#12": 12, "": -1, "foo": -1} {
		n, ok := excmd.PullRequest{Arg: arg}.Number()
		if !ok {
			n = -1
		}
		if n != want {
			t.Errorf(":pr %s is given %d, want %d", arg, n, want)
		}
	}
}
