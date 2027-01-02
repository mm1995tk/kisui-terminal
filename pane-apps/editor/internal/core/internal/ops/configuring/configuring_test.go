package configuring_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/opstest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// project is a folder whose settings are config, which is trusted or not, with what reads them.
type project struct {
	opstest.Folder
	configuring.Configuration
	inUse *configuring.InUse
	trust configuring.FolderTrust
	state *trust.State
	panel *search.Panel
}

// configured is a folder with the settings config, in an otherwise empty home.
func configured(t *testing.T, config string, trusted bool) project {
	t.Helper()
	return configuredIn(t, config, trusted, false)
}

// configuredIn is configured, in single-file mode or not.
func configuredIn(t *testing.T, config string, trusted, single bool) project {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, home)
	}
	f := opstest.Open(t, map[string]string{".shijimi-editor/config.toml": config})
	build := settings.Options{DirSuffix: "", Sections: nil, NoProject: false}
	if trusted {
		if err := trust.Add(build, f.Root); err != nil {
			t.Fatal(err)
		}
	}
	state := trust.Open(build, f.Root)
	inUse := &configuring.InUse{Config: new(settings.Config), Commands: nil}
	c := configuring.NewConfiguration(
		inUse, build, f.Root, single, &state, f.Status, f.UI, f.Lang, f.Tree,
		f.Keys,
	)
	panel, pulls := search.NewPanel(settings.Search{Include: nil, Exclude: nil}), pullreq.New(f.Root, worktree.Repo{Top: "", Branch: ""})
	return project{
		Folder: f, Configuration: c, inUse: inUse, state: &state, panel: panel,
		trust: configuring.NewFolderTrust(&state, c, f.Disk.Servers, panel, f.Tree, f.Desk, &pulls, f.Status, f.Root),
	}
}

