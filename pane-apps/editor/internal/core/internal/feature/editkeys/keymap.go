package editkeys

import (
	"fmt"
	"maps"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// binding is what a key does: a named command or a ":" command line.
type binding struct {
	name string // of a command: one of commands, or of those the editor has besides
	ex   string // ":" command without the colon
}

// keymap is the effective keymap of the three modes.
type keymap struct {
	normal, sel, insert map[string]binding
}

// Bind sets what the keys do: config.toml's [keys.*] over the defaults. isLeaf
// tells the names of the commands the editor has besides those here. An
// unknown command name or an unreadable key is reported in the warnings and
// skipped, so the key keeps its default.
func (s *State) Bind(k settings.Keys, isLeaf func(name string) bool) (warnings []msg.Msg) {
	normal := map[string]binding{}
	for key, name := range defaultKeys {
		normal[key] = binding{name: name, ex: ""}
	}
	overlay := func(dst map[string]binding, section string, src map[string]string) {
		keys := make([]string, 0, len(src))
		for key := range src {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			val := src[key]
			norm, ok := normalizeKey(key)
			if !ok {
				warnings = append(warnings, msg.T2(dict.Dict.ConfigBadKey, section, key))
				continue
			}
			switch {
			case strings.HasPrefix(val, ":"):
				if strings.TrimSpace(val[1:]) == "" {
					warnings = append(warnings, msg.T3(dict.Dict.ConfigUnknownCommand, section, key, val))
					continue
				}
				dst[norm] = binding{ex: strings.TrimSpace(val[1:]), name: ""}
			default:
				if !IsCommand(val) && !isLeaf(val) {
					warnings = append(warnings, msg.T3(dict.Dict.ConfigUnknownCommand, section, key, val))
					continue
				}
				dst[norm] = binding{name: val, ex: ""}
			}
		}
	}
	overlay(normal, "keys.normal", k.Normal)
	sel := maps.Clone(normal)
	overlay(sel, "keys.select", k.Select)
	insert := map[string]binding{}
	overlay(insert, "keys.insert", k.Insert)
	s.keymap = keymap{normal: normal, sel: sel, insert: insert}
	return warnings
}

// WithoutText reports whether key may run while the text it would act on is not
// shown (the Markdown preview fills the editor area): scrolling, counts, the
// leader and command line, and ctrl chords. Anything else would edit a buffer
// that is not visible.
func (s *State) WithoutText(key string) bool {
	if s.pending != "" {
		return s.pending == "g"
	}
	if bd, ok := s.keymap.normal[key]; ok && bd.isLeaf() {
		return true // the leaf checks its own conditions, so a hidden buffer is not edited
	}
	switch key {
	case "j", "k", "up", "down", "G", "g", "pgup", "pgdown", "esc", ":", "space":
		return true
	}
	if isDigit(key) {
		return true
	}
	return strings.HasPrefix(key, "ctrl+")
}

func isDigit(key string) bool { return len(key) == 1 && key[0] >= '0' && key[0] <= '9' }

// isLeaf reports whether bd is a command that the editor has besides those here.
func (bd binding) isLeaf() bool { return bd.ex == "" && !IsCommand(bd.name) }

// run runs the command or ":" command a key is bound to.
func (s *State) run(bd binding, on Shown, ext bool, count int, hadCount bool) []Outcome {
	switch {
	case bd.ex != "":
		return []Outcome{Ex{Line: bd.ex}}
	case bd.isLeaf():
		return []Outcome{Leaf{Name: bd.name}}
	}
	cmd := commands[bd.name]
	if cmd.edits && on.Buf.Refuse() {
		return nil
	}
	c := ctx{Shown: on, ext: ext, count: count, hadCount: hadCount}
	var outs []Outcome
	if cmd.multi {
		on.Buf.ForEachCursor(func() { outs = append(outs, cmd.run(s, &c)...) })
	} else {
		outs = cmd.run(s, &c)
	}
	if picks(bd.name) || s.mode == Select {
		s.Pick(on.Buf)
	}
	if insertCommands[bd.name] && s.mode == Insert && s.dot.play == nil {
		rec := insertRecord{bd: bd, count: count, hadCount: hadCount, steps: nil}
		s.dot.rec = &rec
	}
	return outs
}

// normalizeKey turns a Helix key name ("C-s", "A-x", "S-tab", "ret")
// into the string Key.String gives for that key.
func normalizeKey(s string) (string, bool) {
	parts := strings.Split(s, "-")
	var ctrl, alt, shift bool
	for _, m := range parts[:len(parts)-1] {
		switch m {
		case "C":
			ctrl = true
		case "A":
			alt = true
		case "S":
			shift = true
		default:
			return "", false
		}
	}
	name := parts[len(parts)-1]
	if name == "" {
		return "", false
	}
	if utf8.RuneCountInString(name) == 1 {
		r, _ := utf8.DecodeRuneInString(name)
		if shift && unicode.IsLower(r) {
			name, shift = string(unicode.ToUpper(r)), false
		}
	} else {
		switch name {
		case "ret", "enter":
			name = "enter"
		case "space", "tab", "esc", "backspace", "left", "right", "up", "down", "home", "end":
		case "del":
			name = "delete"
		case "ins":
			name = "insert"
		case "pageup":
			name = "pgup"
		case "pagedown":
			name = "pgdown"
		case "minus":
			name = "-"
		case "lt":
			name = "<"
		case "gt":
			name = ">"
		case "plus":
			name = "+"
		case "semicolon":
			name = ";"
		case "percent":
			name = "%"
		default:
			var n int
			if _, err := fmt.Sscanf(name, "F%d", &n); err != nil || n < 1 || n > 12 || fmt.Sprintf("F%d", n) != name {
				return "", false
			}
			name = strings.ToLower(name)
		}
	}
	var sb strings.Builder
	if ctrl {
		sb.WriteString("ctrl+")
	}
	if alt {
		sb.WriteString("alt+")
	}
	if shift {
		sb.WriteString("shift+")
	}
	sb.WriteString(name)
	return sb.String(), true
}
