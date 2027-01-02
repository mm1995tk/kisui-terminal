package state

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"

// \ shows the line numbers the other way (absolute or relative, the opposite
// of editor.line-number), so both are at hand without two columns:
//   - When the terminal reports key releases (kitty keyboard protocol), only
//     while the key is held. Another key also ends it, as a release may not
//     come once that key leaves the mode where releases are asked for.
//   - Otherwise each press switches between the two.

const lineFlipKey = '\\'

// lineFlip is the line numbers shown the other way.
type lineFlip struct{ on bool }

// press is \ being pressed. releases says that the terminal reports key releases.
func (f *lineFlip) press(releases bool) {
	if !releases {
		f.on = !f.on
		return
	}
	f.on = true // a repeat while held changes nothing
}

// otherKey ends the flip when a key other than \ is pressed while
// the terminal reports key releases.
func (f *lineFlip) otherKey(msg keys.Key, releases bool) {
	if releases && msg.Code != lineFlipKey {
		f.on = false
	}
}

// released ends the flip when \ is let go.
func (f *lineFlip) released(msg keys.Key) {
	if msg.Code == lineFlipKey {
		f.on = false
	}
}

// relative reports whether line numbers count from the cursor line. setting is
// editor.line-number.
func (f *lineFlip) relative(setting string) bool { return (setting == "relative") != f.on }
