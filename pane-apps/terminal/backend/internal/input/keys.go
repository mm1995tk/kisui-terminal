package input

import (
	"fmt"
	"strings"
)

// Keys は、どれも知っていると確かめたキーの並び。
type Keys struct{ seqs []sequence }

// sequence は、ターミナルが 1 つのキーで送るバイト列。
type sequence struct {
	normal string
	app    string // カーソルキーのアプリケーションモード（DECCKM）で送るもの。空なら normal と同じ
}

// NewKeys は、キーの名前 names を確かめる。1 つでも知らない名前があれば断る。
func NewKeys(names []string) (Keys, error) {
	if len(names) == 0 {
		return Keys{}, ErrNoKeys
	}
	if len(names) > MaxKeys {
		return Keys{}, fmt.Errorf("%w (at most %d at a time)", ErrTooManyKeys, MaxKeys)
	}
	seqs := make([]sequence, 0, len(names))
	for _, n := range names {
		s, ok := find(n)
		if !ok {
			return Keys{}, fmt.Errorf("%w: %q (known keys: %s)", ErrUnknownKey, n, KnownKeys())
		}
		seqs = append(seqs, s)
	}
	return Keys{seqs: seqs}, nil
}

// Chunks は、キーを押すバイト列を、順に返す（間に Gap を置いて書く）。appCursor は、カーソルキーのアプリケーションモード。
func (k Keys) Chunks(appCursor bool) [][]byte {
	chunks := make([][]byte, 0, len(k.seqs))
	for _, s := range k.seqs {
		b := s.normal
		if appCursor && s.app != "" {
			b = s.app
		}
		chunks = append(chunks, []byte(b))
	}
	return chunks
}

type key struct {
	name string
	seq  sequence
}

// namedKeys は、f1-f12 と ctrl+a-ctrl+z のほかの、名前のあるキー。KnownKeys はこの順に並べる。
var namedKeys = []key{
	fixed("enter", "\r"), fixed("tab", "\t"), fixed("shift+tab", "\x1b[Z"), fixed("esc", "\x1b"), fixed("backspace", "\x7f"),
	fixed("delete", "\x1b[3~"), fixed("insert", "\x1b[2~"), fixed("space", " "),
	cursor("up", "A"), cursor("down", "B"), cursor("left", "D"), cursor("right", "C"), cursor("home", "H"), cursor("end", "F"),
	fixed("pageup", "\x1b[5~"), fixed("pagedown", "\x1b[6~"),
}

// controlKeys は、ctrl+a-ctrl+z のほかの、Ctrl を押しながら押すキー。
var controlKeys = []key{fixed("ctrl+space", "\x00"), fixed(`ctrl+\`, "\x1c"), fixed("ctrl+]", "\x1d")}

// functionKeys は、f1-f12 のバイト列。
var functionKeys = [12]string{
	"\x1bOP", "\x1bOQ", "\x1bOR", "\x1bOS", "\x1b[15~", "\x1b[17~", "\x1b[18~", "\x1b[19~", "\x1b[20~", "\x1b[21~", "\x1b[23~", "\x1b[24~",
}

// keyAliases は、同じキーの別の書き方。
var keyAliases = map[string]string{"escape": "esc", "return": "enter", "bs": "backspace", "del": "delete", "pgup": "pageup", "pgdn": "pagedown"}

// fixed は、モードによらず seq を送るキー。
func fixed(name, seq string) key { return key{name: name, seq: sequence{normal: seq, app: ""}} }

// cursor は、アプリケーションモードで送り方が変わるキー。final は最後の文字。
func cursor(name, final string) key {
	return key{name: name, seq: sequence{normal: "\x1b[" + final, app: "\x1bO" + final}}
}

// keySequences は、名前（別の書き方のほか）からバイト列を引く表。
var keySequences = func() map[string]sequence {
	m := map[string]sequence{}
	for _, ks := range [][]key{namedKeys, controlKeys} {
		for _, k := range ks {
			m[k.name] = k.seq
		}
	}
	for i, s := range functionKeys {
		m[fmt.Sprintf("f%d", i+1)] = sequence{normal: s, app: ""}
	}
	for c := 'a'; c <= 'z'; c++ {
		m["ctrl+"+string(c)] = sequence{normal: string(c - 'a' + 1), app: ""}
	}
	return m
}()

// find は、キーの名前（大文字小文字は問わない）のバイト列。知らない名前なら false。
func find(name string) (sequence, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if a, ok := keyAliases[n]; ok {
		n = a
	}
	s, ok := keySequences[n]
	return s, ok
}

// KnownKeys は、知っているキーの一覧（断るときと、使い方に出す）。
func KnownKeys() string {
	var names []string
	for _, k := range namedKeys {
		names = append(names, k.name)
	}
	names = append(names, "f1-f12", "ctrl+a-ctrl+z")
	for _, k := range controlKeys {
		names = append(names, k.name)
	}
	return strings.Join(names, ", ")
}
