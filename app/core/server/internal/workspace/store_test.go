package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/server/internal/workspace"
)

// 名前をつけていない保存は、名前の項目の無い（前の版の）形のまま読める。
func TestLoadStateWithoutLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspaces.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"workspaces":[{"id":"w1","folder":"/tmp"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	l, err := workspace.LoadState(path)
	if err != nil || len(l) != 1 || l[0].Label != "" {
		t.Fatalf("loadState: %v %+v", err, l)
	}
}
