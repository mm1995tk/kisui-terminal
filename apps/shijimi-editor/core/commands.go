package core

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/widget"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// Command is an entry of the command palette: its name, its key and what it
// does.
type Command struct {
	Name msg.Msg
	Key  msg.Msg
	run  func(a *Core) []Effect
}

func defaultCommands() []Command {
	return []Command{
		{Name: msg.T("cmd.save"), Key: msg.S("Ctrl+S / Space b s"), run: func(a *Core) []Effect { return a.save() }},
		{Name: msg.T("cmd.saveas"), Key: msg.S(""), run: func(a *Core) []Effect { return a.saveAs() }},
		{Name: msg.T("cmd.saveall"), Key: msg.S("Space b S"), run: func(a *Core) []Effect { return a.saveAll() }},
		{Name: msg.T("cmd.newfile"), Key: msg.S("Space b n"), run: func(a *Core) []Effect { return a.newFile() }},
		{Name: msg.T("cmd.openfile"), Key: msg.S("Space f"), run: func(a *Core) []Effect { return a.Pal.Show(a.Root, "") }},
		{Name: msg.T("cmd.copyrel"), Key: msg.T("cmd.copyrel.key"), run: func(a *Core) []Effect { return a.CopyActivePath() }},
		{Name: msg.T("cmd.copyabs"), Key: msg.T("cmd.copyabs.key"), run: func(a *Core) []Effect { a.copyPath(a.activePath(), true); return nil }},
		{Name: msg.T("cmd.reload"), Key: msg.S("Space b r"), run: func(a *Core) []Effect { return a.ExecCommand("reload") }},
		{Name: msg.T("cmd.closetab"), Key: msg.S("Space b d"), run: func(a *Core) []Effect { return a.CloseTab(false) }},
		{Name: msg.T("cmd.closeall"), Key: msg.S("Space b D"), run: func(a *Core) []Effect { return a.CloseTabs(nil, false) }},
		{Name: msg.T("cmd.closeothers"), Key: msg.S("Space b o"), run: func(a *Core) []Effect {
			if a.curTab() == nil {
				return nil
			}
			return a.CloseTabs(a.curTab(), false)
		}},
		{Name: msg.T("cmd.buffers"), Key: msg.S("Space b b"), run: func(a *Core) []Effect { return a.BufferPicker() }},
		{Name: msg.T("cmd.sidebar"), Key: msg.S("Space w b"), run: func(a *Core) []Effect { a.ToggleSide(); return nil }},
		{Name: msg.T("cmd.focustree"), Key: msg.S("Space e"), run: func(a *Core) []Effect { a.SetSide(true); return a.SetFocus(FocusExplorer) }},
		{Name: msg.T("cmd.preview"), Key: msg.S("Space m"), run: func(a *Core) []Effect { return a.TogglePreview() }},
		{Name: msg.T("cmd.terminal"), Key: msg.S("Ctrl+`"), run: func(a *Core) []Effect { return a.ToggleTerm() }},
		{Name: msg.T("cmd.resize"), Key: msg.S("Space w r"), run: func(a *Core) []Effect { return a.StartResize() }},
		{Name: msg.T("cmd.resetsizes"), Key: msg.T("cmd.resetsizes.key"), run: func(a *Core) []Effect { a.ResetPanes(); return nil }},
		{Name: msg.T("cmd.lastfile"), Key: msg.S("ga"), run: func(a *Core) []Effect { a.SwitchLast(); return nil }},
		{Name: msg.T("cmd.split"), Key: msg.S("Space w v"), run: func(a *Core) []Effect { return a.SplitOpen() }},
		{Name: msg.T("cmd.splitfocus"), Key: msg.S("Space w h l w"), run: func(a *Core) []Effect { return a.focusOtherPane() }},
		{Name: msg.T("cmd.splitclose"), Key: msg.S("Space w q o"), run: func(a *Core) []Effect { a.closeSplit(true); return nil }},
		{Name: msg.T("cmd.find"), Key: msg.S("Ctrl+F / /"), run: func(a *Core) []Effect {
			return a.Cmd.open("/", a.CurText())
		}},
		{Name: msg.T("cmd.goto"), Key: msg.T("cmd.goto.key"), run: func(a *Core) []Effect { return a.Cmd.open("#", a.CurText()) }},
		{Name: msg.T("cmd.back"), Key: msg.S("Ctrl+O / Alt+←"), run: func(a *Core) []Effect { return a.jumpMove(-1) }},
		{Name: msg.T("cmd.forward"), Key: msg.S("Ctrl+I / Alt+→"), run: func(a *Core) []Effect { return a.jumpMove(1) }},
		{Name: msg.T("cmd.undo"), Key: msg.S("u / Ctrl+Z"), run: func(a *Core) []Effect { a.withBuf(func(b *buffer.Buffer) { b.Undo() }); return nil }},
		{Name: msg.T("cmd.redo"), Key: msg.S("U / Ctrl+Y"), run: func(a *Core) []Effect { a.withBuf(func(b *buffer.Buffer) { b.Redo() }); return nil }},
		{Name: msg.T("cmd.togglecomment"), Key: msg.S("Ctrl+C / Ctrl+/"), run: func(a *Core) []Effect { a.toggleComment(); return nil }},
		{Name: msg.T("cmd.grep"), Key: msg.S("Space /"), run: func(a *Core) []Effect { return a.OpenSearch(FQuery) }},
		{Name: msg.T("cmd.sendcontext"), Key: msg.S("Space a"), run: func(a *Core) []Effect { return a.SendContext() }},
		{Name: msg.T("cmd.signature"), Key: msg.S("Space l p"), run: func(a *Core) []Effect { return a.signatureHelp(true) }},
		{Name: msg.T("cmd.hover"), Key: msg.S("K"), run: func(a *Core) []Effect { return a.hover() }},
		{Name: msg.T("cmd.definition"), Key: msg.S("gd / F12"), run: func(a *Core) []Effect { return a.gotoDefinition() }},
		{Name: msg.T("cmd.references"), Key: msg.S("gr / Shift+F12"), run: func(a *Core) []Effect { return a.references() }},
		{Name: msg.T("cmd.rename"), Key: msg.S("Space l r / F2"), run: func(a *Core) []Effect { return a.rename() }},
		{Name: msg.T("cmd.codeaction"), Key: msg.S("Space l ."), run: func(a *Core) []Effect { return a.codeAction() }},
		{Name: msg.T("cmd.symbols"), Key: msg.S("Space l s"), run: func(a *Core) []Effect { return a.documentSymbols() }},
		{Name: msg.T("cmd.wsymbols"), Key: msg.S("Space l S"), run: func(a *Core) []Effect { return a.workspaceSymbols() }},
		{Name: msg.T("cmd.format"), Key: msg.S("Space l f"), run: func(a *Core) []Effect { return a.Format(false) }},
		{Name: msg.T("cmd.diagnostics"), Key: msg.S("Space l d"), run: func(a *Core) []Effect { return a.diagnosticPicker() }},
		{Name: msg.T("cmd.lsprestart"), Key: msg.S("Space l R"), run: func(a *Core) []Effect { return a.ExecCommand("lsp-restart") }},
		{Name: msg.T("cmd.diffhead"), Key: msg.S("Space g h"), run: func(a *Core) []Effect { return a.OpenDiff(BaseHead) }},
		{Name: msg.T("cmd.diffpr"), Key: msg.S("Space g p"), run: func(a *Core) []Effect { return a.OpenDiff(BasePR) }},
		{Name: msg.T("cmd.diffclose"), Key: msg.S("Space g q"), run: func(a *Core) []Effect { return a.gitDiffCommand("off") }},
		{Name: msg.T("cmd.diffprpick"), Key: msg.T("cmd.diffprpick.key"), run: func(a *Core) []Effect { return a.prPicker() }},
		{Name: msg.T("cmd.diffcycle"), Key: msg.S("Space g x"), run: func(a *Core) []Effect { return a.CycleSides() }},
		{Name: msg.T("cmd.diffprhead"), Key: msg.S(""), run: func(a *Core) []Effect { return a.gitDiffCommand("pr-head") }},
		{Name: msg.T("cmd.diffsplit"), Key: msg.S(""), run: func(a *Core) []Effect { a.ToggleSplit(); return nil }},
		{Name: msg.T("cmd.diffchanges"), Key: msg.S("Space g c"), run: func(a *Core) []Effect { return a.focusChangesList() }},
		{Name: msg.T("cmd.rvcomment"), Key: msg.S("Space v c"), run: func(a *Core) []Effect { return a.ReviewCommand("c") }},
		{Name: msg.T("cmd.rvfilecomment"), Key: msg.S("Space v C"), run: func(a *Core) []Effect { return a.ReviewCommand("C") }},
		{Name: msg.T("cmd.rvthread"), Key: msg.S("Space v t"), run: func(a *Core) []Effect { return a.ReviewCommand("t") }},
		{Name: msg.T("cmd.rvviewed"), Key: msg.S("Space v v"), run: func(a *Core) []Effect { return a.ReviewCommand("v") }},
		{Name: msg.T("cmd.rvapprove"), Key: msg.S("Space v A"), run: func(a *Core) []Effect { return a.ReviewCommand("A") }},
		{Name: msg.T("cmd.rvrequest"), Key: msg.S("Space v R"), run: func(a *Core) []Effect { return a.ReviewCommand("R") }},
		{Name: msg.T("cmd.rvcommentonly"), Key: msg.S("Space v S"), run: func(a *Core) []Effect { return a.ReviewCommand("S") }},
		{Name: msg.T("cmd.rvcopyurl"), Key: msg.S("Space v y"), run: func(a *Core) []Effect { return a.ReviewCommand("y") }},
		{Name: msg.T("cmd.rvopenurl"), Key: msg.S("Space v o"), run: func(a *Core) []Effect { return a.ReviewCommand("o") }},
		{Name: msg.T("cmd.treerefresh"), Key: msg.S("R"), run: func(a *Core) []Effect { a.Explorer.Refresh(); return nil }},
		{Name: msg.T("cmd.treenewfile"), Key: msg.S("a"), run: func(a *Core) []Effect { return a.newFileIn(a.Explorer.targetDir()) }},
		{Name: msg.T("cmd.treenewfolder"), Key: msg.S("A"), run: func(a *Core) []Effect { return a.newFolder() }},
		{Name: msg.T("cmd.treerename"), Key: msg.S("r"), run: func(a *Core) []Effect { return a.renameFile() }},
		{Name: msg.T("cmd.treedelete"), Key: msg.S("d"), run: func(a *Core) []Effect { return a.deleteFile() }},
		{Name: msg.T("cmd.theme"), Key: msg.T("cmd.theme.key"), run: func(a *Core) []Effect { return a.themePicker() }},
		{Name: msg.T("cmd.reloadconfig"), Key: msg.S("Space o r"), run: func(a *Core) []Effect { return a.ExecCommand("config-reload") }},
		{Name: msg.T("cmd.quit"), Key: msg.S("Ctrl+Q / Space q q"), run: func(a *Core) []Effect { return a.Quit() }},
	}
}

