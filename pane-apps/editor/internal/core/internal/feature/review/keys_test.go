package review_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The keys of a card are those that its thread allows.
func TestKeysOfCard(t *testing.T) {
	labels := func(change func(s *review.State)) []string {
		th := thread("T", head(5), "x")
		s := reviewing(th)
		s.OpenCard(th, "a.go")
		change(s)
		var out []string
		for _, it := range review.Keys.Items(s) {
			if slices.Contains([]string{"r", "x", "s"}, it.Key) {
				out = append(out, it.Key+" "+it.Label(dict.Current()))
			}
		}
		return out
	}
	d := dict.Current()
	for _, c := range []struct {
		what   string
		change func(s *review.State)
		want   []string
	}{
		{what: "open", change: func(*review.State) {}, want: []string{"r " + d.KeyCardReply(), "x " + d.KeyCardResolve()}},
		{what: "resolved", change: func(s *review.State) { s.Card().Thread().Resolved = true }, want: []string{"r " + d.KeyCardReply(), "x " + d.KeyCardReopen()}},
		{what: "not sent", change: func(s *review.State) { s.Card().Thread().Pending = true }, want: []string{"r " + d.KeyCardEdit(), "x " + d.KeyCardDelete()}},
	} {
		if got := labels(c.change); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}
