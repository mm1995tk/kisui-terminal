package snippet

import "unicode"

// stop is one tab stop of a parsed snippet. start and end are rune
// offsets into the expanded text.
type stop struct{ n, start, end int }

type parser struct {
	in    []rune
	i     int
	out   []rune
	stops []stop
}

// parse expands a snippet ($1, ${1:foo}, ${1|a,b|}, $0) into
// plain text and the tab stops inside it. Variables expand to their default
// text, or to nothing.
func parse(s string) (string, []stop) {
	ps := parser{
		in:    []rune(s),
		i:     0,
		out:   nil,
		stops: nil,
	}
	p := &ps
	p.seq(false)
	return string(p.out), p.stops
}

func (p *parser) seq(nested bool) {
	for p.i < len(p.in) {
		c := p.in[p.i]
		switch {
		case c == '\\' && p.i+1 < len(p.in):
			p.out = append(p.out, p.in[p.i+1])
			p.i += 2
		case c == '}' && nested:
			return
		case c == '$':
			p.dollar()
		default:
			p.out = append(p.out, c)
			p.i++
		}
	}
}

func (p *parser) digits() (int, bool) {
	n, ok := 0, false
	for p.i < len(p.in) && p.in[p.i] >= '0' && p.in[p.i] <= '9' {
		n, ok = n*10+int(p.in[p.i]-'0'), true
		p.i++
	}
	return n, ok
}

func (p *parser) ident() {
	for p.i < len(p.in) && (p.in[p.i] == '_' || unicode.IsLetter(p.in[p.i]) || unicode.IsDigit(p.in[p.i])) {
		p.i++
	}
}

func (p *parser) closeBrace() {
	if p.i < len(p.in) && p.in[p.i] == '}' {
		p.i++
	}
}

// dollar parses the construct that starts at the '$' at p.i.
func (p *parser) dollar() {
	p.i++
	if p.i >= len(p.in) {
		p.out = append(p.out, '$')
		return
	}
	pos := len(p.out)
	if n, ok := p.digits(); ok {
		p.stops = append(p.stops, stop{n: n, start: pos, end: pos})
		return
	}
	if p.in[p.i] != '{' {
		if c := p.in[p.i]; c == '_' || unicode.IsLetter(c) {
			p.ident() // $name: a variable, expands to nothing
			return
		}
		p.out = append(p.out, '$')
		return
	}
	p.i++
	n, num := p.digits()
	if !num {
		p.ident()
		if p.i < len(p.in) && p.in[p.i] == ':' {
			p.i++
			p.seq(true)
		}
		p.closeBrace()
		return
	}
	switch {
	case p.i < len(p.in) && p.in[p.i] == ':':
		p.i++
		p.seq(true)
		p.closeBrace()
	case p.i < len(p.in) && p.in[p.i] == '|':
		p.i++
		done := false
		for p.i < len(p.in) && !(p.in[p.i] == '|' && p.i+1 < len(p.in) && p.in[p.i+1] == '}') {
			c := p.in[p.i]
			switch {
			case c == '\\' && p.i+1 < len(p.in):
				if !done {
					p.out = append(p.out, p.in[p.i+1])
				}
				p.i += 2
				continue
			case c == ',':
				done = true
			case !done:
				p.out = append(p.out, c)
			}
			p.i++
		}
		if p.i < len(p.in) {
			p.i += 2
		}
	default:
		p.closeBrace()
	}
	p.stops = append(p.stops, stop{n: n, start: pos, end: len(p.out)})
}