// ---- command line ----

// CmdLine is the bottom command line: whether it is open, which line it is
// ("/" or "?" search, "#" go to line, "s" select), what is typed, and where the
// cursor was when it opened.
type CmdLine struct {
	Open  bool
	kind  string
	input widget.InputField
	from  buffer.Pos
}

// open opens the line of kind (its first character; the rest is typed in
// it). t is the file the cursor is in, nil when none.
func (cl *CmdLine) open(kind string, t *Tab) []Effect {
	cl.Open = true
	cl.kind = kind[:1]
	cl.input.SetValue(kind[1:])
	cl.input.CursorEnd()
	if t != nil {
		cl.from = t.Buf.Cur
	}
	cl.input.Focus()
	return nil
}

// gotoLineInput goes to the line number typed in the line that Go to line
// opens, and moves the focus to the editor (Go to line may be chosen while
// the file tree has it). Anything but a number does nothing.
func (a *Core) gotoLineInput(v string) []Effect {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	t := a.CurText()
	if err != nil || n < 1 || t == nil {
		return nil
	}
	a.pushJump()
	t.Buf.GotoLine(n)
	a.Follow = true
	return a.SetFocus(FocusEditor)
}

// prefix is what the command line shows before the text: the key that
// opened it ("/", "?", "s"), or the name of Go to line.
func (cl *CmdLine) prefix() msg.Msg {
	if cl.kind == "#" {
		return msg.T("cmdline.goto")
	}
	return msg.S(cl.kind)
}

