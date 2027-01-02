package lspui

import (
	"slices"
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// ActionRange returns the range of b to ask code actions for (the selection,
// or the cursor) and those of its diagnostics all that overlap it. With no
// selection and the cursor outside every diagnostic, a diagnostic on the
// cursor's line is used, so its fix is offered without first moving onto the
// underlined span.
func ActionRange(b *buffer.Buffer, all []lspdata.Diagnostic) (lspdata.Range, []lspdata.Diagnostic) {
	s, e, sel := b.Selection()
	if !sel {
		s, e = b.Cur, b.Cur
	}
	rng := lspdata.Range{Start: lspdata.PosOf(b, s), End: lspdata.PosOf(b, e)}
	le := func(p, q lspdata.Position) bool {
		return p.Line < q.Line || p.Line == q.Line && p.Character <= q.Character
	}
	var diags []lspdata.Diagnostic
	for _, d := range all {
		if le(d.Range.Start, rng.End) && le(rng.Start, d.Range.End) {
			diags = append(diags, d)
		}
	}
	if len(diags) > 0 || sel {
		return rng, diags
	}
	for _, d := range all {
		if d.Range.Start.Line <= s.Row && s.Row <= d.Range.End.Line {
			diags = append(diags, d)
		}
	}
	if len(diags) > 0 {
		rng = diags[0].Range
	}
	return rng, diags
}

// Actions lists the code actions a server offers: preferred fixes first, then
// the other quick fixes, then refactorings.
func Actions(actions []lspdata.CodeAction) []Outcome {
	if len(actions) == 0 {
		return said(msg.T(dict.Dict.LSPNoActions))
	}
	actions = slices.Clone(actions)
	rank := func(act lspdata.CodeAction) int {
		switch {
		case act.IsPreferred:
			return 0
		case act.Kind == "quickfix" || strings.HasPrefix(act.Kind, "quickfix."):
			return 1
		}
		return 2
	}
	sort.SliceStable(actions, func(i, j int) bool { return rank(actions[i]) < rank(actions[j]) })
	rows := make([]Row, len(actions))
	for i, act := range actions {
		rows[i] = Row{Label: msg.S(act.Title), Detail: msg.S(act.Kind), About: nil, then: Resolve{Action: act}}
	}
	return []Outcome{Pick{Title: msg.T(dict.Dict.LSPCodeActions), Rows: rows}}
}

// Resolved carries out the code action act, now that its edit is known
// (Resolve): the edit first, then its command.
func Resolved(act lspdata.CodeAction) []Outcome {
	var outs []Outcome
	if len(act.Edit) > 0 {
		outs = append(outs, Edit{Files: act.Edit})
	}
	if act.Command != nil {
		outs = append(outs, Execute{Command: *act.Command})
	}
	if outs == nil {
		return said(msg.T(dict.Dict.LSPNoEdit))
	}
	return outs
}
