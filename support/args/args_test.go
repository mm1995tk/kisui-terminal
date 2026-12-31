package args

import (
	"reflect"
	"testing"
)

type got struct {
	name    string
	count   int
	on      bool
	verbose bool
	words   []string
}

var (
	name    = Text("--name", func(g *got) *string { return &g.name })
	count   = Int("--count", func(g *got) *int { return &g.count }, 1, 9)
	on      = Switch(func(g *got) *bool { return &g.on }, "--on")
	verbose = Switch(func(g *got) *bool { return &g.verbose }, "-v", "--verbose").Repeatable()
	way     = Choice(func(g *got) *string { return &g.name }, "--up", "--down")
	list    = func(g *got) *[]string { return &g.words }
)

// none is what a mistake gives; it is not looked at.
var none = got{name: "", count: 0, on: false, verbose: false, words: nil}

func TestParse(t *testing.T) {
	among := Of(name, count, on, verbose, All(list))
	for _, tc := range []struct {
		title string
		spec  Spec[got]
		argv  []string
		want  got
		err   error
	}{
		{"flags among the words", among, []string{"a", "--name", "n", "b", "--count=3", "--on"}, got{name: "n", count: 3, on: true, verbose: false, words: []string{"a", "b"}}, nil},
		{"a value that begins with a dash", among, []string{"--name", "--on"}, got{name: "--on", count: 0, on: false, verbose: false, words: nil}, nil},
		{"after -- every word is plain", among, []string{"--on", "--", "--name", "-x"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"--name", "-x"}}, nil},
		{"- is a plain word", among, []string{"-"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"-"}}, nil},
		{"two names, given again", among, []string{"-v", "--verbose"}, got{name: "", count: 0, on: false, verbose: true, words: nil}, nil},
		{"a choice", Of(way), []string{"--down"}, got{name: "down", count: 0, on: false, verbose: false, words: nil}, nil},
		{"two of a choice", Of(way), []string{"--down", "--up"}, none, Error{Reason: Twice, Word: "--up"}},
		{"unknown", among, []string{"--nope"}, none, Error{Reason: Unknown, Word: "--nope"}},
		{"unknown, short", among, []string{"-x"}, none, Error{Reason: Unknown, Word: "-x"}},
		{"a value on a switch", among, []string{"--on=1"}, none, Error{Reason: Unknown, Word: "--on=1"}},
		{"twice", among, []string{"--name=a", "--name", "b"}, none, Error{Reason: Twice, Word: "--name"}},
		{"no value", among, []string{"--name"}, none, Error{Reason: NoValue, Word: "--name"}},
		{"blank", among, []string{"--name= "}, none, Error{Reason: BadValue, Word: "--name"}},
		{"not a number", among, []string{"--count", "x"}, none, Error{Reason: BadValue, Word: "--count"}},
		{"out of range", among, []string{"--count", "10"}, none, Error{Reason: BadValue, Word: "--count"}},
		{"one word", Of(on, One(func(g *got) *string { return &g.name })), []string{"a", "--on"}, got{name: "a", count: 0, on: true, verbose: false, words: nil}, nil},
		{"one word, empty", Of(One(func(g *got) *string { return &g.name })), []string{""}, none, Error{Reason: Words, Word: ""}},
		{"one word, two given", Of(One(func(g *got) *string { return &g.name })), []string{"a", "b"}, none, Error{Reason: Words, Word: ""}},
		{"no word taken", Of(on), []string{"a"}, none, Error{Reason: Words, Word: ""}},
		{"the tail keeps its flags", Of(on, Tail(list)), []string{"--on", "ls", "--on", "--", "-x"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"ls", "--on", "--", "-x"}}, nil},
		{"the tail after --", Of(on, Tail(list)), []string{"--", "--on"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"--on"}}, nil},
		{"an unknown flag before the tail", Of(on, Tail(list)), []string{"-x", "ls"}, none, Error{Reason: Unknown, Word: "-x"}},
		{"verbatim", Of(on, Verbatim(list)), []string{"--on", "-x", "--on"}, got{name: "", count: 0, on: true, verbose: false, words: []string{"-x", "--on"}}, nil},
		{"verbatim keeps --", Of(on, Verbatim(list)), []string{"--", "a"}, got{name: "", count: 0, on: false, verbose: false, words: []string{"--", "a"}}, nil},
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
	if err := Of(name, count, on).ParseInto(&g, []string{"--on", "--nope"}); err == nil {
		t.Fatal("no error")
	}
	if want := (got{name: "default", count: 5, on: true, verbose: false, words: nil}); !reflect.DeepEqual(g, want) {
		t.Errorf("got %+v, want %+v", g, want)
	}
}