func (cl *CmdLine) close() {
	cl.Open = false
	cl.input.Blur()
}

func (a *Core) handleCmdlineKey(msg keys.Key) []Effect {
	switch msg.String() {
	case "esc", "ctrl+c":
		a.Cmd.close()
		return nil
	case "enter":
		v := a.Cmd.input.Value()
		kind := a.Cmd.kind
		a.Cmd.close()
		if kind == "#" {
			return a.gotoLineInput(v)
		}
		if kind == "s" {
			a.selectMatches(v)
			return nil
		}
		if v != "" {
			a.Helix.lastSearch = v
			a.Helix.searchBackward = kind == "?"
			if t := a.CurText(); t != nil {
				t.Buf.Cur = a.Cmd.from
				t.Buf.Anchor = nil
			}
			a.pushJump()
			a.searchNext(false)
		}
		return nil
	case "backspace":
		if a.Cmd.input.Value() == "" {
			a.Cmd.close()
			return nil
		}
	}
	return a.cmdlineInput(msg)
}

// cmdlineInput passes a key or a paste to the command line.
func (a *Core) cmdlineInput(msg keys.Event) []Effect {
	a.lineInputUpdate(&a.Cmd.input, msg)
	return nil
}

// ExecCommand runs a Helix-style ":" command.
func (a *Core) ExecCommand(line string) []Effect {
	if line == "" {
		return nil
	}
	if n, err := strconv.Atoi(line); err == nil {
		a.pushJump()
		a.withBuf(func(b *buffer.Buffer) { b.GotoLine(n) })
		return a.SetFocus(FocusEditor)
	}
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if a.single && singleBlockedCommand(name) {
		a.Status.Fail(msg.Err("ex.nosubst", name))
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
			a.Status.Fail(msg.Err("ex.quitunsaved", d))
			return nil
		}
		return a.exit()
	case "q!", "quit!", "qa!", "quit-all!":
		return a.exit()
	case "wq", "x", "write-quit", "x!", "wq!":
		a.save()
		if a.Status.Err {
			return nil
		}
		if d := a.dirtyCount(); d > 0 && !strings.HasSuffix(name, "!") {
			a.Status.Fail(msg.Err("ex.moreunsaved", d))
			return nil
		}
		return a.exit()
	case "wqa", "xa", "write-quit-all":
		a.saveAll()
		if a.Status.Err {
			return nil
		}
		return a.exit()
	case "o", "open", "e", "edit":
		if arg == "" {
			return a.Pal.Show(a.Root, "")
		}
		p := arg
		if !filepath.IsAbs(p) {
			p = filepath.Join(a.Root, p)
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
			a.Status.Fail(msg.Err("ex.newfile.usage"))
			return nil
		}
		return a.createFile(arg)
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
		return a.Format(false)
	case "signature", "sig":
		return a.signatureHelp(true)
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
				a.Status.Fail(err)
			} else {
				a.Status.InfoText(msg.T("ex.reloaded"))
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
			a.port.ShowTerm(false)
			return nil
		}
		a.port.TermRun(arg)
		return nil
	case "preview", "md":
		return a.TogglePreview()
	case "vsplit", "vs", "split", "sp":
		return a.SplitOpen()
	case "only", "on":
		a.closeSplit(true)
		return nil
	case "gitdiff", "gd", "review":
		return a.gitDiffCommand(arg)
	case "pr":
		if n, err := strconv.Atoi(strings.TrimPrefix(arg, "#")); err == nil {
			return a.findPR(n, RightWork)
		}
		return a.prPicker()
	case "grep", "rg":
		return a.OpenSearchArgs(arg, false)
	case "replace", "rep":
		return a.OpenSearchArgs(arg, true)
	case "lsp-restart":
		a.Lsp.restart()
		for _, t := range a.Tabs {
			if t.Kind() == TabText {
				a.attachLSP(t)
			}
		}
		a.Status.InfoText(msg.T("ex.lsprestarted"))
	case "trust":
		a.trustCommand()
	case "config-reload":
		a.Trust.restrictIfNeeded(a.Root, a.single)
		cfg, err := config.Load(a.Root, a.configOptions())
		if err != nil {
			// Unlike at startup the editor is running: keep the settings it has
			// and say what is wrong.
			if ce, ok := errors.AsType[*config.Error](err); ok {
				a.Status.Fail(msg.Err("config.err.reload", ce.Summary()))
			} else {
				a.Status.Fail(err)
			}
			return nil
		}
		a.Cfg = cfg
		prhost.UseSettings(cfg, a.build().Config)
		a.port.ConfigRead(a.Cfg)
		a.Commands = defaultCommands()
		a.Find.Input.Placeholder = msg.T("app.find")
		a.Lsp.cfg = a.Cfg
		a.Explorer.Icons = a.Cfg.Editor.FileIcons
		// No theme (or an unknown one) falls back to the default theme, as at startup.
		if name := a.Cfg.Editor.Theme; name == "" || !a.setTheme(name) {
			a.setTheme(DefaultTheme.Name)
			if name != "" {
				a.Status.Fail(msg.Err("ex.unknowntheme.default", name))
				return nil
			}
		}
		a.Status.Info("ex.configreloaded", strings.Join(a.Cfg.Sources, ", "))
		a.Status.warnConfig(a.Cfg.Warnings)
		a.loadKeymap()
	case "theme":
		if arg == "" {
			return a.themePicker()
		}
		if !a.setTheme(arg) {
			a.Status.Fail(msg.Err("ex.unknowntheme", arg, strings.Join(themeNames(), ", ")))
			return nil
		}
		a.Status.Info("ex.themeis", CurTheme.Name)
	case "tree", "explorer":
		a.SetSide(true)
		return a.SetFocus(FocusExplorer)
	default:
		a.Status.Fail(msg.Err("ex.unknowncmd", name))
	}
	return nil
}

