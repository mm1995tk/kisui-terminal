package backend

import (
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/support/regular"
)

// fileKind is a kind of pane that shows one file (video, image, pdf). To add a
// kind, add one entry to fileKinds, the kind to ExtraPane in app/desktop/src/infrastructure/rpc/protocol.ts
// and a view in pane-apps/media-viewer/ui (see docs/design/gui-protocol.md).
type fileKind struct {
	// mime maps a lower-case extension (with the dot) to the media type. The GUI
	// has its own copy and decides the type it shows a file as from that copy
	// (FILE_MIME in pane-apps/media-viewer/ui/features/media.ts; its test fails when the
	// two differ).
	mime map[string]string
	// maxSize is the largest file the pane opens, in bytes (0: no limit here;
	// the GUI has its own limit, MAX_BYTES in pane-apps/media-viewer/ui/features/media.ts: keep them equal).
	maxSize int64
}

// fileKinds are the kinds of panes that show a file, by name.
var fileKinds = map[string]fileKind{
	"video": {mime: map[string]string{
		".mp4":  "video/mp4",
		".m4v":  "video/mp4",
		".mov":  "video/quicktime",
		".webm": "video/webm",
		".ogv":  "video/ogg",
		".mkv":  "video/x-matroska",
	}, maxSize: 0},
	"image": {maxSize: 64 << 20, mime: map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".webp": "image/webp",
		".avif": "image/avif",
		".bmp":  "image/bmp",
		".svg":  "image/svg+xml",
	}},
	"pdf": {maxSize: 128 << 20, mime: map[string]string{
		".pdf": "application/pdf",
	}},
}

// sniffLen is how much of a file detectFileKind reads when the extension does
// not say the kind (as much as http.DetectContentType looks at).
const sniffLen = 512

// detectFileKind is the kind (a key of fileKinds) and the media type of the file
// at path: by its extension, or else by its first bytes (http.DetectContentType)
// when they are one of the media types of a kind. It returns "" when the file is
// none of them.
func detectFileKind(path string) (kind, mime string) {
	ext := strings.ToLower(filepath.Ext(path))
	for k, fk := range fileKinds {
		if m := fk.mime[ext]; m != "" {
			return k, m
		}
	}
	f, _, err := regular.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	buf := make([]byte, sniffLen)
	n, _ := io.ReadFull(f, buf)
	m, _, _ := strings.Cut(http.DetectContentType(buf[:n]), ";")
	for k, fk := range fileKinds {
		if slices.Contains(slices.Collect(maps.Values(fk.mime)), m) {
			return k, m
		}
	}
	return "", ""
}
