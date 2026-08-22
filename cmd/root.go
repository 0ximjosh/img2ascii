// Package cmd
package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"os"
	"slices"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	_ "image/jpeg" // Registers JPEG decoder
	_ "image/png"  // Registers PNG decoder
)

var outFlag string

type Pixel struct {
	R, G, B, A uint32
}

type Cell struct {
	Background string
	Foreground string
	Character  rune
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "img2ascii",
	Short: "",
	Args:  cobra.ExactArgs(1),
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Println("Failed opening image file, exiting")
			return err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			fmt.Println("Failed reading file as image, is it an image?")
			return err
		}
		bounds := img.Bounds()
		w, h := bounds.Max.X, bounds.Max.Y

		matrix := make([][]Pixel, w)
		for i := range matrix {
			matrix[i] = make([]Pixel, h)
			for j := range h {
				r, g, b, a := img.At(i, j).RGBA()
				matrix[i][j] = Pixel{
					R: r >> 8,
					G: g >> 8,
					B: b >> 8,
					A: a >> 8,
				}
			}
		}

		// Use the file descriptor for standard output (os.Stdout)
		fd := int(os.Stdout.Fd())

		// Optional: Check if the file descriptor is actually a terminal
		if !term.IsTerminal(fd) {
			fmt.Println("Not running in a terminal.")
			return errors.New("not terminal environment")
		}

		// Fetch dimensions
		width, height, err := term.GetSize(fd)
		if err != nil {
			fmt.Printf("Error getting terminal size: %v\n", err)
			return err
		}

		if width > w || height > h {
			fmt.Println("Image is smaller than screen")
			return errors.New("image is smaller than terminal screen")
		}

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
				rs := []Pixel{}
				gs := []Pixel{}
				bs := []Pixel{}
				for x := range pixelPerCellW {
					for y := range pixelPerCellH {
						pixel := matrix[dimx+x][dimy+y]
						if pixel.R >= pixel.G && pixel.R >= pixel.B {
							rs = append(rs, pixel)
							continue
						}
						if pixel.B >= pixel.G {
							bs = append(bs, pixel)
							continue
						}
						gs = append(gs, pixel)
					}
				}
				ranges := [][]Pixel{
					rs, gs, bs,
				}

				slices.SortFunc(ranges, func(a, b []Pixel) int {
					return cmp.Compare(len(b), len(a))
				})

				backgroundCell := Pixel{}
				for _, p := range ranges[0] {
					backgroundCell.A += p.A
					backgroundCell.R += p.R
					backgroundCell.G += p.G
					backgroundCell.B += p.B
				}
				backgroundCell.R = backgroundCell.R / uint32(len(ranges[0]))
				backgroundCell.G = backgroundCell.G / uint32(len(ranges[0]))
				backgroundCell.B = backgroundCell.B / uint32(len(ranges[0]))
				backgroundCell.A = backgroundCell.A / uint32(len(ranges[0]))

				foregroundCell := Pixel{}
				for _, p := range ranges[1] {
					foregroundCell.A += p.A
					foregroundCell.R += p.R
					foregroundCell.G += p.G
					foregroundCell.B += p.B
				}

				total := 1
				if len(ranges[1]) != 0 {
					total = len(ranges[1])
				}

				foregroundCell.R = foregroundCell.R / uint32(total)
				foregroundCell.G = foregroundCell.G / uint32(total)
				foregroundCell.B = foregroundCell.B / uint32(total)
				foregroundCell.A = foregroundCell.A / uint32(total)

				cellMatrix[i][j] = Cell{
					Character:  '1',
					Background: fmt.Sprintf("#%02x%02x%02x", backgroundCell.R, backgroundCell.G, backgroundCell.B),
					Foreground: fmt.Sprintf("#%02x%02x%02x", foregroundCell.R, foregroundCell.G, foregroundCell.B),
				}
			}
		}

		for i := range height {
			for j := range width {
				style := lipgloss.NewStyle().Background(lipgloss.Color(cellMatrix[j][i].Background)).Foreground(lipgloss.Color(cellMatrix[j][i].Foreground))
				fmt.Print(style.Render(string(cellMatrix[j][i].Character)))
			}
			fmt.Println()
		}

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&outFlag, "out", "o", "out.png", "Output file for image")
}
