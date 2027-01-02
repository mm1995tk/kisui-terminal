package scene

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
)

// Images is the images that the parts of the screen name (view.Image.Blob).
type Images struct{ desk *desk.State }

// NewImages is the images of what is open in d.
func NewImages(d *desk.State) Images { return Images{desk: d} }

// Preview is the image called blob of the Markdown previews, nil when it is gone.
func (x Images) Preview(blob string) *picture.View { return x.desk.Previews().Image(blob) }

// Named is the image called blob: a local file, which may be open in a tab, or a mermaid
// diagram of the preview. nil when it is gone.
func (x Images) Named(blob string) *picture.View {
	if iv := x.Preview(blob); iv != nil {
		return iv
	}
	if path, ok := strings.CutPrefix(blob, picture.BlobFile); ok {
		for _, t := range x.desk.All() {
			if t.Kind() == desk.TabImage && t.Image().Path == path {
				return t.Image()
			}
		}
	}
	return nil
}
