package editor

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"

// \ shows the line numbers the other way (absolute or relative, the opposite
// of editor.line-number), so both are at hand without two columns:
//   - When the terminal reports key releases (kitty keyboard protocol), only
//     while the key is held. Another key also ends it, as a release may not
//     come once that key leaves the mode where releases are asked for.
//   - Otherwise each press switches between the two.

const lineFlipKey = '\\'

func (a *State) flipLineNumbers() {
	if !a.releases {
		a.LineFlip = !a.LineFlip
		return
	}
	a.LineFlip = true // a repeat while held changes nothing
}

// lineFlipOtherKey ends the flip when a key other than \ is pressed while
// the terminal reports key releases.
func (a *State) lineFlipOtherKey(msg keys.Key) {
	if a.releases && msg.Code != lineFlipKey {
		a.LineFlip = false
	}
}

// lineFlipRelease ends the flip when \ is let go.
func (a *State) lineFlipRelease(msg keys.Key) {
	if msg.Code == lineFlipKey {
		a.LineFlip = false
	}
}

// relativeLineNumbers reports whether line numbers count from the cursor line.
func (a *State) relativeLineNumbers() bool {
	return (a.Cfg.Editor.LineNumber == "relative") != a.LineFlip
}
