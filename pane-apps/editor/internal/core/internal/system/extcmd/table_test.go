package extcmd_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
)

// How a command runs in a folder that is not trusted: with its arguments and
// the restriction's environment, or not at all. gh is left to choose among
// the hosts the user logged in to; tea runs only when the arguments name the
// server of origin, and only for the API; glab does not run, named or not.
func TestRestrictedArgs(t *testing.T) {
	for _, args := range [][]string{
		{"gh", "pr", "list", "--limit", "100", "--json", "number,title"},
		{"gh", "pr", "list", "--head", "feature", "--json", "number,title"},
		{"gh", "pr", "view", "--json", "id,number"},
		{"gh", "pr", "view", "7", "--json", "id,number"},
		{"gh", "api", "graphql", "--input", "-"},
		{"tea", "api", "--remote", "origin", "--include", "--method", "GET", "version"},
	} {
		got, env, err := extcmd.RestrictedArgs(args[0], args[1:])
		if err != nil || !env || strings.Join(got, " ") != strings.Join(args[1:], " ") {
			t.Errorf("%v: %v, %v, %v", args, got, env, err)
		}
	}
	for _, args := range [][]string{
		{"gh", "pr", "checkout", "7"},
		{"gh", "repo", "clone", "o/r"},
		{"gh", "auth", "token"},
		{"gh", "api", "repos/o/r"},
		{"gh", "pr"},
		{"gh"},
		{"tea", "pr", "checkout", "7"},
		{"tea", "pulls", "checkout", "7"},
		{"tea", "clone", "o/r"},
		{"tea", "login", "add"},
		{"tea"},
		{"tea", "clone", "--remote", "origin", "o/r"},
		{"tea", "api", "--include", "--method", "GET", "version"},
		{"tea", "api", "--remote", "upstream", "--method", "GET", "version"},
		{"tea", "api", "--remote", "origin", "--login", "other", "version"},
		{"tea", "api", "--remote", "origin", "-R", "upstream", "version"},
		{"tea", "api", "--remote", "origin", "--repo=o/r", "version"},
		{"glab", "api", "--hostname", "gitlab.com", "--method", "GET", "version"},
		{"glab", "api", "--method", "GET", "version"},
		{"glab", "mr", "checkout", "7"},
		{"glab", "mr", "checkout", "7", "--repo", "https://gitlab.com/g/r"},
	} {
		if _, _, err := extcmd.RestrictedArgs(args[0], args[1:]); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("%v: err = %v", args, err)
		}
	}
}

// A command the table does not have does not run in a folder that is not
// trusted.
func TestCommandNotInTheTable(t *testing.T) {
	for _, name := range []string{"sh", "ssh", "hg", "glab2", "curl", ""} {
		if _, _, err := extcmd.RestrictedArgs(name, []string{"version"}); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("%q: err = %v", name, err)
		}
	}
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "ran")
	for _, mode := range []extcmd.Mode{extcmd.Full, extcmd.Guard} {
		extcmd.Restrict(root, mode)
		if _, err := extcmd.Run(root, nil, "sh", "-c", "touch "+marker); !errors.Is(err, extcmd.ErrRestricted) {
			t.Errorf("mode %d: err = %v", mode, err)
		}
	}
	extcmd.Restrict(root, extcmd.Off)
	if _, err := os.Stat(marker); err == nil {
		t.Error("the command ran in a folder that is not trusted")
	}
	// a trusted folder runs it
	if _, err := extcmd.Run(root, nil, "sh", "-c", "touch "+marker); err != nil {
		t.Fatal(err)
	}
}
