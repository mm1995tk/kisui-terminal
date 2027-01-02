// Package locale gives a shell a UTF-8 locale when its environment has none.
package locale

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// System is what the locale of a machine is decided from.
type System struct {
	GOOS     string
	Language func() string     // the system language, such as "ja_JP"; "" when unknown
	Has      func(string) bool // whether the system has the locale
}

// Here is this machine.
func Here() System { return System{GOOS: runtime.GOOS, Language: appleLocale, Has: localeExists} }

// Fill adds a UTF-8 LANG to env when none of LANG, LC_ALL and LC_CTYPE is
// set (an app started from Finder has none on macOS). Without a locale the
// shell does not read UTF-8, and zsh miscounts the width of the prompt. A
// locale that is already set is left alone.
func (s System) Fill(env []string) []string {
	if s.GOOS != "darwin" {
		return env
	}
	for _, e := range env {
		for _, k := range []string{"LANG=", "LC_ALL=", "LC_CTYPE="} {
			if strings.HasPrefix(e, k) && len(e) > len(k) {
				return env
			}
		}
	}
	lang := "en_US.UTF-8"
	if l := strings.TrimSpace(s.Language()); l != "" {
		if i := strings.IndexAny(l, "@."); i >= 0 {
			l = l[:i]
		}
		if c := l + ".UTF-8"; l != "" && s.Has(c) {
			lang = c
		}
	}
	return append(env, "LANG="+lang)
}

// appleLocale is the system language, such as "ja_JP".
func appleLocale() string {
	out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// localeExists reports whether the system has the locale (macOS keeps them in
// /usr/share/locale).
func localeExists(name string) bool {
	st, err := os.Stat("/usr/share/locale/" + name)
	return err == nil && st.IsDir()
}
