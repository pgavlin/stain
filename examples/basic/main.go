// Basic stain example: compile a lipgloss style and render some content.
package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}

	// Build a lipgloss style as you normally would.
	lglStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(red).
		Background(blue).
		Padding(1, 2).
		Border(lipgloss.NormalBorder()).
		BorderForeground(red)

	// Compile the style once for the desired color profile.
	// In a real app, do this at startup and reuse the *Style across renders.
	style := stain.Compile(lglStyle, stain.TrueColor)

	// Render content. Render allocates a new Block.
	block := style.Render("Hello, stain!")

	// Block carries the rendered bytes plus dimensions.
	fmt.Println(block.String())
	fmt.Printf("\nDimensions: %d×%d\n", block.Width(), block.Height())

	// In a hot loop, reuse a Block to avoid allocation:
	var b stain.Block
	for _, msg := range []string{"first", "second", "third"} {
		style.RenderTo(&b, msg)
		fmt.Println(b.String())
	}
}
