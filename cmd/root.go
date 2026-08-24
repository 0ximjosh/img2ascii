// Package cmd
package cmd

import (
	"errors"
	"fmt"
	"image"
	"os"

	img2ascii "img2ascii/package"

	_ "image/jpeg" // Registers JPEG decoder
	_ "image/png"  // Registers PNG decoder

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
)

var outFlag string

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

		width, height, err := img2ascii.GetTerminalSize()
		if err != nil {
			return err
		}

		matrix := img2ascii.GetMatrixFromImage(img)

		if width > len(matrix) || height > len(matrix[0]) {
			fmt.Println("Image is smaller than screen")
			return errors.New("image is smaller than terminal screen")
		}

		cellMatrix := img2ascii.CellMatrixFromPixelMatrix(matrix, width, height)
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
