package shellinit_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/terminal/backend/shellinit"
)

// kisuiExeEnv は、pbcopy・pbpaste が呼ぶ kisui の実行ファイルを渡す環境変数。
const kisuiExeEnv = "KISUI_EXE"

// writeShj は、dir に実行できる shj を置く。
func writeShj(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shj"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// runShell は、Command が作る引数と環境変数でシェル sh を対話シェルとして起動し、
// コマンド script の出力を返す。ユーザーの起動ファイルは home の下にある。
func runShell(t *testing.T, sh, home, script string, extraEnv ...string) string {
	t.Helper()
	path, err := exec.LookPath(sh)
	if err != nil {
		t.Skipf("%s is not installed", sh)
	}
	args, env := shellinit.Command(path, extraEnv, tools)
	args = append(args, "-i", "-c", script)
	cmd := exec.Command(path, args...)
	cmd.Dir = home
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v\n%s", sh, err, out)
	}
	return strings.TrimSpace(string(out))
}

// tools は、シェルに渡す道具（setupShellTest・withShj が決める）。
var tools apphost.PaneTools

// withShj は、このテストの間、シェルに渡す shj のフォルダを dir にする（空なら、同梱の shj が無い）。
func withShj(t *testing.T, dir string) {
	t.Helper()
	old := tools
	tools = apphost.PaneTools{ShjDir: dir, KisuiExe: ""}
	t.Cleanup(func() { tools = old })
}

