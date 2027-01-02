package apphost

import (
	"os"
	"slices"
	"strings"
)

// PrependPath は、dir を env の PATH の先頭に足す。PATH にすでにあれば、そこからは除く。
func PrependPath(env []string, dir string) []string {
	path := os.Getenv("PATH")
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			path = v
		}
	}
	parts := []string{dir}
	if path != "" {
		for p := range strings.SplitSeq(path, string(os.PathListSeparator)) {
			if p != dir {
				parts = append(parts, p)
			}
		}
	}
	return append(slices.Clone(env), "PATH="+strings.Join(parts, string(os.PathListSeparator)))
}
