//go:build !linux && !darwin

package backend

// shellCwd はプロセス pid の cwd を読む。
func shellCwd(pid int) (string, error) { return lsofCwd(pid) }
