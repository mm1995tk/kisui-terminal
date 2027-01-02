package picture_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
)

func TestFit(t *testing.T) {
	picture.SetCellSize(10, 20)
	// a large image shrinks to the box and keeps its aspect ratio
	pw, ph, cols, rows := picture.Fit(2000, 1000, 50, 40)
	if pw != 500 || ph != 250 || cols != 50 || rows != 13 {
		t.Errorf("large: %d×%d px on %d×%d cells", pw, ph, cols, rows)
	}
	// a small image is never enlarged
	pw, ph, cols, rows = picture.Fit(32, 16, 50, 40)
	if pw != 32 || ph != 16 || cols != 4 || rows != 1 {
		t.Errorf("small: %d×%d px on %d×%d cells", pw, ph, cols, rows)
	}
}

func TestFromData(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	v := picture.FromData("page.png", b.Bytes())
	if v.Err != nil || v.Format != "png" || v.Name() != "page.png" || v.Img.Bounds().Dx() != 4 {
		t.Errorf("view = %+v", v)
	}
}

// An image whose header claims more pixels than the limit is not decoded.
func TestDecodeChecksTheSize(t *testing.T) {
	pngOf := func(w, h uint32) []byte {
		var b bytes.Buffer
		b.Write([]byte("\x89PNG\r\n\x1a\n"))
		ihdr := make([]byte, 13)
		binary.BigEndian.PutUint32(ihdr[0:], w)
		binary.BigEndian.PutUint32(ihdr[4:], h)
		ihdr[8], ihdr[9] = 8, 6 // 8 bits, RGBA
		binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
		chunk := append([]byte("IHDR"), ihdr...)
		b.Write(chunk)
		binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
		return b.Bytes()
	}
	v := picture.FromData("big.png", pngOf(100000, 100000))
	if v.Img != nil || v.Err == nil {
		t.Fatalf("a huge image was decoded: %v", v.Err)
	}
}
