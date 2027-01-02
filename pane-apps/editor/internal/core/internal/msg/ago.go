package msg

import (
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Ago is how long ago t was, or the date when it is long ago.
func Ago(t time.Time) Msg {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return S("")
	case d < time.Minute:
		return T(dict.Dict.JustNow)
	case d < time.Hour:
		return T1(dict.Dict.MinutesAgo, int(d.Minutes()))
	case d < 24*time.Hour:
		return T1(dict.Dict.HoursAgo, int(d.Hours()))
	case d < 30*24*time.Hour:
		return T1(dict.Dict.DaysAgo, int(d.Hours()/24))
	}
	return S(t.Local().Format("2006-01-02"))
}
