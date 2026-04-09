// Dashboard example: a TUI-style layout combining multiple stain Blocks via
// JoinHorizontal, JoinVertical, and Place. Shows nested composition with
// RenderBlock for wrapping pre-measured content in additional frames.
package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	cyan := color.RGBA{R: 0, G: 200, B: 200, A: 255}
	yellow := color.RGBA{R: 220, G: 220, B: 0, A: 255}
	green := color.RGBA{G: 200, A: 255}

	title := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(yellow).
			Padding(0, 2).
			Border(lipgloss.NormalBorder()).
			BorderForeground(yellow).
			Align(lipgloss.Center).
			Width(40),
		stain.TrueColor,
	)

	sidebar := stain.Compile(
		lipgloss.NewStyle().
			Foreground(cyan).
			Padding(1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(cyan).
			Width(15).
			Height(8),
		stain.TrueColor,
	)

	main := stain.Compile(
		lipgloss.NewStyle().
			Foreground(green).
			Padding(1).
			Border(lipgloss.NormalBorder()).
			BorderForeground(green).
			Width(25).
			Height(8),
		stain.TrueColor,
	)

	status := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(color.RGBA{R: 255, G: 255, B: 255, A: 255}).
			Background(color.RGBA{R: 60, G: 60, B: 60, A: 255}).
			Padding(0, 1).
			Width(40),
		stain.TrueColor,
	)

	// Build each section.
	titleBlock := title.Render("✦ Stain Dashboard ✦")
	sidebarBlock := sidebar.Render("Menu\n\n• Home\n• Stats\n• About")
	mainBlock := main.Render("Welcome!\n\nStain renders this\ndashboard with zero\nallocations after\nthe first call.")
	statusBlock := status.Render("Ready")

	// Compose: title on top, sidebar+main side by side, status at bottom.
	body := stain.JoinHorizontal(lipgloss.Top, sidebarBlock, mainBlock)
	dashboard := stain.JoinVertical(lipgloss.Left, titleBlock, body, statusBlock)

	fmt.Println(dashboard.String())
	fmt.Printf("\nDashboard: %d×%d\n", dashboard.Width(), dashboard.Height())
}
