package i18n

import "strings"

// usage is how to write a command, in every language. The name of the command
// and its flags are the same in every language, so they are written once.
type usage struct {
	// cmd is the command without "kisui", such as "pane split".
	cmd string
	// args are the arguments, in the order they are written. They are made with
	// arg, opt, oneOf, value and repeated, or with same for a word as it is.
	args []text
	// note says what the command does; none leaves it out.
	note text
}

// none is no text in any language.
var none = same("")

// usage is u as one line: "usage: kisui <command> <arguments>", and then the
// note in parentheses.
func (d Dictionary) usage(u usage) string {
	line := usageLine("kisui "+u.cmd, u.args...)
	if u.note != none {
		line.ja += "（" + u.note.ja + "）"
		line.en += "  (" + u.note.en + ")"
	}
	return d.pick(line)
}

// usageLine is the line of command (with "kisui") and its arguments.
func usageLine(command string, args ...text) text {
	return words(append([]text{same("usage: " + command)}, args...))
}

// words is ws with a space between them.
func words(ws []text) text {
	ja, en := make([]string, len(ws)), make([]string, len(ws))
	for i, w := range ws {
		ja[i], en[i] = w.ja, w.en
	}
	return {ja: strings.Join(ja, " "), en: strings.Join(en, " ")}
}

// arg is an argument to put a value in: <name>.
func arg(name text) text {
	return {ja: "<" + name.ja + ">", en: "<" + name.en + ">"}
}

// opt is what may be left out: [--json], [--name <name>].
func opt(ws ...text) text {
	w := words(ws)
	return {ja: "[" + w.ja + "]", en: "[" + w.en + "]"}
}

// oneOf is one of a few words, to write as they are: --next|--prev.
func oneOf(choices ...string) text {
	return same(strings.Join(choices, "|"))
}

// value is a flag with its value: --name <name>.
func value(flag string, name text) text {
	return words([]text{same(flag), arg(name)})
}

// repeated is w that can be written more than once: <key>...
func repeated(w text) text {
	return {ja: w.ja + "...", en: w.en + "..."}
}

// or is another way to write the command: "  or  kisui <cmd> <arguments>".
func or(cmd string, args ...text) text {
	w := words(append([]text{same("kisui " + cmd)}, args...))
	return {ja: " または  " + w.ja, en: " or  " + w.en}
}

// The arguments that several commands take.
var (
	argTab       = arg(same("tab"))
	argMachine   = arg(same("machine"))
	argWorkspace = arg(same("workspace"))
	// argPane and argName are a Pane by its name or id, and a new name.
	argPane = arg(nameOrID)
	argName = arg({ja: "名前", en: "name"})
	// argConnection and argSQL are of the commands of "kisui db".
	argConnection = arg({ja: "接続", en: "connection"})
	argSQL        = arg({ja: "SQL|-", en: "sql|-"})

	optJSON    = opt(same("--json"))
	optForce   = opt(same("--force"))
	optMachine = opt(value("--machine", {ja: "マシン", en: "machine"}))
	optVariant = opt(value("--variant", {ja: "変種", en: "variant"}))

	// direction is a side of a Pane.
	direction = oneOf("--right", "--down", "--left", "--up")

	nameOrID = text{ja: "名前|id", en: "name|id"}
)
