// Package args reads the arguments of a command from a declaration of them: a
// list of parts, each of which says which flag (or which plain words) it takes
// and where the value goes in the struct T of the command.
//
//	var readArgs = args.Of(
//		args.Text("--machine", func(r *read) *string { return &r.machine }),
//		args.Int("--lines", func(r *read) *int { return &r.lines }, 0, math.MaxInt),
//		args.One(func(r *read) *string { return &r.target }),
//	)
//
// The package holds how arguments are read, and nothing about a command: the
// names of the flags, the defaults, the rules between two flags and every
// sentence stay with the command. Both kisui-terminal and shijimi-editor use it.
//
// A flag may stand anywhere among the plain words, and comes once. A flag with a
// value is written "--flag value" or "--flag=value". After "--" every word is a
// plain word, and so is "-" alone.
package args

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Reason is why arguments cannot be read.
type Reason int

const (
	// Unknown is a flag that no part takes, or a value on a flag without one.
	Unknown Reason = iota
	// Twice is a flag that is given again.
	Twice
	// NoValue is a flag at the end that needs a value.
	NoValue
	// BadValue is a value the part does not take.
	BadValue
	// Words is a number of plain words that the command does not take.
	Words
)

// Error says what is wrong with the arguments. It is not a text for a person:
// the command has the sentence.
type Error struct {
	Reason Reason
	// Word is the flag, as it was written. It is "" for Words.
	Word string
}

// Error is for a developer.
func (e Error) Error() string {
	switch e.Reason {
	case Unknown:
		return "unknown flag " + e.Word
	case Twice:
		return "flag given twice: " + e.Word
	case NoValue:
		return "no value for " + e.Word
	case BadValue:
		return "bad value for " + e.Word
	case Words:
		return "wrong number of words"
	}
	return e.Word
}

// where is which words are the plain ones.
type where int

const (
	// among: the words between the flags too.
	among where = iota
	// tail: every word from the first plain one, flags or not.
	tail
	// verbatim: every word from the first one that is not a flag of the
	// command, "--" and unknown flags too.
	verbatim
)

// Part is one flag, or the plain words, of the arguments that fill a T.
type Part[T any] struct {
	// flags are the names of the flag; none for the plain words.
	flags []string
	// takesValue is whether the flag has a value.
	takesValue bool
	// repeatable is whether the flag may be given again.
	repeatable bool
	// set puts flag, as it was written, and its value ("" for one without) into t.
	set func(t *T, flag, value string) error
	// where and words are for the plain words: words puts them into t.
	where where
	words func(t *T, words []string) error
}

var (
	errValue = errors.New("bad value")
	errWords = errors.New("wrong number of words")
)

// With is a flag with a value, which set puts into t. An error of set makes the
// arguments wrong (BadValue).
func With[T any](flag string, set func(t *T, value string) error) Part[T] {
	return Part[T]{
		flags:      []string{flag},
		takesValue: true,
		repeatable: false,
		set:        func(t *T, _, value string) error { return set(t, value) },
		where:      among,
		words:      nil,
	}
}

// Value is a flag with a value, which read turns into a V. An error of read
// makes the arguments wrong (BadValue).
func Value[T, V any](flag string, at func(*T) *V, read func(string) (V, error)) Part[T] {
	return With(flag, func(t *T, value string) error {
		v, err := read(value)
		if err == nil {
			*at(t) = v
		}
		return err
	})
}

// Text is a flag with a value that is not blank.
func Text[T any](flag string, at func(*T) *string) Part[T] {
	return Value(flag, at, NotBlank)
}

// NotBlank is s, which has to have more than spaces.
func NotBlank(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", errValue
	}
	return s, nil
}

// Int is a flag whose value is a whole number from least to most.
func Int[T any](flag string, at func(*T) *int, least, most int) Part[T] {
	return Value(flag, at, func(s string) (int, error) {
		n, err := strconv.Atoi(s)
		if err != nil || n < least || n > most {
			return 0, errValue
		}
		return n, nil
	})
}

// On is a flag without a value, under one or more names: set gets the name that
// was written.
func On[T any](set func(t *T, flag string), flags ...string) Part[T] {
	return Part[T]{
		flags:      flags,
		takesValue: false,
		repeatable: false,
		set: func(t *T, flag, _ string) error {
			set(t, flag)
			return nil
		},
		where: among,
		words: nil,
	}
}

