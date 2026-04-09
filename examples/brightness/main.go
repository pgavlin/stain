// Brightness example: progressive Lighten and Darken variations of base
// colors, rendered as block bars.
//
// Ported from charm.land/lipgloss/v2/examples/brightness. Each block style
// is compiled on the fly because each step uses a different color — for a
// hot loop you'd cache them, but here we just print once.
package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	baseColors := []struct {
		name  string
		color color.Color
	}{
		{"Red", lipgloss.Color("#FF0000")},
		{"Blue", lipgloss.Color("#0066FF")},
		{"Green", lipgloss.Color("#00FF00")},
		{"Gray", lipgloss.Color("#808080")},
	}

	// 5% per step, 20 steps.
	const percentage = 0.05
	const steps = 20

	colorNameStyle := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E2E8F0")),
		stain.TrueColor,
	)

	for _, bc := range baseColors {
		fmt.Println(colorNameStyle.Render(bc.name).String())

		// Lightened.
		fmt.Print("Lightened: ")
		for i := 0; i < steps; i++ {
			c := lipgloss.Lighten(bc.color, percentage*float64(i+1))
			step := stain.Compile(
				lipgloss.NewStyle().Foreground(c),
				stain.TrueColor,
			)
			fmt.Print(step.String("██"))
		}
		fmt.Println()

		// Darkened.
		fmt.Print("Darkened:  ")
		for i := 0; i < steps; i++ {
			c := lipgloss.Darken(bc.color, percentage*float64(i+1))
			step := stain.Compile(
				lipgloss.NewStyle().Foreground(c),
				stain.TrueColor,
			)
			fmt.Print(step.String("██"))
		}
		fmt.Println()
		fmt.Println()
	}
}
