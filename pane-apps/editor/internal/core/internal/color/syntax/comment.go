package syntax

import (
	"path/filepath"
	"strings"
)

// CommentPrefix is the line comment token for a file, or "".
func CommentPrefix(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".c", ".h", ".cpp", ".hpp", ".cc",
		".java", ".rs", ".swift", ".kt", ".scala", ".cs", ".dart", ".zig", ".php", ".jsonc":
		return "//"
	case ".py", ".sh", ".bash", ".zsh", ".rb", ".yaml", ".yml", ".toml", ".nix",
		".pl", ".r", ".conf", ".ini", ".mk", ".dockerfile", ".fish", ".ps1":
		return "#"
	case ".lua", ".sql", ".hs", ".elm":
		return "--"
	case ".vim":
		return "\""
	case ".lisp", ".el", ".clj", ".scm":
		return ";"
	}
	switch filepath.Base(path) {
	case "Makefile", "makefile", "Dockerfile", ".gitignore", ".env":
		return "#"
	}
	return ""
}