func setupShellTest(t *testing.T) (home, bundled, other string) {
	t.Helper()
	home = t.TempDir()
	bundled = t.TempDir()
	other = filepath.Join(t.TempDir(), "old")
	writeShj(t, bundled)
	writeShj(t, other)
	withShj(t, bundled)
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("ZDOTDIR", "")
	t.Setenv("ENV", "")
	t.Setenv("BASH_ENV", "")
	return home, bundled, other
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lastValue(env []string, key string) string {
	v := ""
	for _, e := range env {
		if x, ok := strings.CutPrefix(e, key+"="); ok {
			v = x // 後に書いたものが勝つ
		}
	}
	return v
}

// 道具のフォルダを PATH の先頭に足す。もうあるものは 2 回入れない。
func TestCommandPath(t *testing.T) {
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(cache, "kisui-terminal", "shell-integration", "bin") // pbcopy・pbpaste のフォルダ。shj の有無に関係なく足す
	for _, c := range []struct {
		name, shj string
		env       []string
		want      string
	}{
		{name: "no shj", shj: "", env: []string{"A=1"}, want: bin + ":/usr/bin:/bin"},
		{name: "shj", shj: "/shj", env: []string{"A=1"}, want: "/shj:" + bin + ":/usr/bin:/bin"},
		{name: "the PATH of the caller", shj: "/shj", env: []string{"PATH=/x"}, want: "/shj:" + bin + ":/x"},
		{name: "already in the PATH", shj: "/shj", env: []string{"PATH=/shj:/x"}, want: "/shj:" + bin + ":/x"},
	} {
		n := len(c.env)
		_, env := shellinit.Command("/bin/sh", c.env, apphost.PaneTools{ShjDir: c.shj, KisuiExe: "/k/kisui"})
		if got := lastValue(env, "PATH"); got != c.want {
			t.Errorf("%s: PATH = %q, want %q", c.name, got, c.want)
		}
		if got := lastValue(env, kisuiExeEnv); got != "/k/kisui" {
			t.Errorf("%s: %s = %q", c.name, kisuiExeEnv, got)
		}
		if len(c.env) != n {
			t.Errorf("%s: the input env was modified", c.name)
		}
	}
}

// $SHELL と違うシェルを始めるときは、SHELL をそのシェルにする。
func TestCommandSetsShell(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/sh")
	for sh, want := range map[string]string{"/bin/sh": "", "/opt/own": "/opt/own"} {
		if _, env := shellinit.Command(sh, nil, apphost.PaneTools{ShjDir: "", KisuiExe: ""}); lastValue(env, "SHELL") != want {
			t.Errorf("%s: SHELL = %q, want %q", sh, lastValue(env, "SHELL"), want)
		}
	}
}

func TestShellIntegrationZsh(t *testing.T) {
	home, bundled, other := setupShellTest(t)
	// ユーザーの .zshrc が PATH の先頭に別の shj を入れ、別名も定義する
	writeFile(t, filepath.Join(home, ".zshrc"), "export PATH="+other+":$PATH\nalias hello='echo hi'\n")
	got := runShell(t, "zsh", home, "whence -p shj; alias hello; echo ZD=${ZDOTDIR-unset}")
	want := filepath.Join(bundled, "shj") + "\nhello='echo hi'\nZD=unset"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShellIntegrationZshZDOTDIR(t *testing.T) {
	home, bundled, other := setupShellTest(t)
	zd := filepath.Join(home, "zd")
	writeFile(t, filepath.Join(zd, ".zshenv"), "export FROM_ENV=1\n")
	writeFile(t, filepath.Join(zd, ".zshrc"), "export PATH="+other+":$PATH\n")
	got := runShell(t, "zsh", home, "whence -p shj; echo $FROM_ENV $ZDOTDIR", "ZDOTDIR="+zd)
	want := filepath.Join(bundled, "shj") + "\n1 " + zd
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShellIntegrationBash(t *testing.T) {
	home, bundled, other := setupShellTest(t)
	writeFile(t, filepath.Join(home, ".bashrc"), "export PATH="+other+":$PATH\nhello() { echo hi; }\n")
	got := runShell(t, "bash", home, "type -P shj; hello")
	want := filepath.Join(bundled, "shj") + "\nhi"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShellIntegrationFish(t *testing.T) {
	home, bundled, other := setupShellTest(t)
	writeFile(t, filepath.Join(home, ".config", "fish", "config.fish"), "set -gx PATH "+other+" $PATH\nfunction hello; echo hi; end\n")
	got := runShell(t, "fish", home, "command -s shj; hello")
	want := filepath.Join(bundled, "shj") + "\nhi"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// setupClipboardTest は、引数と標準入力を出すだけの偽の kisui を PATH に置き、
// ユーザーの起動ファイルが PATH の先頭に入れる別の pbcopy・pbpaste（macOS の /usr/bin のもの）を other に置く。
func setupClipboardTest(t *testing.T, other string) {
	t.Helper()
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "kisui"), []byte("#!/bin/sh\necho \"kisui $*\" \"$(cat)\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"pbcopy", "pbpaste"} {
		if err := os.WriteFile(filepath.Join(other, name), []byte("#!/bin/sh\necho WRONG_"+name+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", fake+":"+os.Getenv("PATH"))
	t.Setenv(kisuiExeEnv, "")
}

// 欄のシェルでは pbcopy・pbpaste が kisui clipboard copy / paste を呼ぶ。ユーザーの起動ファイルが別の pbcopy を
// 前に出しても、スクリプトの中から呼んでも、同梱の shj が無くても同じ。
func TestShellIntegrationPbcopy(t *testing.T) {
	const script = "echo hi | pbcopy; pbpaste </dev/null; sh -c 'echo yo | pbcopy'"
	const want = "kisui clipboard copy hi\nkisui clipboard paste \nkisui clipboard copy yo"
	rc := map[string]string{
		"zsh":  ".zshrc",
		"bash": ".bashrc",
		"fish": filepath.Join(".config", "fish", "config.fish"),
	}
	for sh, file := range rc {
		for _, noShj := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/noShj=%v", sh, noShj), func(t *testing.T) {
				home, _, other := setupShellTest(t)
				if noShj {
					withShj(t, "")
				}
				setupClipboardTest(t, other)
				line := "export PATH=" + other + ":$PATH\n"
				if sh == "fish" {
					line = "set -gx PATH " + other + " $PATH\n"
				}
				writeFile(t, filepath.Join(home, file), line)
				if got := runShell(t, sh, home, script); got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func TestShellIntegrationPbcopyUnsupportedShell(t *testing.T) {
	home, _, other := setupShellTest(t)
	withShj(t, "")
	setupClipboardTest(t, other)
	args, env := shellinit.Command("/bin/sh", nil, tools)
	if args != nil {
		t.Fatalf("args=%v", args)
	}
	cmd := exec.Command("/bin/sh", "-c", "echo hi | pbcopy")
	cmd.Dir = home
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "kisui clipboard copy hi" {
		t.Fatalf("got %q", got)
	}
}

// pbcopy・pbpaste は、kisui serve が渡す KISUI_EXE の kisui を呼ぶ（PATH に kisui が無くても動く）。
func TestShellIntegrationPbcopyKisuiExe(t *testing.T) {
	home, _, _ := setupShellTest(t)
	exe := filepath.Join(t.TempDir(), "kisui")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho \"exe $*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, env := shellinit.Command("/bin/sh", nil, tools)
	cmd := exec.Command("/bin/sh", "-c", "pbpaste")
	cmd.Dir = home
	cmd.Env = append(os.Environ(), append(env, kisuiExeEnv+"="+exe)...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "exe clipboard paste" {
		t.Fatalf("got %q", got)
	}
}

// KISUI_EXE の kisui が無くなっていたら（更新で入れ替わったなど）、PATH の kisui を呼ぶ。
func TestShellIntegrationPbcopyKisuiExeGone(t *testing.T) {
	home, _, other := setupShellTest(t)
	setupClipboardTest(t, other)
	_, env := shellinit.Command("/bin/sh", nil, tools)
	cmd := exec.Command("/bin/sh", "-c", "echo hi | pbcopy")
	cmd.Dir = home
	cmd.Env = append(os.Environ(), append(env, kisuiExeEnv+"="+filepath.Join(t.TempDir(), "kisui"))...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "kisui clipboard copy hi" {
		t.Fatalf("got %q", got)
	}
}

func TestShellIntegrationUnsupportedShell(t *testing.T) {
	_, bundled, _ := setupShellTest(t)
	args, env := shellinit.Command("/bin/sh", nil, tools)
	if args != nil || lastValue(env, "PATH") == "" || !strings.HasPrefix(lastValue(env, "PATH"), bundled) {
		t.Fatalf("args=%v env=%v", args, env)
	}
}

// ユーザーの .zshenv が ZDOTDIR を設定する（XDG 配置）ときも、その ZDOTDIR の .zshrc が読まれる。
func TestShellIntegrationZshZDOTDIRFromZshenv(t *testing.T) {
	home, bundled, other := setupShellTest(t)
	zd := filepath.Join(home, ".config", "zsh")
	writeFile(t, filepath.Join(home, ".zshenv"), "export ZDOTDIR="+zd+"\n")
	writeFile(t, filepath.Join(home, ".zshrc"), "echo WRONG_HOME_ZSHRC\n")
	writeFile(t, filepath.Join(zd, ".zshrc"), "export PATH="+other+":$PATH\nalias hello='echo hi'\n")
	got := runShell(t, "zsh", home, "whence -p shj; alias hello; echo ZD=$ZDOTDIR")
	want := filepath.Join(bundled, "shj") + "\nhello='echo hi'\nZD=" + zd
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// ptyShell は、疑似端末の上で動く対話シェル。出力は on に渡しながら、全部を溜める。
type ptyShell struct {
	t    *testing.T
	cmd  *exec.Cmd
	ptmx *os.File

	mu   sync.Mutex
	out  strings.Builder
	last time.Time // 最後に出力が来た時刻
	done chan struct{}
}

// startPTYShell は、Command が作る引数と環境変数でシェル sh を、疑似端末の上の対話シェルとして起動する。
// シェルが無いときは t.Skip する。
func startPTYShell(t *testing.T, sh, home string, rows, cols int, on func([]byte)) *ptyShell {
	t.Helper()
	path, err := exec.LookPath(sh)
	if err != nil {
		t.Skipf("%s is not installed", sh)
	}
	args, env := shellinit.Command(path, nil, tools)
	cmd := exec.Command(path, append(args, "-i")...)
	cmd.Dir = home
	cmd.Env = append(append(os.Environ(), env...), "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	if err != nil {
		t.Fatal(err)
	}
	s := &ptyShell{
		t:    t,
		cmd:  cmd,
		ptmx: ptmx,
		last: time.Now(),
		done: make(chan struct{}),
		mu:   sync.Mutex{},
		out:  strings.Builder{},
	}
	go func() {
		defer close(s.done)
		buf := make([]byte, 65536)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				if on != nil {
					on(buf[:n])
				}
				s.mu.Lock()
				s.out.Write(buf[:n])
				s.last = time.Now()
				s.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { ptmx.Close(); cmd.Process.Kill(); cmd.Wait() })
	return s
}

func (s *ptyShell) output() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.out.String()
}

// waitFor は、出力が cond を満たすまで待つ。固定の時間は待たない（CI が混んでいても、出るのを待つ）。
func (s *ptyShell) waitFor(what string, cond func(out string) bool) {
	s.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !cond(s.output()) {
		if time.Now().After(deadline) {
			s.t.Fatalf("timed out waiting for %s; output so far: %q", what, s.output())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// settle は、出力が quiet の間止まるまで待つ。
func (s *ptyShell) settle(quiet time.Duration) {
	s.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		s.mu.Lock()
		idle := time.Since(s.last)
		s.mu.Unlock()
		if idle >= quiet {
			return
		}
		if time.Now().After(deadline) {
			s.t.Fatal("the shell kept printing")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// runShellPTY は、シェル sh を疑似端末の上の対話シェルとして起動し、コマンド cmds を 1 行ずつ、
// 前のコマンドのあとのプロンプト（OSC 133 の A）が出てから打って、シェルが終わるまでの出力を返す。
// A を出さない設定のときはプロンプトを見分けられないので、使わない。
func runShellPTY(t *testing.T, sh, home string, cmds ...string) string {
	t.Helper()
	s := startPTYShell(t, sh, home, 24, 80, nil)
	for i, c := range cmds {
		s.waitFor("a prompt", func(out string) bool { return strings.Count(out, "\x1b]133;A\a") > i })
		s.settle(100 * time.Millisecond)
		s.ptmx.WriteString(c + "\n")
	}
	s.waitFor("the last prompt", func(out string) bool { return strings.Count(out, "\x1b]133;A\a") > len(cmds) })
	s.settle(100 * time.Millisecond)
	s.ptmx.WriteString("exit\n")
	select {
	case <-s.done:
	case <-time.After(10 * time.Second):
		t.Fatal("the shell did not exit")
	}
	return s.output()
}

// osc133 は、出力の中の OSC 133 の印（A・B・C・D;n）を出てきた順に返す。
func osc133(out string) []string {
	var marks []string
	for {
		i := strings.Index(out, "\x1b]133;")
		if i < 0 {
			return marks
		}
		out = out[i+len("\x1b]133;"):]
		j := strings.IndexByte(out, '\a')
		if j < 0 {
			return marks
		}
		marks = append(marks, out[:j])
	}
}

func TestShellIntegrationOSC133(t *testing.T) {
	// 1 つ目のコマンドは成功、2 つ目は失敗する。最初のプロンプトの前には D が無い。
	cases := []struct {
		sh   string
		want []string
	}{
		{"zsh", []string{"A", "B", "C", "D;0", "A", "B", "C", "D;3", "A", "B"}},
		{"bash", []string{"A", "B", "C", "D;0", "A", "B", "C", "D;3", "A", "B"}},
	}
	for _, c := range cases {
		t.Run(c.sh, func(t *testing.T) {
			home, _, _ := setupShellTest(t)
			out := runShellPTY(t, c.sh, home, "true", "(exit 3)")
			got := osc133(out)
			// exit を打ったあとの印は見ない
			if len(got) < len(c.want) || strings.Join(got[:len(c.want)], " ") != strings.Join(c.want, " ") {
				t.Fatalf("marks %q, want prefix %q\n%q", got, c.want, out)
			}
		})
	}
}

// ユーザーの設定がすでに OSC 133 を出しているときは、kisui は足さない。
func TestShellIntegrationOSC133NotDoubled(t *testing.T) {
	cases := []struct {
		sh, rc, file string
	}{
		{"zsh", "_user_precmd() { printf '\\e]133;A\\a' }\nprecmd_functions+=(_user_precmd)\n", ".zshrc"},
		{"zsh", "PS1=$'%{\\e]133;A\\a%}% '\n", ".zshrc"},
		{"bash", "_user_pc() { printf '\\e]133;A\\a'; }\nPROMPT_COMMAND=_user_pc\n", ".bashrc"},
		{"bash", "PS1='\\[\\e]133;A\\a\\]$ '\n", ".bashrc"},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%s-%d", c.sh, i), func(t *testing.T) {
			home, _, _ := setupShellTest(t)
			writeFile(t, filepath.Join(home, c.file), c.rc)
			out := runShellPTY(t, c.sh, home, "true", "true")
			if strings.Contains(out, "133;B") || strings.Contains(out, "133;C") || strings.Contains(out, "133;D") {
				t.Fatalf("kisui added marks on top of the user's: %q", out)
			}
			if !strings.Contains(out, "\x1b]133;A\a") {
				t.Fatalf("the user's own mark is missing: %q", out)
			}
		})
	}
}

// ユーザーの PROMPT_COMMAND がどんな形でも、壊さず、kisui の印も出る。
func TestShellIntegrationOSC133BashPromptCommand(t *testing.T) {
	cases := map[string]string{
		// 元が空のまま足す書き方。; で終わる
		"trailing semicolon": "PROMPT_COMMAND=\"echo UPC1; $PROMPT_COMMAND\"\n",
		"trailing newline":   "PROMPT_COMMAND=$'echo UPC1\\n'\n",
		// -f・-p・-- のような語や、* を含む語があっても、関数の本体を取り違えない
		"words that look like options": "PROMPT_COMMAND='[ -f /nonexistent ] && :; echo -p -- ${HOSTNAME%%.*}; echo UPC1'\n",
	}
	for name, rc := range cases {
		t.Run(name, func(t *testing.T) {
			home, _, _ := setupShellTest(t)
			writeFile(t, filepath.Join(home, ".bashrc"), rc)
			out := runShellPTY(t, "bash", home, "true", "(exit 3)")
			if strings.Contains(out, "syntax error") || !strings.Contains(out, "UPC1") {
				t.Fatalf("the user's PROMPT_COMMAND is broken: %q", out)
			}
			got := osc133(out)
			want := []string{"A", "B", "C", "D;0", "A", "B", "C", "D;3", "A", "B"}
			if len(got) < len(want) || strings.Join(got[:len(want)], " ") != strings.Join(want, " ") {
				t.Fatalf("marks %q, want prefix %q\n%q", got, want, out)
			}
		})
	}
}
