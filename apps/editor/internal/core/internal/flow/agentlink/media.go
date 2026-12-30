package agentlink

import (
	"path/filepath"
	"strings"
)

// mediaExts are the extensions (lower-case, with the dot) of the files that
// have no lines: a video, a PDF, and an image that picture.Readable does not
// know.
var mediaExts = map[string]bool{
	".mp4": true, ".m4v": true, ".mov": true, ".webm": true, ".ogv": true, ".mkv": true,
	".avif": true, ".pdf": true,
}

// isMedia reports whether path has one of mediaExts.
func isMedia(path string) bool { return mediaExts[strings.ToLower(filepath.Ext(path))] }
