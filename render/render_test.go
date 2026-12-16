package render

import (
	"image"
	"image/color"
	"testing"

	img2ascii "img2ascii/package"
)

func TestRenderPaintsCellsAndGlyphs(t *testing.T) {
	cells := [][]img2ascii.Cell{
		{
			{Background: "#ff0000", Foreground: "#ffffff", Character: ' '},
			{Background: "#0000ff", Foreground: "#ffffff", Character: '1'},
		},
		{
			{Background: "#00ff00", Foreground: "#000000", Character: '0'},
			{Background: "#ffffff", Foreground: "#000000", Character: ' '},
		},
	}
	img, err := Render(cells, jetBrainsMonoTTF, 12)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 2 || b.Dy() < 2 || b.Dx()%2 != 0 || b.Dy()%2 != 0 {
		t.Fatalf("bounds %v", b)
	}
	cellW, cellH := b.Dx()/2, b.Dy()/2
	checks := []struct {
		pt image.Point
		c  color.RGBA
	}{
		{image.Pt(0, 0), color.RGBA{255, 0, 0, 255}},
		{image.Pt(cellW, 0), color.RGBA{0, 255, 0, 255}},
		{image.Pt(0, cellH), color.RGBA{0, 0, 255, 255}},
		{image.Pt(cellW, cellH), color.RGBA{255, 255, 255, 255}},
	}
	for _, check := range checks {
		if got := img.RGBAAt(check.pt.X, check.pt.Y); got != check.c {
			t.Fatalf("pixel %v = %v, want %v", check.pt, got, check.c)
		}
	}
	if !cellHasOther(img, image.Rect(cellW, 0, b.Dx(), cellH), color.RGBA{0, 255, 0, 255}) {
		t.Fatal("glyph was not drawn in the green cell")
	}
	if !cellHasOther(img, image.Rect(0, cellH, cellW, b.Dy()), color.RGBA{0, 0, 255, 255}) {
		t.Fatal("glyph was not drawn in the blue cell")
	}
}

func cellHasOther(img *image.RGBA, r image.Rectangle, bg color.RGBA) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}
