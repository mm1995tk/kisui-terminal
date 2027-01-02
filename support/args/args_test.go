package args_test

import (
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/support/args"
)

type got struct {
	name    string
	count   int
	on      bool
	verbose bool
	words   []string
}

var (
	name    = args.Text("--name", func(g *got) *string { return &g.name })
	count   = args.Int("--count", func(g *got) *int { return &g.count }, 1, 9)
	on      = args.Switch(func(g *got) *bool { return &g.on }, "--on")
	verbose = args.Switch(func(g *got) *bool { return &g.verbose }, "-v", "--verbose").Repeatable()
	way     = args.Choice(func(g *got) *string { return &g.name }, "--up", "--down")
	list    = func(g *got) *[]string { return &g.words }
)

// none is what a mistake gives; it is not looked at.
var none = got{name: "", count: 0, on: false, verbose: false, words: nil}

func TestParse(t *testing.T) {
	among := args.Of(name, count, on, verbose, args.All(list))
	for _, tc := range []struct {
		title string
		spec  args.Spec[got]
		argv  []string
		want  got
		err   error
	}{
		{"flags among the words", among, []string{"a", "--name", "n", "b", "--count=3", "--on"}, got{name: "n", count: 3, on: true, verbose: false, words: []string{"a", "b"}}, nil},
		{"a value that begins with a dash", among, []string{"--name", "--on"}, got{name: "--on", count: 0, on: false, verbose: false, words: nil}, nil},
		{"after -- every word is plain", among, []string{"--on", "--", "--name", "-x"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"--name", "-x"}}, nil},
		{"- is a plain word", among, []string{"-"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"-"}}, nil},
		{"two names, given again", among, []string{"-v", "--verbose"}, got{name: "", count: 0, on: false, verbose: true, words: nil}, nil},
		{"a choice", args.Of(way), []string{"--down"}, got{name: "down", count: 0, on: false, verbose: false, words: nil}, nil},
		{"two of a choice", args.Of(way), []string{"--down", "--up"}, none, args.Error{Reason: args.Twice, Word: "--up"}},
		{"unknown", among, []string{"--nope"}, none, args.Error{Reason: args.Unknown, Word: "--nope"}},
		{"unknown, short", among, []string{"-x"}, none, args.Error{Reason: args.Unknown, Word: "-x"}},
		{"a value on a switch", among, []string{"--on=1"}, none, args.Error{Reason: args.Unknown, Word: "--on=1"}},
		{"twice", among, []string{"--name=a", "--name", "b"}, none, args.Error{Reason: args.Twice, Word: "--name"}},
		{"no value", among, []string{"--name"}, none, args.Error{Reason: args.NoValue, Word: "--name"}},
		{"blank", among, []string{"--name= "}, none, args.Error{Reason: args.BadValue, Word: "--name"}},
		{"not a number", among, []string{"--count", "x"}, none, args.Error{Reason: args.BadValue, Word: "--count"}},
		{"out of range", among, []string{"--count", "10"}, none, args.Error{Reason: args.BadValue, Word: "--count"}},
		{"one word", args.Of(on, args.One(func(g *got) *string { return &g.name })), []string{"a", "--on"}, got{name: "a", count: 0, on: true, verbose: false, words: nil}, nil},
		{"one word, empty", args.Of(args.One(func(g *got) *string { return &g.name })), []string{""}, none, args.Error{Reason: args.Words, Word: ""}},
		{"one word, two given", args.Of(args.One(func(g *got) *string { return &g.name })), []string{"a", "b"}, none, args.Error{Reason: args.Words, Word: ""}},
		{"no word taken", args.Of(on), []string{"a"}, none, args.Error{Reason: args.Words, Word: ""}},
		{"the tail keeps its flags", args.Of(on, args.Tail(list)), []string{"--on", "ls", "--on", "--", "-x"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"ls", "--on", "--", "-x"}}, nil},
		{"the tail after --", args.Of(on, args.Tail(list)), []string{"--", "--on"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"--on"}}, nil},
		{"an unknown flag before the tail", args.Of(on, args.Tail(list)), []string{"-x", "ls"}, none, args.Error{Reason: args.Unknown, Word: "-x"}},
		{"verbatim", args.Of(on, args.Verbatim(list)), []string{"--on", "-x", "--on"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"-x", "--on"}}, nil},
		{"verbatim keeps --", args.Of(on, args.Verbatim(list)), []string{"--", "a"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"--", "a"}}, nil},
	} {
		g, err := tc.spec.Parse(tc.argv)
		if err != tc.err {
			t.Errorf("%s: err = %v, want %v", tc.title, err, tc.err)
			continue
		}
		if err == nil && !reflect.DeepEqual(g, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.title, g, tc.want)
		}
	}
}

// What argv leaves out keeps the value it had, also when a later argument is
// wrong.
func TestParseInto(t *testing.T) {
	g := got{name: "default", count: 5, on: false, verbose: false, words: nil}
	if err := args.Of(name, count, on).ParseInto(&g, []string{"--on", "--nope"}); err == nil {
		t.Fatal("no error")
	}
	if want := (got{name: "default", count: 5, on: true, verbose: false, words: nil}); !reflect.DeepEqual(g, want) {
		t.Errorf("got %+v, want %+v", g, want)
	}
}
