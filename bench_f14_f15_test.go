package stain

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// BenchmarkF15_FreshBlock_Multiline measures the cost of rendering into a
// FRESH Block on each iteration (no reuse), so all the slice growth costs
// (buf, lineCache, lineOffsets) are paid every call. The lineOffsets slice
// grows incrementally via append; pre-sizing it would skip those growths.
func BenchmarkF15_FreshBlock_Multiline(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	content := strings.Repeat("hello world\n", 50) + "tail"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var out Block
		s.RenderTo(&out, content)
	}
}

// BenchmarkF14_TabContent measures the cost of rendering content with tabs.
// The current normalizeContent allocates a strings.Builder per call. With
// Block reuse and zero tabs in content, the warm-Block render is alloc-free;
// adding a tab forces normalization and the Builder allocation.
func BenchmarkF14_TabContent(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	content := "col1\tcol2\tcol3"
	var out Block
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, content)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkF14_PlainContent is the no-tab control. Should be alloc-free
// after warmup, isolating the cost of the tab path.
func BenchmarkF14_PlainContent(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	content := "col1 col2 col3"
	var out Block
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, content)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}
