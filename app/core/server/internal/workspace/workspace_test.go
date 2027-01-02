package workspace_test

import (
	"testing"
)

// 見せるパスは、ホームの中なら ~ から書く。
func TestDisplayPath(t *testing.T) {
	for _, c := range []struct{ p, home, want string }{
		{"/home/me/workspaces/x", "/home/me", "~/workspaces/x"},
		{"/home/me", "/home/me", "~"},
		{"/home/mex/y", "/home/me", "/home/mex/y"},
		{"/etc/nginx", "/home/me", "/etc/nginx"},
		{"/etc/nginx", "", "/etc/nginx"},
		{"/etc/nginx", "/", "/etc/nginx"},
	} {
		t.Setenv("HOME", c.home)
		if got := folderInfo(c.p).Display; got != c.want {
			t.Errorf("%q with the home %q is shown as %q, want %q", c.p, c.home, got, c.want)
		}
	}
}
