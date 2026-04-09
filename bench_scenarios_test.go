package stain

import (
	"fmt"
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

// ── Group D: realistic scenario benchmarks ────────────────────────────────────

// buildGridCell renders a single bordered cell with the given content into out.
func buildGridCell(s *Style, content string, out *Block) {
	s.RenderTo(out, content)
}

// BenchmarkGridFrame_10x10 simulates a 10×10 TUI grid with simple bordered
// cells. Each iteration joins 100 pre-rendered cells.
func BenchmarkGridFrame_10x10(b *testing.B) {
	const rows, cols = 10, 10
	cellStyle := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Width(8).
			Align(lipgloss.Center),
		TrueColor,
	)

	// Pre-render all cells.
	cells := make([]Block, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			cells[r*cols+c] = cellStyle.Render(fmt.Sprintf("%d,%d", r, c))
		}
	}

	// Use a separate Block per row so each row's buffer and lineOffsets
	// remain independent when passed to JoinVerticalTo.
	rowBlocks := make([]Block, rows)
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for r := 0; r < rows; r++ {
			JoinHorizontalTo(&rowBlocks[r], lipgloss.Top, cells[r*cols:(r+1)*cols]...)
		}
		JoinVerticalTo(&out, lipgloss.Left, rowBlocks...)
	}
}

// BenchmarkGridFrame_50x10 simulates a 50×10 TUI grid (500 cells).
func BenchmarkGridFrame_50x10(b *testing.B) {
	const rows, cols = 10, 50
	cellStyle := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Width(6),
		TrueColor,
	)

	cells := make([]Block, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			cells[r*cols+c] = cellStyle.Render(fmt.Sprintf("%d,%d", r, c))
		}
	}

	rowBlocks := make([]Block, rows)
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for r := 0; r < rows; r++ {
			JoinHorizontalTo(&rowBlocks[r], lipgloss.Top, cells[r*cols:(r+1)*cols]...)
		}
		JoinVerticalTo(&out, lipgloss.Left, rowBlocks...)
	}
}

// BenchmarkGridFrame_100x20_FullStyling simulates a 100×20 TUI grid (2000
// cells) with bold text, colors, and borders.
func BenchmarkGridFrame_100x20_FullStyling(b *testing.B) {
	const rows, cols = 20, 100
	red := color.RGBA{R: 200, A: 255}
	blue := color.RGBA{B: 200, A: 255}
	cellStyle := Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(red).
			Background(blue).
			Border(lipgloss.NormalBorder()).
			Width(5),
		TrueColor,
	)

	cells := make([]Block, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			cells[r*cols+c] = cellStyle.Render(fmt.Sprintf("%d,%d", r, c))
		}
	}

	rowBlocks := make([]Block, rows)
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for r := 0; r < rows; r++ {
			JoinHorizontalTo(&rowBlocks[r], lipgloss.Top, cells[r*cols:(r+1)*cols]...)
		}
		JoinVerticalTo(&out, lipgloss.Left, rowBlocks...)
	}
}

// BenchmarkTUI_Sidebar simulates a typical sidebar+main-panel TUI layout: a
// narrow sidebar joined horizontally with a wider main content area.
func BenchmarkTUI_Sidebar(b *testing.B) {
	green := color.RGBA{G: 180, A: 255}

	sidebarStyle := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(green).
			Width(20).
			Height(24).
			Padding(0, 1),
		TrueColor,
	)
	mainStyle := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Width(80).
			Height(24).
			Padding(0, 2),
		TrueColor,
	)

	sidebarContent := "Navigation\n──────────\n> Home\n  Files\n  Settings\n  Help\n  About"
	mainContent := "Welcome to the main panel.\n\nThis area shows the primary content of the TUI application. It is wider than the sidebar and typically contains the most important information for the user."

	sidebar := sidebarStyle.Render(sidebarContent)
	main := mainStyle.Render(mainContent)

	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinHorizontalTo(&out, lipgloss.Top, sidebar, main)
	}
}

// BenchmarkTUI_StatusBar simulates a multi-section status bar: several
// bordered boxes joined vertically to form a dashboard-style layout.
func BenchmarkTUI_StatusBar(b *testing.B) {
	red := color.RGBA{R: 220, A: 255}
	blue := color.RGBA{B: 220, A: 255}
	yellow := color.RGBA{R: 220, G: 220, A: 255}

	headerStyle := Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(blue).
			Border(lipgloss.NormalBorder()).
			Width(100).
			Align(lipgloss.Center),
		TrueColor,
	)
	bodyStyle := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Width(100).
			Height(20).
			Padding(0, 2),
		TrueColor,
	)
	statusStyle := Compile(
		lipgloss.NewStyle().
			Foreground(red).
			Border(lipgloss.NormalBorder()).
			Width(100),
		TrueColor,
	)
	footerStyle := Compile(
		lipgloss.NewStyle().
			Faint(true).
			Foreground(yellow).
			Border(lipgloss.NormalBorder()).
			Width(100).
			Align(lipgloss.Center),
		TrueColor,
	)

	header := headerStyle.Render("My TUI Application v1.0")
	body := bodyStyle.Render("Main content area with lots of text and information displayed here for the user.")
	status := statusStyle.Render("Status: OK  |  CPU: 12%  |  MEM: 256MB  |  Uptime: 2h 34m")
	footer := footerStyle.Render("Press ? for help  |  q to quit")

	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinVerticalTo(&out, lipgloss.Left, header, body, status, footer)
	}
}
