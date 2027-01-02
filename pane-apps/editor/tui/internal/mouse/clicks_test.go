package mouse_test

import (
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/mouse"
)

func TestClickCounter(t *testing.T) {
	c, now := mouse.ClickCounter{}, time.Unix(1000, 0)
	for _, press := range []struct {
		name string
		x, y int
		gap  time.Duration
		want int
	}{
		{name: "the first press", x: 3, y: 4, gap: 0, want: 1},
		{name: "the second press", x: 3, y: 4, gap: 399 * time.Millisecond, want: 2},
		{name: "the third press starts over", x: 3, y: 4, gap: 10 * time.Millisecond, want: 1},
		{name: "another cell", x: 5, y: 4, gap: 10 * time.Millisecond, want: 1},
		{name: "another row", x: 5, y: 5, gap: 10 * time.Millisecond, want: 1},
		{name: "too late", x: 5, y: 5, gap: 400 * time.Millisecond, want: 1},
		{name: "after the late one", x: 5, y: 5, gap: 10 * time.Millisecond, want: 2},
	} {
		now = now.Add(press.gap)
		if got := c.Count(press.x, press.y, now); got != press.want {
			t.Errorf("%s = %d, want %d", press.name, got, press.want)
		}
	}
}
