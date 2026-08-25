// Package img2ascii
package img2ascii

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"math/rand"
	"os"
	"slices"

	"golang.org/x/term"
)

const charset = "01*/\\*!+"

type Pixel struct {
	R, G, B uint32
}

type PixelGroup struct {
	colors []Pixel
}

type Cell struct {
	Background string
	Foreground string
	Character  rune
}

func (p *Pixel) ChangeBrightness(amount int) {
	p.R = uint32(amount + int(p.R))
	p.G = uint32(amount + int(p.G))
	p.B = uint32(amount + int(p.B))
}

func (pg *PixelGroup) Append(p Pixel) {
	pg.colors = append(pg.colors, p)
}

func (pg *PixelGroup) Average() Pixel {
	avg := Pixel{}
	if len(pg.colors) == 0 {
		return avg
	}
	for _, p := range pg.colors {
		avg.R += p.R
		avg.G += p.G
		avg.B += p.B
	}
	avg.R = avg.R / uint32(len(pg.colors))
	avg.G = avg.G / uint32(len(pg.colors))
	avg.B = avg.B / uint32(len(pg.colors))

	return avg
}

func CellMatrixFromPixelMatrix(matrix [][]Pixel, width, height int) [][]Cell {
	randd := rand.New(rand.NewSource(0))
	w, h := len(matrix), len(matrix[0])
	lpad := (w % width) / 2
	tpad := (h % height) / 2
	pixelPerCellW := w / width
	pixelPerCellH := h / height

	cellMatrix := make([][]Cell, width)
	for i := range cellMatrix {
		cellMatrix[i] = make([]Cell, height)
		for j := range height {
			// overlay cell
			dimx := (i * pixelPerCellW) + lpad
			dimy := (j * pixelPerCellH) + tpad
			ranges := []PixelGroup{{}, {}, {}}
			all := PixelGroup{}
			for x := range pixelPerCellW {
				for y := range pixelPerCellH {
					pixel := matrix[dimx+x][dimy+y]
					all.Append(pixel)
					if pixel.R >= pixel.G && pixel.R >= pixel.B {
						ranges[0].Append(pixel)
						continue
					}
					if pixel.B >= pixel.G {
						ranges[1].Append(pixel)
						continue
					}
					ranges[2].Append(pixel)
				}
			}

			slices.SortFunc(ranges, func(a, b PixelGroup) int {
				return cmp.Compare(len(b.colors), len(a.colors))
			})

			backgroundCell := ranges[0].Average()
			idx := 1
			if len(ranges[1].colors) == 0 {
				idx = 0
			}

			foregroundCell := all.Average()
			randomIndex := randd.Intn(len(charset))
			character := rune(charset[randomIndex])
			if idx == 0 {
				character = ' '
			}

			cellMatrix[i][j] = Cell{
				Character:  character,
				Background: fmt.Sprintf("#%02x%02x%02x", backgroundCell.R, backgroundCell.G, backgroundCell.B),
				Foreground: fmt.Sprintf("#%02x%02x%02x", foregroundCell.R, foregroundCell.G, foregroundCell.B),
			}
		}
	}
	return cellMatrix
}

func GetMatrixFromImage(img image.Image) [][]Pixel {
	bounds := img.Bounds()
	w, h := bounds.Max.X, bounds.Max.Y

	matrix := make([][]Pixel, w)
	for i := range matrix {
		matrix[i] = make([]Pixel, h)
		for j := range h {
			r, g, b, _ := img.At(i, j).RGBA()
			matrix[i][j] = Pixel{
				R: r >> 8,
				G: g >> 8,
				B: b >> 8,
			}
		}
	}
	return matrix
}

func GetTerminalSize() (int, int, error) {
	fd := int(os.Stdout.Fd())
	if !term.IsTerminal(fd) {
		return 0, 0, errors.New("not terminal environment")
	}
	return term.GetSize(fd)
}
