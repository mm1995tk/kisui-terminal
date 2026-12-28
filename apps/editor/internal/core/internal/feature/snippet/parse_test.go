package snippet

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in    string
		text  string
		stops []stop
	}{
		{in: "Printf(${1:format}, ${2:a...})", text: "Printf(format, a...)", stops: []stop{{n: 1, start: 7, end: 13}, {n: 2, start: 15, end: 19}}},
		{in: "f($1)$0", text: "f()", stops: []stop{{n: 1, start: 2, end: 2}, {n: 0, start: 3, end: 3}}},
		{in: "${1|a,b|} x", text: "a x", stops: []stop{{n: 1, start: 0, end: 1}}},
		{in: `\$1 \} ${1:x}`, text: "$1 } x", stops: []stop{{n: 1, start: 5, end: 6}}},
		{in: "${1:a ${2:b}}", text: "a b", stops: []stop{{n: 2, start: 2, end: 3}, {n: 1, start: 0, end: 3}}},
		{in: "${TM_FILENAME:x}$HOME", text: "x", stops: nil},
	}
	for _, c := range cases {
		text, stops := parse(c.in)
		if text != c.text || !reflect.DeepEqual(stops, c.stops) {
			t.Errorf("%q: got %q %v, want %q %v", c.in, text, stops, c.text, c.stops)
		}
	}
}
