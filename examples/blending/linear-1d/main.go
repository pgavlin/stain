// Linear 1D blending example: render a series of color gradient bars
// using lipgloss.Blend1D and stain to render each block.
//
// Ported from charm.land/lipgloss/v2/examples/blending/linear-1d/standalone.
package main

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

var gradients = [][]color.Color{
	{
		lipgloss.Color("#FF6B6B"), // Coral
		lipgloss.Color("#FFB74D"), // Orange
		lipgloss.Color("#FFDFBA"), // Peach
	},
	{
		lipgloss.Color("#0077B6"), // Deep Blue
		lipgloss.Color("#48CAE4"), // Sky Blue
		lipgloss.Color("#ADE8F4"), // Light Blue
	},
	{
		lipgloss.Color("#228B22"), // Forest Green
		lipgloss.Color("#90EE90"), // Light Green
		lipgloss.Color("#FFFFE0"), // Cream
	},
	{
		lipgloss.Color("#9370DB"), // Medium Purple
		lipgloss.Color("#DDA0DD"), // Plum
		lipgloss.Color("#FFB6C1"), // Light Pink
	},
	{
		lipgloss.Color("#9900FF"), // Purple
		lipgloss.Color("#00FA68"), // Lime
		lipgloss.Color("#ED5353"), // Red
	},
}

func main() {
	titleStyle := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E2E8F0")).
			MarginBottom(1).
			Align(lipgloss.Center),
		stain.TrueColor,
	)

	gradientStyle := stain.Compile(
		lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#A0AEC0")),
		stain.TrueColor,
	)

	fmt.Println(titleStyle.Render("Color Gradient Examples with Blend1D").String())

	for _, gradient := range gradients {
		blendedColors := lipgloss.Blend1D(40, gradient...)

		// Build the gradient bar by concatenating styled "█" graphemes.
		// Each cell needs its own foreground, so we render via a fresh
		// stain.Style per color. For a real app you'd cache these.
		var bar strings.Builder
		for _, c := range blendedColors {
			block := stain.Compile(
				lipgloss.NewStyle().Foreground(c),
				stain.TrueColor,
			)
			bar.WriteString(block.String("█"))
		}

		fmt.Println(gradientStyle.Render(bar.String()).String())
	}
}
