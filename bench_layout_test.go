package stain

import (
	"fmt"
	"testing"

	"charm.land/lipgloss/v2"
)

// helper: build N pre-rendered Blocks of equal height/width.
func makeSameBlocks(n, w int, content string) []Block {
	s := Compile(lipgloss.NewStyle().Width(w), TrueColor)
	blocks := make([]Block, n)
	for i := range blocks {
		blocks[i] = s.Render(content)
	}
	return blocks
}

// helper: build N pre-rendered Blocks with varying heights (line count cycles
// through 1..maxLines).
func makeVaryingHeightBlocks(n int) []Block {
	blocks := make([]Block, n)
	for i := range blocks {
		lines := (i % 4) + 1
		var content string
		for j := 0; j < lines; j++ {
			if j > 0 {
				content += "\n"
			}
			content += fmt.Sprintf("block%d line%d", i, j)
		}
		s := Compile(lipgloss.NewStyle().Width(15), TrueColor)
		blocks[i] = s.Render(content)
	}
	return blocks
}

// helper: build N pre-rendered Blocks with varying widths.
func makeVaryingWidthBlocks(n int) []Block {
	blocks := make([]Block, n)
	for i := range blocks {
		w := 8 + (i % 8) // 8..15
		content := fmt.Sprintf("block %d", i)
		s := Compile(lipgloss.NewStyle().Width(w), TrueColor)
		blocks[i] = s.Render(content)
	}
	return blocks
}

// ── Group C: layout primitive benchmarks ─────────────────────────────────────

func BenchmarkJoinHorizontal_2_Equal(b *testing.B) {
	blocks := makeSameBlocks(2, 20, "Hello, world!")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinHorizontalTo(&out, lipgloss.Top, blocks...)
	}
}

func BenchmarkJoinHorizontal_5_Equal(b *testing.B) {
	blocks := makeSameBlocks(5, 20, "Hello, world!")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinHorizontalTo(&out, lipgloss.Top, blocks...)
	}
}

func BenchmarkJoinHorizontal_5_Unequal(b *testing.B) {
	blocks := makeVaryingHeightBlocks(5)
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinHorizontalTo(&out, lipgloss.Center, blocks...)
	}
}

func BenchmarkJoinHorizontal_10_Equal(b *testing.B) {
	blocks := makeSameBlocks(10, 15, "Hello, world!")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinHorizontalTo(&out, lipgloss.Top, blocks...)
	}
}

func BenchmarkJoinVertical_5_Equal(b *testing.B) {
	blocks := makeSameBlocks(5, 40, "Equal-width content line for vertical join.")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinVerticalTo(&out, lipgloss.Left, blocks...)
	}
}

func BenchmarkJoinVertical_5_Unequal(b *testing.B) {
	blocks := makeVaryingWidthBlocks(5)
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinVerticalTo(&out, lipgloss.Center, blocks...)
	}
}

func BenchmarkJoinVertical_10_Equal(b *testing.B) {
	blocks := makeSameBlocks(10, 40, "Equal-width content line for vertical join.")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinVerticalTo(&out, lipgloss.Left, blocks...)
	}
}

func BenchmarkPlace_Center(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	block := s.Render("centered content")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		PlaceTo(&out, 60, 20, lipgloss.Center, lipgloss.Center, block)
	}
}

func BenchmarkPlace_TopLeft(b *testing.B) {
	s := Compile(lipgloss.NewStyle(), TrueColor)
	block := s.Render("top-left content")
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		PlaceTo(&out, 60, 20, lipgloss.Left, lipgloss.Top, block)
	}
}

func BenchmarkJoinStringHorizontal_5(b *testing.B) {
	strs := []string{
		"First panel content",
		"Second panel here",
		"Third block text",
		"Fourth section now",
		"Fifth block final",
	}
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinStringHorizontalTo(&out, lipgloss.Top, strs...)
	}
}

func BenchmarkJoinStringVertical_5(b *testing.B) {
	strs := []string{
		"First row of content for vertical join",
		"Second row with some extra length here",
		"Third row content right here now",
		"Fourth row for the layout test run",
		"Fifth and final row of the vertical",
	}
	var out Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JoinStringVerticalTo(&out, lipgloss.Left, strs...)
	}
}

func BenchmarkNestedRenderBlock_3Levels(b *testing.B) {
	red := lipgloss.Color("#ff0000")
	inner := Compile(
		lipgloss.NewStyle().Bold(true).Foreground(red),
		TrueColor,
	)
	mid := Compile(
		lipgloss.NewStyle().Padding(1).Border(lipgloss.RoundedBorder()),
		TrueColor,
	)
	outer := Compile(
		lipgloss.NewStyle().Margin(1).Border(lipgloss.NormalBorder()),
		TrueColor,
	)
	content := "nested composition content"
	var innerOut, midOut, outerOut Block
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		inner.RenderTo(&innerOut, content)
		mid.RenderBlockTo(&midOut, innerOut)
		outer.RenderBlockTo(&outerOut, midOut)
	}
}
