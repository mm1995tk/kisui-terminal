package editor

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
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
		{Name: msg.T("cmd.save"), Key: msg.S("Ctrl+S / Space b s"), run: func(a *State) []Effect { return a.save() }},
		{Name: msg.T("cmd.saveas"), Key: msg.S(""), run: func(a *State) []Effect { return a.saveAs() }},
		{Name: msg.T("cmd.saveall"), Key: msg.S("Space b S"), run: func(a *State) []Effect { return a.saveAll() }},
		{Name: msg.T("cmd.newfile"), Key: msg.S("Space b n"), run: func(a *State) []Effect { return a.newFile() }},
		{Name: msg.T("cmd.openfile"), Key: msg.S("Space f"), run: func(a *State) []Effect { return a.pal.Show(a.root, "") }},
		{Name: msg.T("cmd.copyrel"), Key: msg.T("cmd.copyrel.key"), run: func(a *State) []Effect { return a.CopyActivePath() }},
		{Name: msg.T("cmd.copyabs"), Key: msg.T("cmd.copyabs.key"), run: func(a *State) []Effect { a.copyPath(a.activePath(), true); return nil }},
		{Name: msg.T("cmd.reload"), Key: msg.S("Space b r"), run: func(a *State) []Effect { return a.ExecCommand("reload") }},
		{Name: msg.T("cmd.closetab"), Key: msg.S("Space b d"), run: func(a *State) []Effect { return a.CloseTab(false) }},
		{Name: msg.T("cmd.closeall"), Key: msg.S("Space b D"), run: func(a *State) []Effect { return a.CloseTabs(nil, false) }},
		{Name: msg.T("cmd.closeothers"), Key: msg.S("Space b o"), run: func(a *State) []Effect {
			if a.curTab() == nil {
				return nil
			}
			return a.CloseTabs(a.curTab(), false)
		}},
		{Name: msg.T("cmd.buffers"), Key: msg.S("Space b b"), run: func(a *State) []Effect { return a.BufferPicker() }},
		{Name: msg.T("cmd.sidebar"), Key: msg.S("Space w b"), run: func(a *State) []Effect { a.ToggleSide(); return nil }},
		{Name: msg.T("cmd.focustree"), Key: msg.S("Space e"), run: func(a *State) []Effect { a.SetSide(true); return a.SetFocus(FocusExplorer) }},
		{Name: msg.T("cmd.preview"), Key: msg.S("Space m"), run: func(a *State) []Effect { return a.TogglePreview() }},
		{Name: msg.T("cmd.terminal"), Key: msg.S("Ctrl+`"), run: func(a *State) []Effect { return a.ToggleTerm() }},
		{Name: msg.T("cmd.resize"), Key: msg.S("Space w r"), run: func(a *State) []Effect { return a.StartResize() }},
		{Name: msg.T("cmd.resetsizes"), Key: msg.T("cmd.resetsizes.key"), run: func(a *State) []Effect { a.ResetPanes(); return nil }},
		{Name: msg.T("cmd.lastfile"), Key: msg.S("ga"), run: func(a *State) []Effect { a.SwitchLast(a.Cur()); return nil }},
		{Name: msg.T("cmd.split"), Key: msg.S("Space w v"), run: func(a *State) []Effect { return a.SplitOpen() }},
		{Name: msg.T("cmd.splitfocus"), Key: msg.S("Space w h l w"), run: func(a *State) []Effect { return a.focusOtherPane() }},
		{Name: msg.T("cmd.splitclose"), Key: msg.S("Space w q o"), run: func(a *State) []Effect { a.closeSplit(true); return nil }},
		{Name: msg.T("cmd.find"), Key: msg.S("Ctrl+F / /"), run: func(a *State) []Effect {
			return a.OpenFind(a.sideTab(), false)
		}},
		{Name: msg.T("cmd.goto"), Key: msg.T("cmd.goto.key"), run: func(a *State) []Effect { return a.openCmdLine("#") }},
		{Name: msg.T("cmd.back"), Key: msg.S("Ctrl+O / Alt+←"), run: func(a *State) []Effect { return a.jumpMove(a.Cur(), -1) }},
		{Name: msg.T("cmd.forward"), Key: msg.S("Ctrl+I / Alt+→"), run: func(a *State) []Effect { return a.jumpMove(a.Cur(), 1) }},
		{Name: msg.T("cmd.undo"), Key: msg.S("u / Ctrl+Z"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Undo() }); return nil }},
		{Name: msg.T("cmd.redo"), Key: msg.S("U / Ctrl+Y"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Redo() }); return nil }},
		{Name: msg.T("cmd.togglecomment"), Key: msg.S("Ctrl+C / Ctrl+/"), run: func(a *State) []Effect { a.toggleComment(a.editTab()); return nil }},
		{Name: msg.T("cmd.grep"), Key: msg.S("Space /"), run: func(a *State) []Effect { return a.OpenSearch(search.FQuery) }},
		{Name: msg.T("cmd.sendcontext"), Key: msg.S("Space a"), run: func(a *State) []Effect { return a.SendContext() }},
		{Name: msg.T("cmd.signature"), Key: msg.S("Space l p"), run: func(a *State) []Effect { return a.signatureHelp(a.CurText(), true) }},
		{Name: msg.T("cmd.hover"), Key: msg.S("K"), run: func(a *State) []Effect { return a.hover(a.Cur()) }},
		{Name: msg.T("cmd.definition"), Key: msg.S("gd / F12"), run: func(a *State) []Effect { return a.gotoDefinition(a.Cur()) }},
		{Name: msg.T("cmd.references"), Key: msg.S("gr / Shift+F12"), run: func(a *State) []Effect { return a.references(a.Cur()) }},
		{Name: msg.T("cmd.rename"), Key: msg.S("Space l r / F2"), run: func(a *State) []Effect { return a.rename(a.editTab()) }},
		{Name: msg.T("cmd.codeaction"), Key: msg.S("Space l ."), run: func(a *State) []Effect { return a.codeAction() }},
		{Name: msg.T("cmd.symbols"), Key: msg.S("Space l s"), run: func(a *State) []Effect { return a.documentSymbols() }},
		{Name: msg.T("cmd.wsymbols"), Key: msg.S("Space l S"), run: func(a *State) []Effect { return a.workspaceSymbols() }},
		{Name: msg.T("cmd.format"), Key: msg.S("Space l f"), run: func(a *State) []Effect { return a.formatNow() }},
		{Name: msg.T("cmd.diagnostics"), Key: msg.S("Space l d"), run: func(a *State) []Effect { return a.diagnosticPicker() }},
		{Name: msg.T("cmd.lsprestart"), Key: msg.S("Space l R"), run: func(a *State) []Effect { return a.ExecCommand("lsp-restart") }},
		{Name: msg.T("cmd.diffhead"), Key: msg.S("Space g h"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BaseHead) }},
		{Name: msg.T("cmd.diffpr"), Key: msg.S("Space g p"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BasePR) }},
		{Name: msg.T("cmd.diffclose"), Key: msg.S("Space g q"), run: func(a *State) []Effect { return a.diffDid(a.gd.Command("off")) }},
		{Name: msg.T("cmd.diffprpick"), Key: msg.T("cmd.diffprpick.key"), run: func(a *State) []Effect { return a.prPicker() }},
		{Name: msg.T("cmd.diffcycle"), Key: msg.S("Space g x"), run: func(a *State) []Effect { return a.CycleSides() }},
		{Name: msg.T("cmd.diffprhead"), Key: msg.S(""), run: func(a *State) []Effect { return a.diffDid(a.gd.Command("pr-head")) }},
		{Name: msg.T("cmd.diffsplit"), Key: msg.S(""), run: func(a *State) []Effect { a.toggleSplit(); return nil }},
		{Name: msg.T("cmd.diffchanges"), Key: msg.S("Space g c"), run: func(a *State) []Effect { return a.focusChangesList() }},
		{Name: msg.T("cmd.rvcomment"), Key: msg.S("Space v c"), run: func(a *State) []Effect { return a.ReviewCommand("c") }},
		{Name: msg.T("cmd.rvfilecomment"), Key: msg.S("Space v C"), run: func(a *State) []Effect { return a.ReviewCommand("C") }},
		{Name: msg.T("cmd.rvthread"), Key: msg.S("Space v t"), run: func(a *State) []Effect { return a.ReviewCommand("t") }},
		{Name: msg.T("cmd.rvviewed"), Key: msg.S("Space v v"), run: func(a *State) []Effect { return a.ReviewCommand("v") }},
		{Name: msg.T("cmd.rvapprove"), Key: msg.S("Space v A"), run: func(a *State) []Effect { return a.ReviewCommand("A") }},
		{Name: msg.T("cmd.rvrequest"), Key: msg.S("Space v R"), run: func(a *State) []Effect { return a.ReviewCommand("R") }},
		{Name: msg.T("cmd.rvcommentonly"), Key: msg.S("Space v S"), run: func(a *State) []Effect { return a.ReviewCommand("S") }},
		{Name: msg.T("cmd.rvcopyurl"), Key: msg.S("Space v y"), run: func(a *State) []Effect { return a.ReviewCommand("y") }},
		{Name: msg.T("cmd.rvopenurl"), Key: msg.S("Space v o"), run: func(a *State) []Effect { return a.ReviewCommand("o") }},
		{Name: msg.T("cmd.treerefresh"), Key: msg.S("R"), run: func(a *State) []Effect { a.explorer.Refresh(); return nil }},
		{Name: msg.T("cmd.treenewfile"), Key: msg.S("a"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFileHere()) }},
		{Name: msg.T("cmd.treenewfolder"), Key: msg.S("A"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFolderHere()) }},
		{Name: msg.T("cmd.treerename"), Key: msg.S("r"), run: func(a *State) []Effect { return a.explored(a.explorer.Rename()) }},
		{Name: msg.T("cmd.treedelete"), Key: msg.S("d"), run: func(a *State) []Effect { return a.explored(a.explorer.Delete()) }},
		{Name: msg.T("cmd.theme"), Key: msg.T("cmd.theme.key"), run: func(a *State) []Effect { return a.themePicker() }},
		{Name: msg.T("cmd.reloadconfig"), Key: msg.S("Space o r"), run: func(a *State) []Effect { return a.ExecCommand("config-reload") }},
		{Name: msg.T("cmd.quit"), Key: msg.S("Ctrl+Q / Space q q"), run: func(a *State) []Effect { return a.Quit() }},
	}
}

