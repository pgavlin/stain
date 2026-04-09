package stain

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

// ── Group E: API comparison benchmarks ───────────────────────────────────────
//
// These measure the overhead of the three convenience APIs relative to the
// steady-state RenderTo path.

var apiContent = "Hello, world! This is a benchmark for API overhead measurement."

// BenchmarkAPI_Render measures Render(), which allocates a new Block on every
// call.
func BenchmarkAPI_Render(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().Bold(true).Foreground(red).Background(blue).Padding(1, 2),
		TrueColor,
	)
	for i := 0; i < b.N; i++ {
		_ = s.Render(apiContent)
	}
}

// BenchmarkAPI_RenderTo measures RenderTo() with a reused Block — the
// steady-state hot-loop path.
func BenchmarkAPI_RenderTo(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().Bold(true).Foreground(red).Background(blue).Padding(1, 2),
		TrueColor,
	)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, apiContent)
	}
}

// BenchmarkAPI_String measures Block.String(), which copies the underlying
// byte buffer into a heap-allocated string.
func BenchmarkAPI_String(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().Bold(true).Foreground(red).Background(blue).Padding(1, 2),
		TrueColor,
	)
	var out Block
	s.RenderTo(&out, apiContent)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = out.String()
	}
}
