package stain

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

const benchText = "Hello, world!"

func BenchmarkRender_Noop(b *testing.B) {
	s := Compile(lipgloss.NewStyle(), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkRender_Bold(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkRender_FgBg(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(lipgloss.NewStyle().Foreground(red).Background(blue), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkRender_Padding(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Padding(1, 2), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkRender_Border(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkRender_FullBox(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().
			Bold(true).
			Foreground(red).
			Background(blue).
			Padding(1, 2).
			Border(lipgloss.NormalBorder()).
			Margin(1, 2),
		TrueColor,
	)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, benchText)
	}
}

func BenchmarkCellRendering_1000Cells(b *testing.B) {
	s := Compile(
		lipgloss.NewStyle().Bold(true).Width(10).Padding(0, 1),
		TrueColor,
	)
	var out Block
	cell := "data"
	for i := 0; i < b.N; i++ {
		for j := 0; j < 1000; j++ {
			s.RenderTo(&out, cell)
		}
	}
}

func BenchmarkCellRendering_RenderBlock_100Frames(b *testing.B) {
	inner := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	outer := Compile(
		lipgloss.NewStyle().Border(lipgloss.NormalBorder()),
		TrueColor,
	)
	var innerOut, outerOut Block
	for i := 0; i < b.N; i++ {
		for j := 0; j < 100; j++ {
			inner.RenderTo(&innerOut, "x")
			outer.RenderBlockTo(&outerOut, innerOut)
		}
	}
}