// Switch is a flag without a value, under one or more names: true when it is
// given.
func Switch[T any](at func(*T) *bool, flags ...string) Part[T] {
	return On(func(t *T, _ string) { *at(t) = true }, flags...)
}

// Choice is one of flags, which exclude each other: the name of the one that is
// given, without its dashes.
func Choice[T any](at func(*T) *string, flags ...string) Part[T] {
	return On(func(t *T, flag string) { *at(t) = strings.TrimLeft(flag, "-") }, flags...)
}

// Repeatable is the flag p, which may be given more than once.
func (p Part[T]) Repeatable() Part[T] {
	p.repeatable = true
	return p
}

// plain is the plain words of a command.
func plain[T any](w where, words func(*T, []string) error) Part[T] {
	return Part[T]{
		flags:      nil,
		takesValue: false,
		repeatable: false,
		set:        nil,
		where:      w,
		words:      words,
	}
}

// One is a command with exactly one plain word, which is not empty.
func One[T any](at func(*T) *string) Part[T] {
	return plain(among, func(t *T, words []string) error {
		if len(words) != 1 || words[0] == "" {
			return errWords
		}
		*at(t) = words[0]
		return nil
	})
}

// All is the plain words, as many as there are.
func All[T any](at func(*T) *[]string) Part[T] {
	return plain(among, func(t *T, words []string) error {
		*at(t) = words
		return nil
	})
}

// Tail is every word from the first plain one, flags or not: a command to run,
// with its own arguments.
func Tail[T any](at func(*T) *[]string) Part[T] {
	return plain(tail, func(t *T, words []string) error {
		*at(t) = words
		return nil
	})
}

// Verbatim is every word from the first one that is not a flag of the command,
// as it is written: "--" and a word that begins with "-" too.
func Verbatim[T any](at func(*T) *[]string) Part[T] {
	return plain(verbatim, func(t *T, words []string) error {
		*at(t) = words
		return nil
	})
}

// Spec is the arguments of a command.
type Spec[T any] struct {
	flags []Part[T]
	// words is the part of the plain words; nil when the command takes none.
	words *Part[T]
}

// Of is the arguments made of parts. At most one of them is for the plain
// words; without one the command takes no plain word.
func Of[T any](parts ...Part[T]) Spec[T] {
	s := Spec[T]{flags: nil, words: nil}
	for _, p := range parts {
		switch {
		case p.words == nil:
			s.flags = append(s.flags, p)
		case s.words != nil:
			panic("args: two parts for the plain words")
		default:
			s.words = &p
		}
	}
	return s
}

// Parse reads argv into a new T.
func (s Spec[T]) Parse(argv []string) (T, error) {
	var t T
	err := s.ParseInto(&t, argv)
	return t, err
}

// ParseInto reads argv into t, which has the defaults of what argv leaves out.
// The error is an Error; t then holds what was read before the mistake.
func (s Spec[T]) ParseInto(t *T, argv []string) error {
	mode := among
	if s.words != nil {
		mode = s.words.where
	}
	var words []string
	seen := make([]bool, len(s.flags))
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		name, value, inline := strings.Cut(a, "=")
		at := slices.IndexFunc(s.flags, func(p Part[T]) bool { return slices.Contains(p.flags, name) })
		if at < 0 || (inline && !s.flags[at].takesValue) {
			if mode == verbatim {
				words = argv[i:]
				break
			}
			if a == "--" {
				words = append(words, argv[i+1:]...)
				break
			}
			if len(a) > 1 && a[0] == '-' {
				return Error{Reason: Unknown, Word: a}
			}
			if mode == tail {
				words = argv[i:]
				break
			}
			words = append(words, a)
			continue
		}
		p := s.flags[at]
		if seen[at] && !p.repeatable {
			return Error{Reason: Twice, Word: name}
		}
		seen[at] = true
		if p.takesValue && !inline {
			i++
			if i >= len(argv) {
				return Error{Reason: NoValue, Word: name}
			}
			value = argv[i]
		}
		if p.set(t, name, value) != nil {
			return Error{Reason: BadValue, Word: name}
		}
	}
	if s.words == nil {
		if len(words) > 0 {
			return Error{Reason: Words, Word: ""}
		}
		return nil
	}
	if s.words.words(t, words) != nil {
		return Error{Reason: Words, Word: ""}
	}
	return nil
}
