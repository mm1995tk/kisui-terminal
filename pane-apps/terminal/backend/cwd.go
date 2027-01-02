package backend

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// lsofCwd は lsof でプロセスの cwd を読む（macOS で proc_info が使えないときの代わり）。
func lsofCwd(pid int) (string, error) {
	out, err := exec.Command("lsof", "-a", "-d", "cwd", "-Fn", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return "", err
	}
	for l := range strings.SplitSeq(string(out), "\n") {
		if p, ok := strings.CutPrefix(l, "n"); ok && p != "" {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}
