// Linear 2D blending example: render named gradient boxes using
// lipgloss.Blend2D and stain.
//
// Ported from charm.land/lipgloss/v2/examples/blending/linear-2d/standalone.
package main

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	gradients := []struct {
		name  string
		stops []color.Color
		angle float64
	}{
		{
			name: "Sunset Diagonal",
			stops: []color.Color{
				lipgloss.Color("#FF6B6B"),
				lipgloss.Color("#FFB74D"),
				lipgloss.Color("#FFDFBA"),
			},
			angle: 45,
		},
		{
			name: "Ocean Wave",
			stops: []color.Color{
				lipgloss.Color("#0077B6"),
				lipgloss.Color("#48CAE4"),
				lipgloss.Color("#ADE8F4"),
			},
			angle: 90,
		},
		{
			name: "Forest Mist",
			stops: []color.Color{
				lipgloss.Color("#228B22"),
				lipgloss.Color("#90EE90"),
				lipgloss.Color("#FFFFE0"),
			},
			angle: 135,
		},
		{
			name: "Purple Dream",
			stops: []color.Color{
				lipgloss.Color("#9370DB"),
				lipgloss.Color("#DDA0DD"),
				lipgloss.Color("#FFB6C1"),
			},
			angle: 180,
		},
		{
			name: "Fire Gradient",
			stops: []color.Color{
				lipgloss.Color("#FF0000"),
				lipgloss.Color("#FFA500"),
				lipgloss.Color("#FFFF00"),
			},
			angle: 225,
		},
	}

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
			BorderForeground(lipgloss.Color("#A0AEC0")).
			MarginBottom(1),
		stain.TrueColor,
	)
	gradientNameStyle := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#CBD5E0")).
			MarginBottom(1),
		stain.TrueColor,
	)

	fmt.Println(titleStyle.Render("2D Color Gradient Examples with Blend2D").String())
	fmt.Println()

	for _, gradient := range gradients {
		const width, height = 30, 12
		blendedColors := lipgloss.Blend2D(width, height, gradient.angle, gradient.stops...)

		// Build the gradient box. Each cell is its own styled "█".
		var box strings.Builder
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				idx := y*width + x
				cell := stain.Compile(
					lipgloss.NewStyle().Foreground(blendedColors[idx]),
					stain.TrueColor,
				)
				box.WriteString(cell.String("█"))
			}
			if y < height-1 {
				box.WriteByte('\n')
			}
		}

		fmt.Println(gradientNameStyle.Render(fmt.Sprintf("%s (Angle: %.0f°)", gradient.name, gradient.angle)).String())
		fmt.Println(gradientStyle.Render(box.String()).String())
	}
}
