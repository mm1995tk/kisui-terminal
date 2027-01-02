package textline

import "github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"

// Diagnostic は 1 つの診断。範囲は行の中の rune の位置。
type Diagnostic struct {
	Start    int
	End      int
	Severity lspdata.Severity
	Message  string
	Cont     bool // 前の行から続く診断。下線だけ引き、行末の文言と行番号の横の印には使わない
}

// diagnosticsOn is the diagnostics that touch row, with their range in
// runes of line. One that starts on an earlier row has Cont set.
func diagnosticsOn(line []rune, row int, diags []lspdata.Diagnostic) []Diagnostic {
	var out []Diagnostic
	for _, dg := range diags {
		if dg.Range.Start.Line > row || dg.Range.End.Line < row {
			continue
		}
		s, e := 0, len(line)+1
		if dg.Range.Start.Line == row {
			s = lspdata.FromUTF16(line, dg.Range.Start.Character)
		}
		if dg.Range.End.Line == row {
			e = lspdata.FromUTF16(line, dg.Range.End.Character)
		}
		if e == s {
			e = s + 1
		}
		out = append(out, Diagnostic{
			Start: s, End: e, Severity: lspdata.SeverityOf(dg.Severity),
			Message: dg.Message, Cont: dg.Range.Start.Line < row,
		})
	}
	return out
}

// HeadDiagnostic is the diagnostic that shows at the end of the line and in
// the gutter: the most severe of those starting on the line, the first of
// equals.
func HeadDiagnostic(ds []Diagnostic) (Diagnostic, bool) {
	var best Diagnostic
	found := false
	for _, d := range ds {
		if d.Cont {
			continue
		}
		if !found || d.Severity < best.Severity {
			best, found = d, true
		}
	}
	return best, found
}
