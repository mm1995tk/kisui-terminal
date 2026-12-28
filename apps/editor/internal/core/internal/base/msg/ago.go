package msg

import "time"

// Ago is how long ago t was, or the date when it is long ago.
func Ago(t time.Time) Msg {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return Msg{Key: "", Args: nil}
	case d < time.Minute:
		return T("rv.justnow")
	case d < time.Hour:
		return T("rv.minago", int(d.Minutes()))
	case d < 24*time.Hour:
		return T("rv.hourago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return T("rv.dayago", int(d.Hours()/24))
	}
	return S(t.Local().Format("2006-01-02"))
}
