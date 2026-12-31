package config

import (
	"fmt"
	"strings"
)

// lineIndex maps the keys of a TOML source to their lines. It reads the source
// line by line, which is enough to point at a key: the decoder keeps the
// positions to itself, and gives them only for syntax errors.
type lineIndex struct {
	lines map[string]int
}

const pathSep = "\x00"

func (ix *lineIndex) find(path []string) int {
	for n := len(path); n > 0; n-- {
		if l, ok := ix.lines[strings.Join(path[:n], pathSep)]; ok {
			return l
		}
	}
	return 0
}

func (ix *lineIndex) set(path []string, line int) {
	k := strings.Join(path, pathSep)
	if _, ok := ix.lines[k]; !ok {
		ix.lines[k] = line
	}
}

func indexLines(text string) *lineIndex {
	ix := &lineIndex{lines: map[string]int{}}
	// arrays counts the [[x]] headers seen, to number the items: language[1].
	arrays := map[string]int{}
	// resolve puts the index of the latest item after each array of tables in
	// the path, so `[language.indent]` after the second [[language]] is
	// language[1].indent.
	resolve := func(segs []string) []string {
		out := make([]string, 0, len(segs)+1)
		for i, s := range segs {
			out = append(out, s)
			if n, ok := arrays[strings.Join(segs[:i+1], pathSep)]; ok {
				out = append(out, fmt.Sprintf("[%d]", n-1))
			}
		}
		return out
	}
	var decl []string // the table the next keys belong to, as written
	for i, line := range strings.Split(text, "\n") {
		no := i + 1
		s := strings.TrimSpace(line)
		switch {
		case s == "" || s[0] == '#':
			continue
		case strings.HasPrefix(s, "[["):
			end := strings.Index(s, "]]")
			if end < 0 {
				continue
			}
			segs, _ := parseKey(s[2:end])
			arrays[strings.Join(segs, pathSep)]++
			decl = segs
			ix.set(resolve(decl), no)
		case s[0] == '[':
			end := strings.IndexByte(s, ']')
			if end < 0 {
				continue
			}
			segs, _ := parseKey(s[1:end])
			decl = segs
			ix.set(resolve(decl), no)
		default:
			segs, ok := parseKeyBeforeEquals(s)
			if !ok {
				continue
			}
			full := append(append([]string{}, decl...), segs...)
			ix.set(resolve(full), no)
		}
	}
	return ix
}

// parseKeyBeforeEquals reads the (dotted) key at the start of a line that has
// `key = value`.
func parseKeyBeforeEquals(s string) ([]string, bool) {
	segs, rest := parseKey(s)
	if len(segs) == 0 {
		return nil, false
	}
	rest = strings.TrimSpace(rest)
	if !strings.HasPrefix(rest, "=") {
		return nil, false
	}
	return segs, true
}

// parseKey reads a dotted key (bare or quoted parts) from the start of s and
// returns its parts and what follows it.
func parseKey(s string) ([]string, string) {
	var segs []string
	for {
		s = strings.TrimLeft(s, " \t")
		if s == "" {
			return segs, ""
		}
		var part string
		switch s[0] {
		case '"':
			end := 1
			for end < len(s) && s[end] != '"' {
				if s[end] == '\\' {
					end++
				}
				end++
			}
			if end >= len(s) {
				return nil, ""
			}
			part, s = s[1:end], s[end+1:]
		case '\'':
			end := strings.IndexByte(s[1:], '\'')
			if end < 0 {
				return nil, ""
			}
			part, s = s[1:1+end], s[end+2:]
		default:
			end := 0
			for end < len(s) && isBare(s[end]) {
				end++
			}
			if end == 0 {
				return nil, ""
			}
			part, s = s[:end], s[end:]
		}
		segs = append(segs, part)
		t := strings.TrimLeft(s, " \t")
		if !strings.HasPrefix(t, ".") {
			return segs, s
		}
		s = t[1:]
	}
}

func isBare(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}
