package state

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The copy icon at the start of a title row (Nerd Font): two squares, and the
// same with a check in the front one for a moment after the path is copied.
const (
	GlyphCopy   = "\U000F0137" // nf-md-checkbox_multiple_blank_outline
	GlyphCopied = "\U000F0139" // nf-md-checkbox_multiple_marked_outline
)

// The operations of the buttons on the screen (view.Button).
const (
	PressCopyPath  = "copy-path"       // copy the path of the file in the pane
	PressCopyOther = "copy-path-other" // move to the other pane, and copy the path of the file in it
	PressSplit     = "diff-split"      // switch the two layouts of the diff

	// These begin the operation; the number of the section follows.
	PressHoverSection = "hover-section:" // make it the current section of the hover popup
	PressHoverCopy    = "hover-copy:"    // copy it
)

// Press does the operation action of a button (view.Button).
func (a *State) Press(action string) []Effect {
	switch action {
	case PressCopyPath:
		return a.CopyActivePath()
	case PressCopyOther:
		return append(a.focusOtherPane(), a.CopyActivePath()...)
	case PressSplit:
		a.toggleSplit()
		return nil
	}
	if s, ok := strings.CutPrefix(action, PressHoverSection); ok {
		if i, err := strconv.Atoi(s); err == nil {
			a.lspUI.Hover.FocusSection(i)
		}
	}
	if s, ok := strings.CutPrefix(action, PressHoverCopy); ok {
		if i, err := strconv.Atoi(s); err == nil {
			return a.copyHoverSection(i)
		}
	}
	return nil
}

// copyWords is what a button that copies something says, and what it says for a
// moment after that: a glyph when the file icons are on, otherwise a word.
func (a *State) copyWords() (copyIt, copied string) {
	if a.cfg.Editor.FileIcons {
		return " " + GlyphCopy, " " + GlyphCopied
	}
	return dict.Current().TitleCopy(), dict.Current().TitleCopied()
}

// nameButton is the copy icon of title and name, the name of its file: one
// button that copies the path by the operation action. The icon is as wide when
// it shows a copy, so the name does not move. It is only name, which is no
// button, when title has no path.
func (a *State) nameButton(title Title, name style.Span, action string) []style.Span {
	if !title.Copy {
		return []style.Span{name}
	}
	copyIt, copied := a.copyWords()
	w := max(ansi.StringWidth(copyIt), ansi.StringWidth(copied))
	icon := view.Say(cells.Fit(copyIt, w), style.StyleDim)
	if title.Copied {
		icon = view.Say(cells.Fit(copied, w), style.StyleDiffAddSign)
	}
	return []style.Span{view.Button(icon, action), view.Button(name, action)}
}

// titleBar is the row above a pane: the path of the file in it (nil: none).
// current says whether it is the pane the editor is in.
func (a *State) titleBar(title *Title, current bool) view.Bar {
	if title == nil {
		return view.Row(style.StyleTabBarBg)
	}
	mark := "  "
	if title.Dirty {
		mark = " ●"
	}
	name, action := view.On(view.Say(" "+cells.Visible(title.Text)+mark+" ", style.StyleStrong), style.StyleEditorBg), PressCopyPath
	if !current {
		name, action = view.On(view.Say(name.Text, style.StyleTabInactFg), style.StyleTabInact), PressCopyOther
	}
	return view.Row(style.StyleTabBarBg, a.nameButton(*title, name, action)...)
}

// diffBar is the row above a diff: the name of the file with what was added
// and deleted, the note of the review, and how to switch the two layouts.
func (a *State) diffBar(title Title, dv *DiffView, dim bool) view.Bar {
	name := " " + cells.Visible(title.Text)
	if title.Dirty {
		name += " ●"
	}
	nameSt, addSt, delSt, noteSt := style.StyleStrong, style.StyleDiffAddSign, style.StyleDiffDelSign, style.StyleGitRenamed
	if dim { // HEAD has drifted from its remote: gray, with no color of its own
		nameSt, addSt, delSt = style.StyleDim, style.StyleDim, style.StyleDim
	}
	if title.NoteWarn {
		noteSt = style.StyleDiagWarn
	}
	tag := ""
	if title.ReadOnly { // the right side is HEAD
		tag = shape.Say(msg.T(dict.Dict.DiffReadOnlyTag))
	}
	left := a.nameButton(title, view.Loud(name, nameSt), PressCopyPath)
	bar := view.Row(style.StyleTabBarBg, append(left,
		view.Say(fmt.Sprintf("  +%d", title.Added), addSt),
		view.Say(fmt.Sprintf(" -%d", title.Deleted), delSt),
		view.Say(tag, style.StyleDim),
	)...)
	bar.Shrink = len(left) - 1 // the name gives way first
	bar.Tail = []style.Span{view.Say(shape.Say(title.Note), noteSt)}
	if !dv.Single { // one pane: there is nothing to switch
		names := []string{shape.Say(msg.T(dict.Dict.DiffLayoutSplit)), shape.Say(msg.T(dict.Dict.DiffLayoutUnified))}
		on := 1
		if a.gd.Split {
			on = 0
		}
		bar.Right = []style.Span{view.Button(view.Say(" ["+strings.Join(names, " ⇄ ")+"]", style.StyleDim), PressSplit)}
		choice := view.Choice{Names: names, On: on, Press: PressSplit}
		bar.Choice = &choice
	}
	return bar
}

