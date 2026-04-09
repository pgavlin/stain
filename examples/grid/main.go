// Grid example: render a 5×3 grid of styled cells using JoinHorizontal and
// JoinVertical. Demonstrates the layout primitives and Block reuse.
package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/pgavlin/stain"
)

func main() {
	headerColor := color.RGBA{R: 100, G: 100, B: 200, A: 255}
	cellColor := color.RGBA{R: 80, G: 80, B: 80, A: 255}

	// Two compiled styles: one for headers, one for cells.
	header := stain.Compile(
		lipgloss.NewStyle().
			Bold(true).
			Background(headerColor).
			Padding(0, 1).
			Width(12),
		stain.TrueColor,
	)
	cell := stain.Compile(
		lipgloss.NewStyle().
			Foreground(cellColor).
			Padding(0, 1).
			Border(lipgloss.NormalBorder()).
			Width(12),
		stain.TrueColor,
	)

	// Sample data.
	headers := []string{"Name", "Role", "Status"}
	rows := [][]string{
		{"Alice", "Engineer", "Active"},
		{"Bob", "Designer", "Active"},
		{"Carol", "Manager", "Away"},
	}

	// Render header cells side by side.
	headerCells := make([]stain.Block, len(headers))
	for i, h := range headers {
		header.RenderTo(&headerCells[i], h)
	}
	headerRow := stain.JoinHorizontal(lipgloss.Top, headerCells...)

	// Render each data row.
	dataRows := make([]stain.Block, len(rows))
	for r, row := range rows {
		cells := make([]stain.Block, len(row))
		for c, val := range row {
			cell.RenderTo(&cells[c], val)
		}
		dataRows[r] = stain.JoinHorizontal(lipgloss.Top, cells...)
	}

	// Stack the header row above the data rows.
	allRows := append([]stain.Block{headerRow}, dataRows...)
	table := stain.JoinVertical(lipgloss.Left, allRows...)

	fmt.Println(table.String())
	fmt.Printf("\nTable: %d×%d\n", table.Width(), table.Height())
}