// ---- project search ----

// parseGrepArgs splits `[-x globs] [-i globs] query` (also --exclude=globs /
// --include=globs). Globs are comma separated. Flags add to the [search]
// defaults from config.
func parseGrepArgs(arg string, def config.Search) (q string, include, exclude []string) {
	include = append(include, def.Include...)
	exclude = append(exclude, def.Exclude...)
	rest := strings.TrimSpace(arg)
	for strings.HasPrefix(rest, "-") {
		flag, tail, _ := strings.Cut(rest, " ")
		var val string
		if f, v, ok := strings.Cut(flag, "="); ok {
			flag, val = f, v
			rest = strings.TrimSpace(tail)
		} else {
			val, rest, _ = strings.Cut(strings.TrimSpace(tail), " ")
			rest = strings.TrimSpace(rest)
		}
		switch flag {
		case "-x", "--exclude":
			exclude = append(exclude, splitGlobs(val)...)
		case "-i", "--include":
			include = append(include, splitGlobs(val)...)
		default:
			return strings.TrimSpace(arg), include, exclude
		}
	}
	return rest, include, exclude
}

// splitGlobs splits a comma separated glob list, dropping quotes and blanks.
func splitGlobs(v string) []string {
	var out []string
	for g := range strings.SplitSeq(v, ",") {
		if g = strings.Trim(strings.TrimSpace(g), `'"`); g != "" {
			out = append(out, g)
		}
	}
	return out
}