// headBars is what is above everything in diff mode: what is compared with
// what, and why a side that is HEAD is gray.
func (a *State) headBars() []view.Bar {
	if !a.gd.On {
		return nil
	}
	bars := []view.Bar{a.compareBar()}
	if _, _, note := a.gd.DriftSides(); !note.IsZero() {
		bars = append(bars, view.Caption(style.StyleDiagWarn, view.Loud(" ⚠ "+shape.Say(note), style.StyleEditorBg)))
	}
	return bars
}

// compareBar says what diff mode compares: the left side <- the right side.
func (a *State) compareBar() view.Bar {
	branch, pr, right := a.CompareBase()
	rightSide := []style.Span{view.Say(shape.Say(msg.T(dict.Dict.DiffWorktree)), "")}
	if branch != "" {
		rightSide = []style.Span{view.Say(shape.Say(msg.T1(dict.Dict.DiffWorktreeBranch, branch)), "")}
	}
	if right == gitdiff.RightHead {
		rightSide = []style.Span{view.Loud("HEAD", style.StyleStrong), view.Say(shape.Say(msg.T(dict.Dict.DiffReadOnlySide)), style.StyleDim)}
	}
	left := []style.Span{view.Say(" ", "")}
	if pr != nil {
		state, st := pr.State, style.StyleDiffAddSign
		switch {
		case pr.IsDraft && pr.State == "OPEN":
			state, st = "DRAFT", style.StyleDim
		case pr.State == "MERGED":
			st = style.StyleGitRenamed
		case pr.State == "CLOSED":
			st = style.StyleDiffDelSign
		}
		left = append(left,
			view.On(view.Loud(fmt.Sprintf(" PR #%d ", pr.Number), style.StyleCursorFg), style.StyleGitRenamed),
			view.Loud(" "+cells.Visible(pr.Title), style.StyleStrong),
			view.Say("  ", ""),
			view.Loud(cells.Visible(state), st),
		)
		if pr.Author.Login != "" {
			left = append(left, view.Say("  @"+cells.Visible(pr.Author.Login), style.StyleDim))
		}
		left = append(left,
			view.Say(shape.Say(msg.T(dict.Dict.DiffComparing)), style.StyleDim),
			view.Loud(cells.Visible(pr.BaseRefName), style.StyleStrong),
			view.Say(shape.Say(msg.T(dict.Dict.DiffPRBase)), ""),
		)
	} else {
		left = append(left,
			view.On(view.Loud(" DIFF ", style.StyleStatusFg), style.StyleAccent),
			view.Say(shape.Say(msg.T(dict.Dict.DiffComparing)), style.StyleDim),
			view.Loud("HEAD", style.StyleStrong),
			view.Say(" ← ", ""),
		)
	}
	bar := view.Row(style.StyleTabBarBg, append(left, rightSide...)...)
	bar.Keys = shape.HintsIn(msg.T(dict.Dict.DiffBarClose))
	for _, h := range bar.Keys {
		bar.Right = append(bar.Right, view.Say(h.Key+":", style.StyleDim), view.Loud(h.Name, style.StyleStrong), view.Say(" ", ""))
	}
	bar.Give = view.GiveHide
	return bar
}

// footBars is what is below everything: the keys of diff mode, and the status
// line.
func (a *State) footBars() []view.Bar {
	var bars []view.Bar
	if a.gd.On {
		bars = append(bars, view.Caption(style.StyleSideBg, view.Say(shape.Say(a.DiffHelp()), style.StyleDim)))
	}
	return append(bars, a.statusBar())
}

// statusBar is the status line. A question asked there takes the place of the
// message, in the color of an error.
func (a *State) statusBar() view.Bar {
	s := a.StatusOf()
	var left []style.Span
	if s.Mode != "" {
		label := " " + s.Mode + " "
		if s.Pending != "" {
			label = " " + s.Mode + " " + s.Pending + " "
		}
		left = append(left, view.On(view.Loud(label, style.StyleCursorFg), s.Style))
	}
	if !s.Tour.IsZero() {
		// the tour and its stop, also when the bubble is closed (#698)
		left = append(left, view.On(view.Loud(" "+shape.Say(s.Tour)+" ", style.StyleEditorBg), style.StylePoint))
	}
	var parts []string
	if !s.Restricted.IsZero() {
		parts = append(parts, shape.Say(s.Restricted))
	}
	if s.Branch != "" {
		parts = append(parts, "⎇ "+cells.Visible(s.Branch))
	}
	if !s.Pane.IsZero() {
		parts = append(parts, shape.Say(s.Pane))
	}
	if s.Errors+s.Warnings > 0 {
		parts = append(parts, fmt.Sprintf("● %d  ▲ %d", s.Errors, s.Warnings))
	}
	said := " " + strings.Join(parts, "  ")
	right := ""
	if !s.Position.IsZero() {
		right = fmt.Sprintf("%s   %s   %s   ", shape.Say(s.Position), shape.Say(s.Indent), shape.Say(s.Language))
	}
	if !s.Unsent.IsZero() {
		right = shape.Say(s.Unsent) + right
	}
	right += s.Version + " "
	bg := style.StyleAccent
	switch question := a.ask.Current(); {
	case question != nil:
		bg = style.StyleStatusErrBg
		right = "" // the question must not be cut off
		said += "   " + shape.Say(question.Prompt) + " (" + strings.Join(ask.Keys(), "/") + ")"
	case !s.Msg.IsZero():
		if s.MsgErr {
			bg = style.StyleStatusErrBg
		}
		said += "   " + shape.Say(s.Msg)
	}
	bar := view.Row(bg, append(left, view.Say(said, style.StyleStatusFg))...)
	bar.Shrink = len(left)
	bar.Right = []style.Span{view.Say(right, style.StyleStatusFg)}
	bar.Give = view.GiveCut
	return bar
}
