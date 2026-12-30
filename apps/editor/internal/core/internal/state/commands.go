package state

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Command is an entry of the command palette: its name, its key and what it
// does.
type Command struct {
	Name msg.Msg
	Key  msg.Msg
	run  func(a *State) []Effect
}

func defaultCommands() []Command {
	return []Command{
		{Name: msg.T(dict.Dict.CommandSave), Key: msg.S("Ctrl+S / Space b s"), run: func(a *State) []Effect { return shown(a.save()) }},
		{Name: msg.T(dict.Dict.CommandSaveAs), Key: msg.S(""), run: func(a *State) []Effect { return a.saveAs() }},
		{Name: msg.T(dict.Dict.CommandSaveAll), Key: msg.S("Space b S"), run: func(a *State) []Effect { return shown(a.saveAll()) }},
		{Name: msg.T(dict.Dict.CommandNewFile), Key: msg.S("Space b n"), run: func(a *State) []Effect { return a.newFile() }},
		{Name: msg.T(dict.Dict.CommandOpenFile), Key: msg.S("Space f"), run: func(a *State) []Effect { return a.pal.Show(a.root, "") }},
		{Name: msg.T(dict.Dict.CommandCopyRel), Key: msg.T(dict.Dict.CommandCopyRelKey), run: func(a *State) []Effect { return a.CopyActivePath() }},
		{Name: msg.T(dict.Dict.CommandCopyAbs), Key: msg.T(dict.Dict.CommandCopyAbsKey), run: func(a *State) []Effect { a.copyPath(a.activePath(), true); return nil }},
		{Name: msg.T(dict.Dict.CommandReload), Key: msg.S("Space b r"), run: func(a *State) []Effect { return a.ExecCommand("reload") }},
		{Name: msg.T(dict.Dict.CommandCloseTab), Key: msg.S("Space b d"), run: func(a *State) []Effect { return a.CloseTab(false) }},
		{Name: msg.T(dict.Dict.CommandCloseAll), Key: msg.S("Space b D"), run: func(a *State) []Effect { return a.CloseTabs(nil, false) }},
		{Name: msg.T(dict.Dict.CommandCloseOthers), Key: msg.S("Space b o"), run: func(a *State) []Effect {
			if a.desk.CurTab() == nil {
				return nil
			}
			return a.CloseTabs(a.desk.CurTab(), false)
		}},
		{Name: msg.T(dict.Dict.CommandBuffers), Key: msg.S("Space b b"), run: func(a *State) []Effect { return a.BufferPicker() }},
		{Name: msg.T(dict.Dict.CommandSidebar), Key: msg.S("Space w b"), run: func(a *State) []Effect { a.ToggleSide(); return nil }},
		{Name: msg.T(dict.Dict.CommandFocusTree), Key: msg.S("Space e"), run: func(a *State) []Effect { a.SetSide(true); return a.SetFocus(regions.FocusExplorer) }},
		{Name: msg.T(dict.Dict.CommandPreview), Key: msg.S("Space m"), run: func(a *State) []Effect { return a.TogglePreview() }},
		{Name: msg.T(dict.Dict.CommandTerminal), Key: msg.S("Ctrl+`"), run: func(a *State) []Effect { return a.ToggleTerm() }},
		{Name: msg.T(dict.Dict.CommandResize), Key: msg.S("Space w r"), run: func(a *State) []Effect { return a.StartResize() }},
		{Name: msg.T(dict.Dict.CommandResetSizes), Key: msg.T(dict.Dict.CommandResetSizesKey), run: func(a *State) []Effect { a.ResetPanes(); return nil }},
		{Name: msg.T(dict.Dict.CommandLastFile), Key: msg.S("ga"), run: func(a *State) []Effect { a.deskDid(a.desk.ShowLast(a.desk.Cur())); return nil }},
		{Name: msg.T(dict.Dict.CommandSplit), Key: msg.S("Space w v"), run: func(a *State) []Effect { return a.SplitOpen() }},
		{Name: msg.T(dict.Dict.CommandSplitFocus), Key: msg.S("Space w h l w"), run: func(a *State) []Effect { return a.focusOtherPane() }},
		{Name: msg.T(dict.Dict.CommandSplitClose), Key: msg.S("Space w q o"), run: func(a *State) []Effect { a.deskDid(a.desk.Unsplit(true)); return nil }},
		{Name: msg.T(dict.Dict.CommandFind), Key: msg.S("Ctrl+F / /"), run: func(a *State) []Effect {
			return a.OpenFind(a.desk.Side(), false)
		}},
		{Name: msg.T(dict.Dict.CommandGoTo), Key: msg.T(dict.Dict.CommandGoToKey), run: func(a *State) []Effect { a.cmd.Open(cmdline.GoTo, ""); return nil }},
		{Name: msg.T(dict.Dict.CommandBack), Key: msg.S("Ctrl+O / Alt+←"), run: func(a *State) []Effect { return a.jump(a.desk.Cur(), -1) }},
		{Name: msg.T(dict.Dict.CommandForward), Key: msg.S("Ctrl+I / Alt+→"), run: func(a *State) []Effect { return a.jump(a.desk.Cur(), 1) }},
		{Name: msg.T(dict.Dict.CommandUndo), Key: msg.S("u / Ctrl+Z"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Undo() }); return nil }},
		{Name: msg.T(dict.Dict.CommandRedo), Key: msg.S("U / Ctrl+Y"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Redo() }); return nil }},
		{Name: msg.T(dict.Dict.CommandToggleComment), Key: msg.S("Ctrl+C / Ctrl+/"), run: func(a *State) []Effect { a.toggleComment(a.desk.Editable()); return nil }},
		{Name: msg.T(dict.Dict.CommandGrep), Key: msg.S("Space /"), run: func(a *State) []Effect { return a.OpenSearch(search.FQuery) }},
		{Name: msg.T(dict.Dict.CommandSendContext), Key: msg.S("Space a"), run: func(a *State) []Effect { return a.SendContext() }},
		{Name: msg.T(dict.Dict.CommandSignature), Key: msg.S("Space l p"), run: func(a *State) []Effect { return a.langDid(a.lang.Signature(&a.desk, a.desk.CurText())) }},
		{Name: msg.T(dict.Dict.CommandHover), Key: msg.S("K"), run: func(a *State) []Effect { return a.langDid(a.lang.Hover(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandDefinition), Key: msg.S("gd / F12"), run: func(a *State) []Effect { return a.langDid(a.lang.Definition(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandReferences), Key: msg.S("gr / Shift+F12"), run: func(a *State) []Effect { return a.langDid(a.lang.References(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandRename), Key: msg.S("Space l r / F2"), run: func(a *State) []Effect { return a.rename(a.desk.Editable()) }},
		{Name: msg.T(dict.Dict.CommandCodeAction), Key: msg.S("Space l ."), run: func(a *State) []Effect { return a.codeAction() }},
		{Name: msg.T(dict.Dict.CommandSymbols), Key: msg.S("Space l s"), run: func(a *State) []Effect { return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandWorkspaceSymbols), Key: msg.S("Space l S"), run: func(a *State) []Effect { return a.workspaceSymbols() }},
		{Name: msg.T(dict.Dict.CommandFormat), Key: msg.S("Space l f"), run: func(a *State) []Effect { return a.formatNow() }},
		{Name: msg.T(dict.Dict.CommandDiagnostics), Key: msg.S("Space l d"), run: func(a *State) []Effect { return a.langDid(a.lang.ListDiagnostics()) }},
		{Name: msg.T(dict.Dict.CommandLSPRestart), Key: msg.S("Space l R"), run: func(a *State) []Effect { return a.ExecCommand("lsp-restart") }},
		{Name: msg.T(dict.Dict.CommandDiffHead), Key: msg.S("Space g h"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BaseHead) }},
		{Name: msg.T(dict.Dict.CommandDiffPR), Key: msg.S("Space g p"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BasePR) }},
		{Name: msg.T(dict.Dict.CommandDiffClose), Key: msg.S("Space g q"), run: func(a *State) []Effect { return a.diffDid(a.desk.Diff().Command("off")) }},
		{Name: msg.T(dict.Dict.CommandDiffPRPick), Key: msg.S(""), run: func(a *State) []Effect { return a.prPicker() }},
		{Name: msg.T(dict.Dict.CommandDiffCycle), Key: msg.S("Space g x"), run: func(a *State) []Effect { return a.CycleSides() }},
		{Name: msg.T(dict.Dict.CommandDiffPRHead), Key: msg.S(""), run: func(a *State) []Effect { return a.diffDid(a.desk.Diff().Command("pr-head")) }},
		{Name: msg.T(dict.Dict.CommandDiffSplit), Key: msg.S(""), run: func(a *State) []Effect { a.toggleSplit(); return nil }},
		{Name: msg.T(dict.Dict.CommandDiffChanges), Key: msg.S("Space g c"), run: func(a *State) []Effect { return a.focusChangesList() }},
		{Name: msg.T(dict.Dict.CommandReviewComment), Key: msg.S("Space v c"), run: func(a *State) []Effect { return a.ReviewCommand("c") }},
		{Name: msg.T(dict.Dict.CommandReviewFileComment), Key: msg.S("Space v C"), run: func(a *State) []Effect { return a.ReviewCommand("C") }},
		{Name: msg.T(dict.Dict.CommandReviewThread), Key: msg.S("Space v t"), run: func(a *State) []Effect { return a.ReviewCommand("t") }},
		{Name: msg.T(dict.Dict.CommandReviewViewed), Key: msg.S("Space v v"), run: func(a *State) []Effect { return a.ReviewCommand("v") }},
		{Name: msg.T(dict.Dict.CommandReviewApprove), Key: msg.S("Space v A"), run: func(a *State) []Effect { return a.ReviewCommand("A") }},
		{Name: msg.T(dict.Dict.CommandReviewRequest), Key: msg.S("Space v R"), run: func(a *State) []Effect { return a.ReviewCommand("R") }},
		{Name: msg.T(dict.Dict.CommandReviewCommentOnly), Key: msg.S("Space v S"), run: func(a *State) []Effect { return a.ReviewCommand("S") }},
		{Name: msg.T(dict.Dict.CommandReviewCopyURL), Key: msg.S("Space v y"), run: func(a *State) []Effect { return a.ReviewCommand("y") }},
		{Name: msg.T(dict.Dict.CommandReviewOpenURL), Key: msg.S("Space v o"), run: func(a *State) []Effect { return a.ReviewCommand("o") }},
		{Name: msg.T(dict.Dict.CommandTreeRefresh), Key: msg.S("R"), run: func(a *State) []Effect { a.explorer.Refresh(); return nil }},
		{Name: msg.T(dict.Dict.CommandTreeNewFile), Key: msg.S("a"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFileHere()) }},
		{Name: msg.T(dict.Dict.CommandTreeNewFolder), Key: msg.S("A"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFolderHere()) }},
		{Name: msg.T(dict.Dict.CommandTreeRename), Key: msg.S("r"), run: func(a *State) []Effect { return a.explored(a.explorer.Rename()) }},
		{Name: msg.T(dict.Dict.CommandTreeDelete), Key: msg.S("d"), run: func(a *State) []Effect { return a.explored(a.explorer.Delete()) }},
		{Name: msg.T(dict.Dict.CommandTheme), Key: msg.T(dict.Dict.CommandThemeKey), run: func(a *State) []Effect { return a.themePicker() }},
		{Name: msg.T(dict.Dict.CommandReloadConfig), Key: msg.S("Space o r"), run: func(a *State) []Effect { return a.ExecCommand("config-reload") }},
		{Name: msg.T(dict.Dict.CommandQuit), Key: msg.S("Ctrl+Q / Space q q"), run: func(a *State) []Effect { return a.Quit() }},
	}
}

