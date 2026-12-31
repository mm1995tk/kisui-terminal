package search

import (
	"reflect"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
)

func TestParseGrepArgs(t *testing.T) {
	def := settings.Search{Exclude: []string{"vendor/**"}, Include: nil}
	q, inc, exc := parseGrepArgs("-x *.lock,dist/** --include=*.go foo bar", def)
	if q != "foo bar" {
		t.Fatalf("query = %q", q)
	}
	if !reflect.DeepEqual(inc, []string{"*.go"}) {
		t.Fatalf("include = %v", inc)
	}
	if !reflect.DeepEqual(exc, []string{"vendor/**", "*.lock", "dist/**"}) {
		t.Fatalf("exclude = %v", exc)
	}
	if q, _, _ := parseGrepArgs("-foo", settings.Search{Exclude: nil, Include: nil}); q != "-foo" {
		t.Fatalf("unknown flag query = %q", q)
	}
}

func TestParseGrepArgsQuotes(t *testing.T) {
	q, inc, exc := parseGrepArgs(`-x '*.lock,"dist/**"' -i "*.go" foo`, settings.Search{Exclude: nil, Include: nil})
	if q != "foo" || !reflect.DeepEqual(inc, []string{"*.go"}) || !reflect.DeepEqual(exc, []string{"*.lock", "dist/**"}) {
		t.Fatalf("q=%q inc=%v exc=%v", q, inc, exc)
	}
}
