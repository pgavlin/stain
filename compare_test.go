package stain

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

// Compare benchmarks test both lipgloss and stain with identical workloads.
// Run with:
//
//	go test -bench=BenchmarkCompare -benchmem -count=6 . | tee compare.txt
//	benchstat -col /impl compare.txt

func BenchmarkCompare(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}

	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		{"Noop", lipgloss.NewStyle(), benchText},
		{"Bold", lipgloss.NewStyle().Bold(true), benchText},
		{"FgBg", lipgloss.NewStyle().Foreground(red).Background(blue), benchText},
		{"Padding", lipgloss.NewStyle().Padding(1, 2), benchText},
		{"Border", lipgloss.NewStyle().Border(lipgloss.NormalBorder()), benchText},
		{"BorderColor", lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(red), benchText},
		{"FullBox", lipgloss.NewStyle().
			Bold(true).Foreground(red).Background(blue).
			Padding(1, 2).Border(lipgloss.NormalBorder()).BorderForeground(green).
			Margin(1, 2),
			benchText},
		{"WidthAlign", lipgloss.NewStyle().Width(40).Align(lipgloss.Center), benchText},
		{"Multiline", lipgloss.NewStyle().Bold(true), "line one\nline two\nline three\nline four\nline five"},
		{"FullFrame", lipgloss.NewStyle().
			Bold(true).Foreground(red).Background(blue).
			Padding(1, 2).Border(lipgloss.NormalBorder()).BorderForeground(green).
			Margin(1, 2).Width(30).Align(lipgloss.Center),
			"hello world"},
	}

	for _, tc := range cases {
		compiled := Compile(tc.style, TrueColor)

		b.Run(tc.name+"/lipgloss", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = tc.style.Render(tc.content)
			}
		})

		b.Run(tc.name+"/stain", func(b *testing.B) {
			var out Block
			for i := 0; i < b.N; i++ {
				compiled.RenderTo(&out, tc.content)
			}
		})
	}
}
