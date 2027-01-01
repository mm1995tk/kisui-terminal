package state

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
)

// previewFront is a testFront that records the images it is told are closed.
type previewFront struct {
	*testFront
	closed []uint32
}

func (f *previewFront) ImageClosed(id uint32) { f.closed = append(f.closed, id) }

// coreWithPreview is a State with a Markdown file that says text open and its
// preview beside it, and dir, the folder it is in, with the image a.png.
func coreWithPreview(t *testing.T, text string) (a *State, f *previewFront, dir string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir = t.TempDir()
	md := filepath.Join(dir, "x.md")
	if err := os.WriteFile(md, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	img, err := os.Create(filepath.Join(dir, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer img.Close()
	if err := png.Encode(img, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	a, front := newTestCore(t, dir, md, 80, 24)
	previewFront2 := previewFront{testFront: front, closed: nil}
	f = &previewFront2
	a.SetPort(f)
	a.settings.Config.Editor.MermaidCommand = "cp " + markdown.ShellQuote(filepath.Join(dir, "a.png")) + " {out}"
	a.Preview().Toggle()
	return a, f, dir
}

// onlyEffect is the one effect in effs, which must be a T.
func onlyEffect[T event.Effect](t *testing.T, effs []event.Effect) T {
	t.Helper()
	if len(effs) == 1 {
		if e, ok := effs[0].(T); ok {
			return e
		}
	}
	t.Fatalf("got %#v", effs)
	panic("unreachable")
}

// A diagram in the preview waits, is drawn and is shown, each step through the
// Effect of the one before.
func TestPreviewDrawsADiagram(t *testing.T) {
	a, _, _ := coreWithPreview(t, "```mermaid\nA-->B\n```\n")
	wait := onlyEffect[event.StartTimer](t, a.PreviewMedia().Sync())
	if wait.After <= 0 {
		t.Fatalf("it is drawn after %v", wait.After)
	}
	if effs := a.HandleEvent(onlyEffect[event.Run](t, a.HandleEvent(wait.Fire)).Run()); effs != nil {
		t.Fatalf("got %#v", effs)
	}
	images := a.previews().Pane(a.desk.CurText(), 40, 20).Preview.Images
	if len(images) != 1 || a.Images().Named(images[0].Image.Blob) == nil {
		t.Fatalf("the diagram is not in the preview: %+v", images)
	}
}

// A diagram whose tab was left while it waited is not drawn.
func TestPreviewDropsADiagramOfAnotherTab(t *testing.T) {
	a, _, dir := coreWithPreview(t, "```mermaid\nA-->B\n```\n")
	wait := onlyEffect[event.StartTimer](t, a.PreviewMedia().Sync())
	other := filepath.Join(dir, "other.txt")
	if err := os.WriteFile(other, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.files().Open(other) {
		t.Fatal("cannot open the other file")
	}
	if effs := a.HandleEvent(wait.Fire); effs != nil || len(markdown.PartsForTest(a.desk.Previews()).Mermaid) != 0 {
		t.Fatalf("got %#v, jobs %v", effs, markdown.PartsForTest(a.desk.Previews()).Mermaid)
	}
}

// An image in the preview is read off the main loop and shown, and the UI is
// told when it leaves the document.
func TestPreviewLoadsAndClosesAnImage(t *testing.T) {
	a, f, dir := coreWithPreview(t, "![alt](a.png)\n")
	if effs := a.HandleEvent(onlyEffect[event.Run](t, a.PreviewMedia().Sync()).Run()); effs != nil {
		t.Fatalf("got %#v", effs)
	}
	shown := a.Images().Named(picture.BlobFile + filepath.Join(dir, "a.png"))
	if shown == nil || len(f.closed) != 0 {
		t.Fatalf("shown %v, closed %v", shown, f.closed)
	}
	a.desk.CurText().Buf.Insert("text ") // it has no line of its own any more
	if effs := a.PreviewMedia().Sync(); effs != nil || !slices.Equal(f.closed, []uint32{shown.Id}) {
		t.Fatalf("got %#v, closed %v, want %d", effs, f.closed, shown.Id)
	}
}