// ExecCommand runs a Helix-style ":" command.
func (a *State) ExecCommand(line string) []Effect {
	if line == "" || a.embedded != nil { // a field has none: they are for files
		return nil
	}
	if n, err := strconv.Atoi(line); err == nil {
		a.desk.MarkJump(a.desk.Cur())
		if t := a.desk.CurText(); t != nil {
			t.Buf.GotoLine(n)
			a.desk.Follow()
		}
		return a.SetFocus(regions.FocusEditor)
	}
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if a.single && singleBlockedCommand(name) {
		a.status.Fail(msg.Err1(dict.Dict.ExNoSubst, name))
		return nil
	}
	switch name {
	case "w", "write", "w!", "write!":
		if arg != "" {
			if t := a.desk.CurText(); t != nil {
				return a.saveTo(t, arg)
			}
			return nil
		}
		return shown(a.save())
	case "wa", "write-all":
		return shown(a.saveAll())
	case "q", "quit", "qa", "quit-all":
		if d := a.dirtyCount(); d > 0 {
			a.refuse(msg.T1(dict.Dict.ExQuitUnsaved, d))
			return nil
		}
		return a.exit()
	case "q!", "quit!", "qa!", "quit-all!":
		return a.exit()
	case "wq", "x", "write-quit", "x!", "wq!":
		if effs, err := a.save(); err != nil {
			return effs // asking for the name of a text that has none
		}
		if d := a.dirtyCount(); d > 0 && !strings.HasSuffix(name, "!") {
			a.status.Fail(msg.Err1(dict.Dict.ExMoreUnsaved, d))
			return nil
		}
		return a.exit()
	case "wqa", "xa", "write-quit-all":
		if effs, err := a.saveAll(); err != nil {
			return effs
		}
		if d := a.dirtyCount(); d > 0 { // they have no file name to be saved under
			a.status.Fail(msg.Err1(dict.Dict.ExUnnamedUnsaved, d))
			return nil
		}
		return a.exit()
	case "o", "open", "e", "edit":
		if arg == "" {
			return a.pal.Show(a.root, "")
		}
		p := arg
		if !filepath.IsAbs(p) {
			p = filepath.Join(a.root, p)
		}
		a.desk.MarkJump(a.desk.Cur())
		if a.OpenFile(p) {
			return a.SetFocus(regions.FocusEditor)
		}
	case "n", "new":
		if a.single {
			return nil
		}
		if arg == "" {
			a.status.Fail(msg.Err(dict.Dict.ExNewFileUsage))
			return nil
		}
		return a.explored(a.explorer.CreateFile(arg))
	case "bc", "bclose", "buffer-close":
		return a.CloseTab(false)
	case "bc!", "bclose!", "buffer-close!":
		return a.CloseTab(true)
	case "bca", "bclose-all", "buffer-close-all", "bca!", "bclose-all!", "buffer-close-all!":
		return a.CloseTabs(nil, strings.HasSuffix(name, "!"))
	case "bco", "bclose-others", "buffer-close-others", "bco!", "bclose-others!", "buffer-close-others!":
		if a.desk.CurTab() == nil {
			return nil
		}
		return a.CloseTabs(a.desk.CurTab(), strings.HasSuffix(name, "!"))
	case "fmt", "format":
		return a.formatNow()
	case "signature", "sig":
		return a.langDid(a.lang.Signature(&a.desk, a.desk.CurText()))
	case "action", "code-action", "ca":
		return a.codeAction()
	case "symbol", "sym":
		return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur()))
	case "symbol-all", "sym-all":
		return a.workspaceSymbols()
	case "copy-rel":
		return a.CopyActivePath()
	case "copy-abs":
		a.copyPath(a.activePath(), true)
	case "reload", "rl":
		if t := a.desk.CurTab(); t != nil && t.Kind() == desk.TabText && t.Buf.Path != "" {
			if err := t.Reload(); err != nil {
				a.status.Fail(err)
			} else {
				a.status.Info(msg.T(dict.Dict.ExReloaded))
			}
		}
	case "sh", "run", "!":
		if arg == "" {
			return a.ToggleTerm()
		}
		if !a.regions.Layout().TermInPane {
			a.SetTerm(true)
			a.SetFocus(regions.FocusTerminal)
		} else if arg == "hide" {
			a.out.ui.ShowTerm(false)
			return nil
		}
		a.out.ui.TermRun(arg)
		return nil
	case "preview", "md":
		return a.TogglePreview()
	case "vsplit", "vs", "split", "sp":
		return a.SplitOpen()
	case "only", "on":
		a.deskDid(a.desk.Unsplit(true))
		return nil
	case "gitdiff", "gd", "review":
		return a.diffDid(a.desk.Diff().Command(arg))
	case "pr":
		if n, err := strconv.Atoi(strings.TrimPrefix(arg, "#")); err == nil {
			return a.diffDid(a.desk.Diff().Compare(n, gitdiff.RightWork))
		}
		return a.prPicker()
	case "grep", "rg":
		return a.OpenSearchArgs(arg, false)
	case "replace", "rep":
		return a.OpenSearchArgs(arg, true)
	case "lsp-restart":
		a.lang.Restart()
		for _, t := range a.desk.All() {
			if t.Kind() == desk.TabText {
				a.attachLSP(t)
			}
		}
		a.status.Info(msg.T(dict.Dict.ExLSPRestarted))
	case "trust":
		return a.trustCommand()
	case "config-reload":
		a.trust.RestrictIfNeeded(a.root, a.single)
		cfg, err := config.Load(a.root, a.configOptions())
		if err != nil {
			// Unlike at startup the editor is running: keep the settings it has
			// and say what is wrong.
			if ce, ok := errors.AsType[*config.Error](err); ok {
				a.status.Fail(msg.ErrOf(msg.T1[fmt.Stringer](dict.Dict.ConfigErrorReload, ce.Summary())))
			} else {
				a.status.Fail(err)
			}
			return nil
		}
		a.cfg = cfg
		prhost.UseSettings(cfg, a.build().Config)
		a.out.ui.ConfigRead(a.cfg)
		a.commands = defaultCommands()
		a.lang.Configure(a.cfg)
		a.explorer.UseIcons(a.cfg.Editor.FileIcons)
		// No theme (or an unknown one) falls back to the default theme, as at startup.
		if name := a.cfg.Editor.Theme; name == "" || !a.setTheme(name) {
			a.setTheme(theme.Default().Name)
			if name != "" {
				a.status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
				return nil
			}
		}
		a.status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(a.cfg.Sources, ", ")))
		a.status.WarnConfig(a.cfg.Warnings)
		a.loadKeymap()
	case "theme":
		if arg == "" {
			return a.themePicker()
		}
		if !a.setTheme(arg) {
			a.status.Fail(msg.Err2(dict.Dict.ExUnknownTheme, arg, strings.Join(theme.Names(), ", ")))
			return nil
		}
		a.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
	case "tree", "explorer":
		a.SetSide(true)
		return a.SetFocus(regions.FocusExplorer)
	default:
		a.status.Fail(msg.Err1(dict.Dict.ExUnknownCmd, name))
	}
	return nil
}
