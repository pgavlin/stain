package stain

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// ── Group A: content shape benchmarks ────────────────────────────────────────

// BenchmarkRender_Multiline_Short exercises the line-walk and multiple emit
// cycles with 5 lines of ~50 characters each.
func BenchmarkRender_Multiline_Short(b *testing.B) {
	content := strings.Join([]string{
		"The quick brown fox jumps over the lazy dog today.",
		"Pack my box with five dozen liquor jugs for the trip.",
		"How vexingly quick daft zebras jump over the fence.",
		"The five boxing wizards jump quickly at dawn today.",
		"Sphinx of black quartz, judge my vow for the realm.",
	}, "\n")
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Multiline_Long exercises the line-walk with 50 lines.
func BenchmarkRender_Multiline_Long(b *testing.B) {
	lines := make([]string, 50)
	for i := range lines {
		lines[i] = "Line content with some padding and text here now."
	}
	content := strings.Join(lines, "\n")
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Wrap_NoWrap exercises the needsWrap fast path: content fits
// comfortably within the configured width.
func BenchmarkRender_Wrap_NoWrap(b *testing.B) {
	content := "short content"
	s := Compile(lipgloss.NewStyle().Width(80), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Wrap_Triggered exercises actual wrapping: a 200-char line
// rendered at width 20, which forces multiple wrap decisions.
func BenchmarkRender_Wrap_Triggered(b *testing.B) {
	content := strings.Repeat("word ", 40) // 200 chars
	s := Compile(lipgloss.NewStyle().Width(20), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Wide_CJK exercises ansi.StringWidth for CJK double-width
// characters.
func BenchmarkRender_Wide_CJK(b *testing.B) {
	content := "こんにちは世界、元気ですか？今日はいい天気ですね。"
	s := Compile(lipgloss.NewStyle().Width(60), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Wide_Emoji exercises ansi.StringWidth for emoji which have
// variable display widths.
func BenchmarkRender_Wide_Emoji(b *testing.B) {
	content := "Hello 👋 World 🌍 Have a nice day 🎉 and enjoy 🚀"
	s := Compile(lipgloss.NewStyle().Width(60), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_PreStyled exercises the slow ansi.StringWidth path where
// the input already contains ANSI escape sequences.
func BenchmarkRender_PreStyled(b *testing.B) {
	content := "\x1b[1mHello\x1b[m world, \x1b[32mthis is\x1b[m \x1b[4mpre-styled\x1b[m text."
	s := Compile(lipgloss.NewStyle().Width(50), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_Tabs exercises normalizeContent with tab expansion.
func BenchmarkRender_Tabs(b *testing.B) {
	content := "col1\tcol2\tcol3\ncell1\tcell2\tcell3\ndata1\tdata2\tdata3"
	s := Compile(lipgloss.NewStyle(), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// ── Group B: feature-specific benchmarks ─────────────────────────────────────

// BenchmarkRender_Underline exercises the perRuneText emit loop (per-rune
// rendering is triggered by underline and strikethrough).
func BenchmarkRender_Underline(b *testing.B) {
	content := "hello world, this text is underlined for testing"
	s := Compile(lipgloss.NewStyle().Underline(true), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_BorderBlend exercises the slowest border path: gradient
// computation at render time.
func BenchmarkRender_BorderBlend(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	content := "hello world blended border"
	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForegroundBlend(red, blue),
		TrueColor,
	)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_HeightFill exercises the vertical fill path: height exceeds
// the natural content height, so blank lines must be appended.
func BenchmarkRender_HeightFill(b *testing.B) {
	content := "hi there, filling vertical space"
	s := Compile(lipgloss.NewStyle().Height(10), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_MaxWidth_Truncate exercises the MaxWidth truncation slow
// path: content is wider than MaxWidth and must be clipped.
func BenchmarkRender_MaxWidth_Truncate(b *testing.B) {
	content := strings.Repeat("x", 50)
	s := Compile(lipgloss.NewStyle().MaxWidth(10), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkRender_MaxHeight_Drop exercises the MaxHeight slow path: content
// has more lines than MaxHeight and some must be dropped.
func BenchmarkRender_MaxHeight_Drop(b *testing.B) {
	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "line of content that will be checked for height limit"
	}
	content := strings.Join(lines, "\n")
	s := Compile(lipgloss.NewStyle().MaxHeight(3), TrueColor)
	var out Block
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}
