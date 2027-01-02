package subcommand_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
)

func TestAlignColumns(t *testing.T) {
	got := subcommand.AlignColumns([][]string{{"*", "t1", "日本", "x "}, {" ", "t10", "ab", "y"}}, 1)
	want := "* t1   日本  x\n  t10  ab    y\n"
	if got != want {
		t.Errorf("AlignColumns =\n%q, want\n%q", got, want)
	}
}

// An emoji with a variation selector (U+2764 U+FE0F) takes two columns on the
// screen: the width is that of the terminal, not one column per base character.
func TestAlignColumnsEmojiPresentation(t *testing.T) {
	got := subcommand.AlignColumns([][]string{{"❤️", "x"}, {"abc", "y"}})
	want := "❤️   x\nabc  y\n"
	if got != want {
		t.Errorf("AlignColumns =\n%q, want\n%q", got, want)
	}
}