// writes changes the settings of the folder.
func (p project) writes(t *testing.T, config string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(p.Root, ".shijimi-editor", "config.toml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReloadTellsWhoFollowsTheSettings(t *testing.T) {
	p := configured(t, "[editor]\ntheme = \"light-plus\"\nfile-icons = true\n", true)
	p.Reload()
	if p.inUse.Config.Editor.Theme != "light-plus" || len(p.inUse.Commands) != len(palette.Commands()) || !p.Tree.Icons() {
		t.Errorf("theme %q, %d commands, icons %v", p.inUse.Config.Editor.Theme, len(p.inUse.Commands), p.Tree.Icons())
	}
	if want := []string{"settings read", "theme light-plus"}; !slices.Equal(p.UI.Told, want) {
		t.Errorf("the UI is told %q, want %q", p.UI.Told, want)
	}
	if language.ServersForTest(p.Lang).Cfg != p.inUse.Config {
		t.Error("the language servers follow other settings")
	}
	if p.Status.Bad() {
		t.Errorf("the status line says %q", p.Status.Msg())
	}
}

// Settings that cannot be read leave those that are used.
func TestReloadKeepsTheSettingsWhenTheyAreBroken(t *testing.T) {
	p := configured(t, "[editor]\nline-number = \"relative\"\n", true)
	p.Reload()
	used := p.inUse.Config
	p.UI.Told = nil
	for config, want := range map[string]string{
		"[editor\n": "config.toml",
		"[editor]\nline-number = \"absolute\"\nfile-icons = 3\n": "config.toml:3",
	} {
		p.writes(t, config)
		p.Reload()
		if p.inUse.Config != used || p.UI.Told != nil || !p.Status.Bad() || !strings.Contains(p.Status.Msg().String(), want) {
			t.Errorf("replaced %v, told %q, the status line says %q", p.inUse.Config != used, p.UI.Told, p.Status.Msg())
		}
	}
}

func TestReloadWithAnUnknownTheme(t *testing.T) {
	p := configured(t, "[editor]\ntheme = \"nope\"\n", true)
	p.Reload()
	p.Says(t, dict.Current().ExUnknownThemeDefault("nope"), true)
	if want := []string{"settings read", "theme " + theme.Default().Name}; !slices.Equal(p.UI.Told, want) {
		t.Errorf("the UI is told %q, want %q", p.UI.Told, want)
	}
}

// What the project says is read once the folder is trusted, and not before.
func TestTrustReadsWhatWasLeftOut(t *testing.T) {
	p := configured(t, "[editor]\nline-number = \"relative\"\n[search]\nexclude = [\"vendor/**\"]\n", false)
	p.Reload()
	if got := p.inUse.Config.Editor.LineNumber; got != "absolute" {
		t.Fatalf("before the answer: line-number = %q", got)
	}
	p.trust.Command()
	p.trust.Key("esc")
	if got := p.inUse.Config.Editor.LineNumber; got != "absolute" || !p.state.Restricted() {
		t.Errorf("not trusted: line-number = %q, restricted %v", got, p.state.Restricted())
	}
	p.trust.Command()
	p.trust.Key("j")
	p.trust.Key("enter")
	if got := p.inUse.Config.Editor.LineNumber; got != "relative" || p.state.Restricted() {
		t.Errorf("trusted: line-number = %q, restricted %v", got, p.state.Restricted())
	}
	if got := p.panel.In(search.FExclude).Value(); got != "vendor/**" {
		t.Errorf("the search excludes %q", got)
	}
	p.Says(t, dict.Current().TrustTrusted(p.Root), false)
	p.trust.Command()
	p.Says(t, dict.Current().TrustAlready(p.Root), false)
}

func TestTrustKeepsTheMistakeInTheSettings(t *testing.T) {
	p := configured(t, "[editor\n", false)
	p.trust.Command()
	p.trust.Key("j")
	p.trust.Key("enter")
	if p.state.Restricted() || !p.Status.Bad() || !strings.Contains(p.Status.Msg().String(), "config.toml") {
		t.Errorf("restricted %v, the status line says %q", p.state.Restricted(), p.Status.Msg())
	}
}

// An answer that could not be kept is told, and the folder is trusted until the editor ends.
func TestTrustThatIsNotKept(t *testing.T) {
	p := configured(t, "", false)
	file := p.At("file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", file)
	p.trust.Command()
	p.trust.Key("j")
	p.trust.Key("enter")
	if p.state.Restricted() || !p.Status.Bad() || !dicttest.Is(p.Status.Msg(), dict.Dict.TrustErrorSave) {
		t.Errorf("restricted %v, the status line says %q", p.state.Restricted(), p.Status.Msg())
	}
}

func TestSingleFileModeAsksForNoTrust(t *testing.T) {
	p := configuredIn(t, "", false, true)
	if p.trust.Command(); p.state.Ask() != nil {
		t.Error("asked")
	}
}

func TestChoosingATheme(t *testing.T) {
	f := opstest.Open(t, nil)
	pal := ops.NewPalette()
	x := configuring.NewThemes(f.UI, f.Status, pal)
	x.Choose("light")
	x.Choose("nope")
	if want := []string{"theme light-plus"}; !slices.Equal(f.UI.Told, want) || !f.Status.Bad() {
		t.Errorf("the UI is told %q, want %q; the status line says %q", f.UI.Told, want, f.Status.Msg())
	}
	f.UI.Told = nil
	x.Choose("")
	names := theme.Names()
	if !pal.Open() || len(pal.Rows()) != len(names) || f.UI.Told != nil {
		t.Fatalf("open %v with %d rows, told %q", pal.Open(), len(pal.Rows()), f.UI.Told)
	}
	pal.Picked(1)
	if want := []string{"theme " + names[1]}; !slices.Equal(f.UI.Told, want) || f.Status.Bad() {
		t.Errorf("the UI is told %q, want %q", f.UI.Told, want)
	}
}
