package dict

import "strings"

// The keys whose strings are names of operations. A name of an operation stays
// in English in the Japanese screen too, so that the user and a coding agent
// point at an operation with the same word: both languages have the
// same English string for these keys, written with same
// (TestOperationNamesStayEnglish checks it). Names of
// operations are:
//
//   - the leaves and groups of the Space tree, and the headings of its guide
//   - the operations of the `?` list of each place, and its heading
//   - the entries of the command palette, and the keys shown beside them
//   - the key hints (`Enter:open`, `Esc cancel`, …), and buttons
//   - the headings of windows (a picker, a prompt, the search window, …) and
//     the labels of their fields
//
// Sentences (hints, notices, errors, confirmations, descriptions) are not
// listed here and are Japanese in the Japanese screen. When in doubt, ask
// whether the word names the operation: if it does, it is a name of an
// operation.
//
// A key is a name of an operation when it starts with one of
// operationNamePrefixes, or is in operationNameKeys. Give a new key of a kind
// that has a prefix that prefix; list the other ones in operationNameKeys.

// operationNamePrefixes are the prefixes of keys that hold only names of
// operations.
var operationNamePrefixes = []string{
	"space.",        // the Space tree: leaves, groups and the headings of the groups
	"app.pane.",     // the panes, as leaves of the Space tree (Space e, t, i, g c)
	"win.item.",     // the leaves of Space w
	"rv.item.",      // the leaves of Space v
	"areakey.",      // the `?` lists of the places
	"cmd.",          // the command palette: the names and the keys beside them
	"gd.bar.",       // the key hints of diff mode
	"gd.layout.",    // the two layouts of a diff
	"rv.hint.",      // the key hints of a review card and of its input
	"search.sign.",  // the signs of the conditions of a search
	"trust.choice.", // the answers to the question whether to trust the folder
	"confirm.",      // the answers to a question on the status line
	"point.",        // the heading and the key hints of the bubble of a pointing (shj point)
	"hover.",        // the hover popup: the headings of its sections, the severities and the keys
	"tour.",         // the heading and the key hints of the bubble of a tour (shj tour), and its mark on the status line
}

// operationNameKeys are the other keys that hold names of operations.
var operationNameKeys = []string{
	// the headings of the groups of the Space tree that are not under space.
	"win.hint",
	"app.reviewhint",
	// leaves of the Space tree that are also the headings of their pickers
	"lspui.codeactions",
	// the key hints of the question whether to trust the folder
	"trust.hint",
	// the hint after the summary of a <details> in the Markdown preview
	"preview.details.open",
	"preview.details.close",
	// the key hints of a line with a mark (shj mark), and the heading of the list of marks
	"mark.hint",
	"mark.list.title",
	// the headings of pickers and prompts
	"lspui.definition",
	"lspui.references",
	"ctx.diagnostics",
	"symui.title",
	"theme.title",
	"editkeys.buffers",
	"yank.title",
	"yank.keys",
	"yank.keys.scroll",
	"gd.prs",
	"app.newfile",
	"app.newfolder",
	"app.newname",
	"app.saveas",
	"rv.commentlabel",
	"rv.editlabel",
	"rv.filecommentlabel",
	"rv.replylabel",
	"rv.preview",
	"palette.filter",
	"palette.gotoline",
	// the find box and the search window: headings, field labels, key hints
	"app.find",
	"app.findlabel",
	"search.title",
	"search.replace",
	"search.include",
	"search.exclude",
	// the headings of windows, with their key hints
	"ctx.title",
	"idep.title",
	"ctx.keys",
	"idep.keys",
	// key hints and buttons
	"title.copy",
	"title.copied",
	"resize.hint",
	"rv.applysuggestion",
	"rv.resolve",
	"rv.unresolve",
	// the kinds of review to submit (Space v A / R / S)
	"rv.event.approve",
	"rv.event.request",
	"rv.event.comment",
}

var operationNames = func() map[string]bool {
	m := make(map[string]bool, len(operationNameKeys))
	for _, k := range operationNameKeys {
		m[k] = true
	}
	return m
}()

// IsOperationName reports whether the string of key is a name of an
// operation, which stays in English in every language.
func IsOperationName(key string) bool {
	if operationNames[key] {
		return true
	}
	for _, p := range operationNamePrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}