// ExecCommand runs a Helix-style ":" command.
func (a *State) ExecCommand(line string) []Effect {
	if line == "" || a.embedded != nil { // a field has none: they are for files
		return nil
	}
	if n, err := strconv.Atoi(line); err == nil {
		a.pushJump()
		if t := a.CurText(); t != nil {
			t.Buf.GotoLine(n)
			a.follow = true
		}
		return a.SetFocus(FocusEditor)
	}
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if a.single && singleBlockedCommand(name) {
		a.status.Fail(msg.Err("ex.nosubst", name))
		return nil
	}
	switch name {
	case "w", "write", "w!", "write!":
		if arg != "" {
			if t := a.CurText(); t != nil {
				return a.saveTo(t, arg)
			}
			return nil
		}
		return a.save()
	case "wa", "write-all":
		return a.saveAll()
	case "q", "quit", "qa", "quit-all":
		if d := a.dirtyCount(); d > 0 {
			a.refuse("ex.quitunsaved", d)
			return nil
		}
		return a.exit()
	case "q!", "quit!", "qa!", "quit-all!":
		return a.exit()
	case "wq", "x", "write-quit", "x!", "wq!":
		a.save()
		if a.status.Err {
			return nil
		}
		if d := a.dirtyCount(); d > 0 && !strings.HasSuffix(name, "!") {
			a.status.Fail(msg.Err("ex.moreunsaved", d))
			return nil
		}
		return a.exit()
	case "wqa", "xa", "write-quit-all":
		a.saveAll()
		if a.status.Err {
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
		a.pushJump()
		if a.OpenFile(p) {
			return a.SetFocus(FocusEditor)
		}
	case "n", "new":
		if a.single {
			return nil
		}
		if arg == "" {
			a.status.Fail(msg.Err("ex.newfile.usage"))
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
		if a.curTab() == nil {
			return nil
		}
		return a.CloseTabs(a.curTab(), strings.HasSuffix(name, "!"))
	case "fmt", "format":
		return a.formatNow()
	case "signature", "sig":
		return a.signatureHelp(a.CurText(), true)
	case "action", "code-action", "ca":
		return a.codeAction()
	case "symbol", "sym":
		return a.documentSymbols()
	case "symbol-all", "sym-all":
		return a.workspaceSymbols()
	case "copy-rel":
		return a.CopyActivePath()
	case "copy-abs":
		a.copyPath(a.activePath(), true)
	case "reload", "rl":
		if t := a.curTab(); t != nil && t.Kind() == TabText && t.Buf.Path != "" {
			if err := t.reload(); err != nil {
				a.status.Fail(err)
			} else {
				a.status.InfoText(msg.T("ex.reloaded"))
			}
		}
	case "sh", "run", "!":
		if arg == "" {
			return a.ToggleTerm()
		}
		if !a.TermInPane() {
			a.SetTerm(true)
			a.SetFocus(FocusTerminal)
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
		a.closeSplit(true)
		return nil
	case "gitdiff", "gd", "review":
		return a.diffDid(a.gd.Command(arg))
	case "pr":
		if n, err := strconv.Atoi(strings.TrimPrefix(arg, "#")); err == nil {
			return a.diffDid(a.gd.Compare(n, gitdiff.RightWork))
		}
		return a.prPicker()
	case "grep", "rg":
		return a.OpenSearchArgs(arg, false)
	case "replace", "rep":
		return a.OpenSearchArgs(arg, true)
	case "lsp-restart":
		a.out.lsp.Restart()
		for _, t := range a.tabs.All() {
			if t.Kind() == TabText {
				a.attachLSP(t)
			}
		}
		a.status.InfoText(msg.T("ex.lsprestarted"))
	case "trust":
		return a.trustCommand()
	case "config-reload":
		a.trust.RestrictIfNeeded(a.root, a.single)
		cfg, err := config.Load(a.root, a.configOptions())
		if err != nil {
			// Unlike at startup the editor is running: keep the settings it has
			// and say what is wrong.
			if ce, ok := errors.AsType[*config.Error](err); ok {
				a.status.Fail(msg.Err("config.err.reload", ce.Summary()))
			} else {
				a.status.Fail(err)
			}
			return nil
		}
		a.cfg = cfg
		prhost.UseSettings(cfg, a.build().Config)
		a.out.ui.ConfigRead(a.cfg)
		a.commands = defaultCommands()
		a.out.lsp.Cfg = a.cfg
		a.explorer.Icons = a.cfg.Editor.FileIcons
		// No theme (or an unknown one) falls back to the default theme, as at startup.
		if name := a.cfg.Editor.Theme; name == "" || !a.setTheme(name) {
			a.setTheme(theme.Default().Name)
			if name != "" {
				a.status.Fail(msg.Err("ex.unknowntheme.default", name))
				return nil
			}
		}
		a.status.Info("ex.configreloaded", strings.Join(a.cfg.Sources, ", "))
		a.status.warnConfig(a.cfg.Warnings)
		a.loadKeymap()
	case "theme":
		if arg == "" {
			return a.themePicker()
		}
		if !a.setTheme(arg) {
			a.status.Fail(msg.Err("ex.unknowntheme", arg, strings.Join(theme.Names(), ", ")))
			return nil
		}
		a.status.Info("ex.themeis", theme.Current().Name)
	case "tree", "explorer":
		a.SetSide(true)
		return a.SetFocus(FocusExplorer)
	default:
		a.status.Fail(msg.Err("ex.unknowncmd", name))
	}
	return nil
}
