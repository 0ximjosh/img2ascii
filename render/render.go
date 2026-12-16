// Package render paints an img2ascii cell grid into a PNG using the
// monospace face and point size from the Ghostty config.
package render

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"

	img2ascii "img2ascii/package"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// shortcut: 144 DPI is a 2x Retina scale, use the display backing scale on a 1x screen.
const dpi = 144

// WriteFile paints cells into path. cells are indexed cells[x][y].
func WriteFile(path string, cells [][]img2ascii.Cell) error {
	family, sizePt := ghosttyFont()
	ttf := loadTTF(family)
	img, err := Render(cells, ttf, sizePt)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return err
	}
	return f.Close()
}

// Render paints cells, indexed cells[x][y], at sizePt points.
func Render(cells [][]img2ascii.Cell, ttf []byte, sizePt float64) (*image.RGBA, error) {
	if sizePt <= 0 {
		return nil, errors.New("font size must be positive")
	}
	cols, rows, err := gridSize(cells)
	if err != nil {
		return nil, err
	}
	parsed, err := opentype.Parse(ttf)
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size:    sizePt,
		DPI:     dpi,
		Hinting: font.HintingNone,
	})
	if err != nil {
		return nil, err
	}

	cellW, cellH, penX, penY, err := cellMetrics(face)
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, cols*cellW, rows*cellH))
	colors := make([][2]color.RGBA, cols*rows)
	for x := range cols {
		for y := range rows {
			cell := cells[x][y]
			bg, err := parseHex(cell.Background)
			if err != nil {
				return nil, err
			}
			fg, err := parseHex(cell.Foreground)
			if err != nil {
				return nil, err
			}
			colors[y*cols+x] = [2]color.RGBA{bg, fg}
			draw.Draw(img, image.Rect(x*cellW, y*cellH, (x+1)*cellW, (y+1)*cellH), image.NewUniform(bg), image.Point{}, draw.Src)
		}
	}

	drawer := &font.Drawer{Dst: img, Face: face}
	for x := range cols {
		for y := range rows {
			r := cells[x][y].Character
			if r == ' ' || r == 0 {
				continue
			}
			drawer.Src = image.NewUniform(colors[y*cols+x][1])
			drawer.Dot = fixed.Point26_6{
				X: fixed.I(x*cellW) + penX,
				Y: fixed.I(y*cellH) + penY,
			}
			drawer.DrawString(string(r))
		}
	}
	return img, nil
}

func gridSize(cells [][]img2ascii.Cell) (cols, rows int, err error) {
	cols = len(cells)
	if cols == 0 || len(cells[0]) == 0 {
		return 0, 0, errors.New("no cells")
	}
	rows = len(cells[0])
	for _, col := range cells {
		if len(col) != rows {
			return 0, 0, errors.New("jagged cell grid")
		}
	}
	return cols, rows, nil
}

// cellMetrics matches Ghostty: cell size is the rounded ASCII advance and
// line height, and the glyph is centered in that cell.
func cellMetrics(face font.Face) (cellW, cellH int, penX, penY fixed.Int26_6, err error) {
	var maxAdv fixed.Int26_6
	for r := rune(' '); r <= '~'; r++ {
		adv, ok := face.GlyphAdvance(r)
		if ok && adv > maxAdv {
			maxAdv = adv
		}
	}
	if maxAdv == 0 {
		return 0, 0, 0, 0, errors.New("font has no ASCII advances")
	}
	m := face.Metrics()
	faceW := float64(maxAdv) / 64
	faceH := float64(m.Height) / 64
	ascent := float64(m.Ascent) / 64
	descent := float64(m.Descent) / 64
	lineGap := faceH - ascent - descent
	if lineGap < 0 {
		lineGap = 0
	}
	cellW = int(math.Round(faceW))
	cellH = int(math.Round(faceH))
	if cellW < 1 {
		cellW = 1
	}
	if cellH < 1 {
		cellH = 1
	}
	// Baseline is measured from the bottom of the cell. Half the line gap
	// sits above the em box and half below, then the result is nudged so the
	// em box stays centered after the cell height is rounded to pixels.
	faceBaseline := lineGap/2 + descent
	cellBaseline := math.Round(faceBaseline - (float64(cellH)-faceH)/2)
	penX = fixed.Int26_6(math.Round((float64(cellW) - faceW) / 2 * 64))
	penY = fixed.Int26_6(math.Round((float64(cellH) - cellBaseline) * 64))
	return cellW, cellH, penX, penY, nil
}

func parseHex(s string) (color.RGBA, error) {
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b); err != nil || len(s) != 7 {
		return color.RGBA{}, fmt.Errorf("bad color %q", s)
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}
