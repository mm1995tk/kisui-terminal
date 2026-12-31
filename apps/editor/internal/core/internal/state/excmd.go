package state

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The ":" commands (internal/core/internal/feature/excmd) in the editor: what each does.

// ExecCommand runs a Helix-style ":" command, written as line without the ":".
func (a *State) ExecCommand(line string) []Effect {
	if line == "" {
		return nil
	}
	return a.exec(excmd.Parse(line))
}

// exec runs the ":" command c.
func (a *State) exec(c excmd.Command) []Effect {
	if a.embedded != nil { // a field has none: they are for files
		return nil
	}
	if a.single && c.NeedsFolder() {
		a.status.Fail(msg.Err1(dict.Dict.ExNoSubst, c.Name))
		return nil
	}
	switch c.Do {
	case excmd.Unknown:
		a.status.Fail(msg.Err1(dict.Dict.ExUnknownCmd, c.Name))
	case excmd.GoToLine:
		return a.goToLine(c.Line)
	case excmd.Save:
		if t := a.desk.CurText(); t != nil && c.Arg != "" {
			return a.saveTo(t, c.Arg)
		}
		return shown(a.save())
	case excmd.SaveAll:
		a.saveAll()
	case excmd.Quit:
		if d := a.dirtyCount(); d > 0 && !c.Force {
			a.refuse(msg.T1(dict.Dict.ExQuitUnsaved, d))
			return nil
		}
		return a.exit()
	case excmd.SaveQuit:
		return a.saveAndQuit(c.Force)
	case excmd.SaveAllQuit:
		return a.saveAllAndQuit()
	case excmd.Open:
		return a.openNamed(c.Arg)
	case excmd.New:
		if c.Arg == "" {
			a.status.Fail(msg.Err(dict.Dict.ExNewFileUsage))
			return nil
		}
		return a.explored(a.explorer.CreateFile(c.Arg))
	case excmd.Close:
		return a.CloseTab(c.Force)
	case excmd.CloseAll:
		return a.CloseTabs(nil, c.Force)
	case excmd.CloseOthers:
		if t := a.desk.CurTab(); t != nil {
			return a.CloseTabs(t, c.Force)
		}
	case excmd.Format:
		return a.formatNow()
	case excmd.Signature:
		return a.langDid(a.lang.Signature(&a.desk, a.desk.CurText()))
	case excmd.CodeAction:
		return a.codeAction()
	case excmd.Symbols:
		return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur()))
	case excmd.AllSymbols:
		return a.workspaceSymbols()
	case excmd.CopyRel:
		return a.CopyActivePath()
	case excmd.CopyAbs:
		a.copyPath(a.activePath(), true)
	case excmd.Reload:
		a.reloadFile()
	case excmd.Shell:
		return a.runInTerminal(c.Arg)
	case excmd.Preview:
		return a.TogglePreview()
	case excmd.Split:
		return a.SplitOpen()
	case excmd.Unsplit:
		a.deskDid(a.desk.Unsplit(true))
	case excmd.Diff:
		return a.diffDid(a.desk.Diff().Command(c.Arg))
	case excmd.PullRequest:
		if n, ok := c.Number(); ok {
			return a.diffDid(a.desk.Diff().Compare(n, gitdiff.RightWork))
		}
		return a.prPicker()
	case excmd.Grep:
		return a.OpenSearchArgs(c.Arg, false)
	case excmd.Replace:
		return a.OpenSearchArgs(c.Arg, true)
	case excmd.RestartLSP:
		a.restartLSP()
	case excmd.Trust:
		return a.trustCommand()
	case excmd.ReloadConfig:
		a.reloadConfig()
	case excmd.Theme:
		if c.Arg == "" {
			return a.themePicker()
		}
		a.takeTheme(c.Arg)
	case excmd.Tree:
		a.SetSide(true)
		return a.SetFocus(regions.FocusExplorer)
	}
	return nil
}

func (a *State) goToLine(n int) []Effect {
	a.desk.MarkJump(a.desk.Cur())
	if t := a.desk.CurText(); t != nil {
		t.Buf.GotoLine(n)
		a.desk.Follow()
	}
	return a.SetFocus(regions.FocusEditor)
}

