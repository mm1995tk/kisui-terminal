// Package contextrule is the rule of the values of the Workspace context: the
// form a URL, a path, a title and a name must have to be saved, shown to the
// person who allows an addition, and printed by "kisui workspace context".
//
// The rule says which characters are allowed (it does not list the ones that
// are not): a letter, a mark, a number, punctuation or a symbol of Unicode
// that is drawn (allowed.json has the ranges; app/core/contextrule/gen builds
// them, with blank.tsv), and U+0020 as the only space, never two in a row
// and never at the start or the end. A control character, a format character
// (a zero width character, a character that changes the direction of the
// text), another space, a line separator, a private use or an unassigned
// code point is in no range, so it is refused without being named here.
//
// The same rule is written three times: here for kisui, in
// app/desktop/src/features/workspace_context/shape.ts for the window, and in
// app/desktop/native/src/context_rule.rs for the native side (which also fixes
// a value into its form). The three are tested with the same table,
// cases.json; the window and the native side keep a copy of the ranges, and their
// tests compare the copies with allowed.json.
package contextrule

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

//go:embed allowed.json
var allowedJSON []byte

type span struct{ lo, hi rune }

type rule struct {
	allowed                                    []span
	urlBytes, pathBytes, titleChars, nameBytes int
}

var load = sync.OnceValue(func() rule {
	var f struct {
		Allowed []string `json:"allowed"`
		Limits  struct {
			URLBytes   int `json:"urlBytes"`
			PathBytes  int `json:"pathBytes"`
			TitleChars int `json:"titleChars"`
			NameBytes  int `json:"nameBytes"`
		} `json:"limits"`
	}
	// allowed.json is in the binary, and the tests read it: it cannot fail here
	if err := json.Unmarshal(allowedJSON, &f); err != nil {
		panic("contextrule: allowed.json: " + err.Error())
	}
	r := rule{
		urlBytes:   f.Limits.URLBytes,
		pathBytes:  f.Limits.PathBytes,
		titleChars: f.Limits.TitleChars,
		nameBytes:  f.Limits.NameBytes,
		allowed:    nil,
	}
	for _, s := range f.Allowed {
		lo, hi, _ := strings.Cut(s, "-")
		a, err1 := strconv.ParseUint(lo, 16, 32)
		b, err2 := strconv.ParseUint(hi, 16, 32)
		if err1 != nil || err2 != nil {
			panic("contextrule: allowed.json: bad range " + s)
		}
		r.allowed = append(r.allowed, span{rune(a), rune(b)})
	}
	return r
})

// allowedChar reports whether c is in the ranges of allowed.json.
func allowedChar(c rune) bool {
	a := load().allowed
	i := sort.Search(len(a), func(i int) bool { return a[i].hi >= c })
	return i < len(a) && a[i].lo <= c
}

func emojiSelector(c rune) bool { return c == 0xFE0E || c == 0xFE0F }

// text reports whether s is made of allowed characters and single U+0020
// between them (none at the start or the end). Three characters that emoji
// need are allowed in one place each, though they are in no range: the
// selectors of text or emoji presentation (U+FE0E, U+FE0F) right after an
// allowed character, and the zero width joiner (U+200D) right after an
// allowed character or after such a selector.
func text(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	rs := []rune(s)
	at := func(i int) bool { return i >= 0 && allowedChar(rs[i]) }
	for i, c := range rs {
		switch {
		case c == ' ':
			if i == 0 || i == len(rs)-1 || rs[i-1] == ' ' {
				return false
			}
		case emojiSelector(c):
			if !at(i - 1) {
				return false
			}
		case c == 0x200D:
			if !at(i-1) && !(i >= 2 && emojiSelector(rs[i-1]) && at(i-2)) {
				return false
			}
		case !allowedChar(c):
			return false
		}
	}
	return true
}

// ValidTitle reports whether s has the form of a title ("" is no title).
func ValidTitle(s string) bool {
	return text(s) && utf8.RuneCountInString(s) <= load().titleChars
}

// ValidName reports whether s has the form of a name that is shown: a
// machine, a terminal tab, a workspace ("" has the form; the caller says
// whether a name may be empty).
func ValidName(s string) bool {
	return text(s) && len(s) <= load().nameBytes
}

// ValidPath reports whether s has the form of a path: absolute, or "~" or
// "~/...", of allowed characters and single spaces, with no space at the end.
func ValidPath(s string) bool {
	return (strings.HasPrefix(s, "/") || s == "~" || strings.HasPrefix(s, "~/")) &&
		text(s) && len(s) <= load().pathBytes
}

// ValidURL reports whether s has the form of a URL as far as the characters
// say: only visible ASCII (U+0021 to U+007E), "http://" or "https://" in
// lower case, then a host part (up to the next "/", "?", "#" or "\") that is
// not empty and has no "@" (no user name or password). Whether s is also what
// a URL parser writes back (the href) is checked by the native side, which
// saves it; kisui has no parser that answers as the native side's does.
func ValidURL(s string) bool {
	if len(s) > load().urlBytes {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7E {
			return false
		}
	}
	rest, ok := strings.CutPrefix(s, "https://")
	if !ok {
		if rest, ok = strings.CutPrefix(s, "http://"); !ok {
			return false
		}
	}
	host := rest
	if i := strings.IndexAny(rest, `/?#\`); i >= 0 {
		host = rest[:i]
	}
	return host != "" && !strings.Contains(host, "@")
}
