package tty_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creack/pty"
	"golang.org/x/image/bmp"

	"github.com/mm1995tk/kisui-terminal/app/cli/internal/tty"
)

func writeImage(t *testing.T, name string, enc func(*os.File, image.Image) error) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	p := filepath.Join(t.TempDir(), name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := enc(f, img); err != nil {
		t.Fatal(err)
	}
	return p
}

// On a terminal, PNG, JPEG and BMP become the escape sequence of an image, as
// wide as the terminal when they are wider. SVG, a file that is not an image
// and a stdout that is not a terminal are left to the pane.
func TestInlineImage(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skip("no pty:", err)
	}
	defer master.Close()
	defer slave.Close()
	if err := pty.Setsize(slave, &pty.Winsize{Rows: 24, Cols: 30, X: 300, Y: 240}); err != nil {
		t.Fatal(err)
	}
	fd := int(slave.Fd())

	for name, enc := range map[string]func(*os.File, image.Image) error{
		"a.png": func(f *os.File, i image.Image) error { return png.Encode(f, i) },
		"a.jpg": func(f *os.File, i image.Image) error { return jpeg.Encode(f, i, nil) },
		"a.bmp": func(f *os.File, i image.Image) error { return bmp.Encode(f, i) },
		"noext": func(f *os.File, i image.Image) error { return png.Encode(f, i) },
	} {
		seq, ok := tty.InlineImage(fd, writeImage(t, name, enc), 16<<20)
		if !ok {
			t.Errorf("%s: not inline", name)
			continue
		}
		// 300 px / 30 columns = 10 px a cell: 400 px is 40 cells, but the terminal has 30.
		if !strings.HasPrefix(string(seq), "\x1b_Ga=T,f=100,q=2,m=") || !strings.Contains(string(seq[:40]), ",c=30;") || !bytes.HasSuffix(seq, []byte("\x1b\\\n")) {
			t.Errorf("%s: %q", name, seq[:40])
		}
	}

	svg := filepath.Join(t.TempDir(), "a.svg")
	os.WriteFile(svg, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o644)
	if _, ok := tty.InlineImage(fd, svg, 16<<20); ok {
		t.Error("svg is inline")
	}
	if _, ok := tty.InlineImage(fd, filepath.Join(t.TempDir(), "none.png"), 16<<20); ok {
		t.Error("a missing file is inline")
	}
	p := writeImage(t, "a.png", func(f *os.File, i image.Image) error { return png.Encode(f, i) })
	if _, ok := tty.InlineImage(fd, "/dev/null", 16<<20); ok {
		t.Error("not an image is inline")
	}
	if _, ok := tty.InlineImage(fd, p, 100); ok {
		t.Error("a PNG over the limit is inline")
	}
	f, _ := os.Create(filepath.Join(t.TempDir(), "x"))
	defer f.Close()
	if _, ok := tty.InlineImage(int(f.Fd()), p, 16<<20); ok {
		t.Error("a file as stdout is inline")
	}
}

// A JPEG under the limit that becomes a PNG over it opens in a pane.
func TestInlineImageTooBigAfterConversion(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skip("no pty:", err)
	}
	defer master.Close()
	defer slave.Close()
	if err := pty.Setsize(slave, &pty.Winsize{Rows: 24, Cols: 30}); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	rng := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix { // noise: a JPEG at low quality is smaller than the PNG of it, the other way round for a smooth image
		img.Pix[i] = byte(rng.Uint32())
	}
	jp := writeImage(t, "n.jpg", func(f *os.File, _ image.Image) error { return jpeg.Encode(f, img, &jpeg.Options{Quality: 10}) })
	pn := writeImage(t, "n.png", func(f *os.File, _ image.Image) error { return png.Encode(f, img) })
	jst, _ := os.Stat(jp)
	pst, _ := os.Stat(pn)
	if jst.Size() >= pst.Size() {
		t.Fatalf("the test image: jpeg %d, png %d", jst.Size(), pst.Size())
	}
	fd := int(slave.Fd())
	if _, ok := tty.InlineImage(fd, jp, int(jst.Size()+pst.Size())/2); ok {
		t.Error("a PNG over the limit is inline")
	}
	if _, ok := tty.InlineImage(fd, jp, int(pst.Size())+1000); !ok {
		t.Error("under the limit is not inline")
	}
}