// saveAndQuit saves the current file and ends the editor, unless the file was not
// written, or another has unsaved changes and force is off.
func (a *State) saveAndQuit(force bool) []Effect {
	if effs, err := a.save(); err != nil {
		return effs // asking for the name of a text that has none
	}
	if d := a.dirtyCount(); d > 0 && !force {
		a.status.Fail(msg.Err1(dict.Dict.ExMoreUnsaved, d))
		return nil
	}
	return a.exit()
}

// saveAllAndQuit saves every changed file and ends the editor, unless one was not
// written.
func (a *State) saveAllAndQuit() []Effect {
	if err := a.saveAll(); err != nil {
		return nil
	}
	if d := a.dirtyCount(); d > 0 { // they have no file name to be saved under
		a.status.Fail(msg.Err1(dict.Dict.ExUnnamedUnsaved, d))
		return nil
	}
	return a.exit()
}

// openNamed opens the file at p, from the folder of the editor on, or lets the person
// pick one when p is "".
func (a *State) openNamed(p string) []Effect {
	if p == "" {
		return a.pal.Show(a.root, "")
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(a.root, p)
	}
	a.desk.MarkJump(a.desk.Cur())
	if !a.OpenFile(p) {
		return nil
	}
	return a.SetFocus(regions.FocusEditor)
}

// reloadFile reads the current file from the disk again, whatever is not saved.
func (a *State) reloadFile() {
	t := a.desk.CurTab()
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" {
		return
	}
	if err := t.Reload(); err != nil {
		a.status.Fail(err)
		return
	}
	a.status.Info(msg.T(dict.Dict.ExReloaded))
}

// runInTerminal runs command in the terminal, which it shows; "hide" hides it, and ""
// shows or hides it.
func (a *State) runInTerminal(command string) []Effect {
	if command == "" {
		return a.ToggleTerm()
	}
	if !a.regions.Layout().TermInPane {
		a.SetTerm(true)
		a.SetFocus(regions.FocusTerminal)
	} else if command == "hide" {
		a.out.ui.ShowTerm(false)
		return nil
	}
	a.out.ui.TermRun(command)
	return nil
}

// restartLSP starts the language servers of the open files again.
func (a *State) restartLSP() {
	a.lang.Restart()
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText {
			a.attachLSP(t)
		}
	}
	a.status.Info(msg.T(dict.Dict.ExLSPRestarted))
}

// takeTheme changes to the theme called name, or says that there is none.
func (a *State) takeTheme(name string) {
	if !a.setTheme(name) {
		a.status.Fail(msg.Err2(dict.Dict.ExUnknownTheme, name, strings.Join(theme.Names(), ", ")))
		return
	}
	a.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
}

// reloadConfig reads the settings again. Unlike at startup the editor is running: when
// they cannot be read it keeps those it has and says what is wrong.
func (a *State) reloadConfig() {
	a.trust.RestrictIfNeeded(a.root, a.single)
	cfg, err := config.Load(a.root, a.configOptions())
	if err != nil {
		if ce, ok := errors.AsType[*config.Error](err); ok {
			a.status.Fail(msg.ErrOf(msg.T1[fmt.Stringer](dict.Dict.ConfigErrorReload, ce.Summary())))
		} else {
			a.status.Fail(err)
		}
		return
	}
	a.cfg = cfg
	prhost.UseSettings(cfg, a.build().Config)
	a.out.ui.ConfigRead(a.cfg)
	a.commands = palette.Commands()
	a.lang.Configure(a.cfg)
	a.explorer.UseIcons(a.cfg.Editor.FileIcons)
	// No theme (or an unknown one) falls back to the default theme, as at startup.
	if name := a.cfg.Editor.Theme; name == "" || !a.setTheme(name) {
		a.setTheme(theme.Default().Name)
		if name != "" {
			a.status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
			return
		}
	}
	a.status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(a.cfg.Sources, ", ")))
	a.status.WarnConfig(a.cfg.Warnings)
	a.loadKeymap()
}
