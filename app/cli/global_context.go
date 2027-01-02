package cli

import (
	"fmt"
	"os"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// "kisui global-context": read the Global context (the URLs and the folder
// paths the user registered for every workspace; it belongs to none of them),
// and "kisui global-context add": add a URL or a folder of this machine to it.
// Any pane whose terminal tab is in a workspace reads it without asking; the
// window asks the person at it every time before it adds
// (app/desktop/src/features/workspace_context/context-commands.ts has the rule).

// globalContextOutput is the answer to "global.context", and what --json
// prints. Unlike contextOutput it names no workspace.
type globalContextOutput struct {
	Items []contextInfo `json:"items"`
	// Omitted counts the items left out, as contextOutput.Omitted does.
	Omitted int `json:"omitted"`
}

// globalContextAddOutput is the answer to "global.context.add".
type globalContextAddOutput struct {
	// Status is "added", or "had" when the Global context had it already.
	Status string      `json:"status"`
	Item   contextInfo `json:"item"`
}

// runGlobalContext is "kisui global-context [--json]".
func runGlobalContext(args []string) int {
	const name = "global-context"
	usage := dict.Current().GlobalContextUsage()
	if subcommand.IsHelp(args) {
		fmt.Println(usage)
		return 0
	}
	f, ok := subcommand.ParseFlags(args, nil, []string{"--json"})
	if !ok || len(f.Rest) != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	var out globalContextOutput
	if code := subcommand.WindowRun(name, "global.context", map[string]any{}, &out); code != 0 {
		return code
	}
	out = printableGlobalContext(out)
	var err error
	if f.On["--json"] {
		err = writeContextJSON(os.Stdout, out)
	} else {
		err = writeContextItems(os.Stdout, out.Items)
		if err == nil && out.Omitted > 0 {
			fmt.Fprintln(os.Stderr, dict.Current().GlobalContextOmitted(out.Omitted))
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, subcommand.WindowError(name, err))
		return 1
	}
	return 0
}

// printableGlobalContext is out with only the items printableItems keeps
// (never nil, so that --json prints no items as []).
func printableGlobalContext(out globalContextOutput) globalContextOutput {
	kept, dropped := printableItems(out.Items)
	return globalContextOutput{Items: kept, Omitted: out.Omitted + dropped}
}

// runGlobalContextAdd is "kisui global-context add [--title <title>]
// <url|path>": the window asks the person at it every time, and adds nothing
// when they do not allow it.
func runGlobalContextAdd(args []string) int {
	var out globalContextAddOutput
	code := runContextAdd("global-context add", "global.context.add", dict.Current().GlobalContextAddUsage(), args, &out)
	if code == 0 && !subcommand.IsHelp(args) {
		fmt.Println(globalContextAddText(out))
	}
	return code
}

// globalContextAddText is the line "kisui global-context add" prints: whether
// it was added or was there already, and the item.
func globalContextAddText(out globalContextAddOutput) string {
	item := tableCell(contextItemText(out.Item))
	if out.Status == "had" {
		return dict.Current().GlobalContextAddHad(item)
	}
	return dict.Current().GlobalContextAddAdded(item)
}
