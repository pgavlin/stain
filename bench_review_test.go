package stain

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Benchmarks validating specific optimization opportunities in the render
// pipeline. Each group isolates one cost and measures before/after.

// ── Finding #7: manual byte loop vs strings.IndexByte / bytes.IndexByte ──

var (
	bench7Content = strings.Repeat("hello world this is a moderately long line\n", 50) + "tail"
	bench7Buf     = []byte(bench7Content)
)

// BenchmarkF7a_LineWalk_ManualLoop mirrors RenderTo's original line walk
// — a hand-rolled byte search for '\n'.
func BenchmarkF7a_LineWalk_ManualLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rest := bench7Content
		lines := 0
		for {
			nl := -1
			for j := 0; j < len(rest); j++ {
				if rest[j] == '\n' {
					nl = j
					break
				}
			}
			lines++
			if nl < 0 {
				break
			}
			rest = rest[nl+1:]
		}
		_ = lines
	}
}

// BenchmarkF7a_LineWalk_IndexByte uses strings.IndexByte (SIMD on amd64/arm64).
func BenchmarkF7a_LineWalk_IndexByte(b *testing.B) {
	for i := 0; i < b.N; i++ {
		rest := bench7Content
		lines := 0
		for {
			nl := strings.IndexByte(rest, '\n')
			lines++
			if nl < 0 {
				break
			}
			rest = rest[nl+1:]
		}
		_ = lines
	}
}

// BenchmarkF7b_OffsetsPostPass_Range mirrors the original
// `for i, c := range out.buf { if c == '\n' ... }` lineOffsets post-pass
// (since replaced by inline capture in emitNL).
func BenchmarkF7b_OffsetsPostPass_Range(b *testing.B) {
	offsets := make([]int, 0, 64)
	for i := 0; i < b.N; i++ {
		offsets = offsets[:0]
		offsets = append(offsets, 0)
		for j, c := range bench7Buf {
			if c == '\n' {
				offsets = append(offsets, j+1)
			}
		}
		offsets = append(offsets, len(bench7Buf))
		_ = offsets
	}
}

// BenchmarkF7b_OffsetsPostPass_IndexByte uses bytes.IndexByte in a loop.
func BenchmarkF7b_OffsetsPostPass_IndexByte(b *testing.B) {
	offsets := make([]int, 0, 64)
	for i := 0; i < b.N; i++ {
		offsets = offsets[:0]
		offsets = append(offsets, 0)
		base := 0
		rest := bench7Buf
		for {
			nl := bytes.IndexByte(rest, '\n')
			if nl < 0 {
				break
			}
			offsets = append(offsets, base+nl+1)
			base += nl + 1
			rest = rest[nl+1:]
		}
		offsets = append(offsets, len(bench7Buf))
		_ = offsets
	}
}

// ── Finding #8: strings.Contains called twice for tab/CR detection ──

var bench8Content = strings.Repeat("plain ascii content with no special chars ", 20)

// BenchmarkF8_TwoContains mirrors RenderTo's tab/CR detection — two
// strings.Contains calls for the common no-tab no-CR case.
func BenchmarkF8_TwoContains(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if strings.Contains(bench8Content, "\t") {
			_ = i
		} else if strings.Contains(bench8Content, "\r") {
			_ = i
		}
	}
}

// BenchmarkF8_IndexAny is the proposed alternative.
func BenchmarkF8_IndexAny(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if strings.IndexAny(bench8Content, "\t\r") >= 0 {
			_ = i
		}
	}
}

// BenchmarkF8_ManualOnePass walks the bytes once looking for either char.
func BenchmarkF8_ManualOnePass(b *testing.B) {
	for i := 0; i < b.N; i++ {
		found := false
		for j := 0; j < len(bench8Content); j++ {
			c := bench8Content[j]
			if c == '\t' || c == '\r' {
				found = true
				break
			}
		}
		_ = found
	}
}

// ── Finding #9: wrap.go's two-pass scan ──

var bench9NoWrap = "hello world\nshort lines\nstuff"
var bench9Wrap = strings.Repeat("this is a long line that needs to be wrapped at width 20\n", 10)

// BenchmarkF9_NoWrap_NeedsWrap measures the cost of needsWrap on content
// that doesn't need wrapping. This is the "wasted scan" case.
func BenchmarkF9_NoWrap_NeedsWrap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = needsWrap(bench9NoWrap, 100)
	}
}

// BenchmarkF9_NoWrap_FullWrap shows wrap()'s full cost on no-wrap content.
// (Currently it short-circuits via needsWrap and returns content unchanged.)
func BenchmarkF9_NoWrap_FullWrap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = wrap(bench9NoWrap, 100)
	}
}

// BenchmarkF9_Wrap_FullWrap measures wrap()'s cost on content that needs
// wrapping (precheck + main loop, the double-scan case).
func BenchmarkF9_Wrap_FullWrap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = wrap(bench9Wrap, 20)
	}
}

// BenchmarkF9_Wrap_NeedsWrap measures the cost of just the needsWrap precheck
// on wrap-needed content. Subtract from FullWrap to estimate the wasted work.
func BenchmarkF9_Wrap_NeedsWrap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = needsWrap(bench9Wrap, 20)
	}
}

// ── Finding #10: per-byte append for fill / padding spaces ──

var bench10Blanks = bytes.Repeat([]byte{' '}, 256)

// BenchmarkF10_PerByte mirrors writeFill / writeMarginLine — one append per
// space byte. Width 80 is a typical TUI row.
func BenchmarkF10_PerByte_W80(b *testing.B) {
	buf := make([]byte, 0, 256)
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		for j := 0; j < 80; j++ {
			buf = append(buf, ' ')
		}
	}
}

// BenchmarkF10_SliceAppend_W80 uses one bulk append from a precomputed slice.
func BenchmarkF10_SliceAppend_W80(b *testing.B) {
	buf := make([]byte, 0, 256)
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		buf = append(buf, bench10Blanks[:80]...)
	}
}

// BenchmarkF10_PerByte_W4 measures the small-fill case (e.g. padLeft=4).
func BenchmarkF10_PerByte_W4(b *testing.B) {
	buf := make([]byte, 0, 16)
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		for j := 0; j < 4; j++ {
			buf = append(buf, ' ')
		}
	}
}

// BenchmarkF10_SliceAppend_W4 — same with bulk append.
func BenchmarkF10_SliceAppend_W4(b *testing.B) {
	buf := make([]byte, 0, 16)
	for i := 0; i < b.N; i++ {
		buf = buf[:0]
		buf = append(buf, bench10Blanks[:4]...)
	}
}

// ── Finding #11: border-blend renderer alloc ──

// BenchmarkF11_BlendRender measures alloc count and ns/op for a border-blend
// render. The README's zero-alloc claim only holds for non-blend; this
// quantifies the gap.
func BenchmarkF11_BlendRender(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForegroundBlend(red, green, blue).
			Padding(1).
			Width(20),
		TrueColor,
	)
	var out Block
	// Warm up.
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, "hello world")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, "hello world")
	}
}

// BenchmarkF11_NonBlendRender is the comparable non-blend baseline.
func BenchmarkF11_NonBlendRender(b *testing.B) {
	red := color.RGBA{R: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(red).
			Padding(1).
			Width(20),
		TrueColor,
	)
	var out Block
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, "hello world")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, "hello world")
	}
}

// ── Finding #13: ansi.StringWidth fast-path for pure ASCII ──

var (
	bench13ASCII   = strings.Repeat("hello world ", 10) // 120 cells, pure ASCII
	bench13Wide    = strings.Repeat("こんにちは", 10)        // 100 cells, CJK wide
	bench13WithSGR = "\x1b[1mhello\x1b[m " + strings.Repeat("plain ", 10)
)

// BenchmarkF13_StringWidth_ASCII measures ansi.StringWidth on pure ASCII.
// A fast-path that returns len(line) when no ESC and all bytes < 0x80 would
// short-circuit this.
func BenchmarkF13_StringWidth_ASCII(b *testing.B) {
	var w int
	for i := 0; i < b.N; i++ {
		w = ansi.StringWidth(bench13ASCII)
	}
	_ = w
}

// BenchmarkF13_LenASCII is the trivial fast-path lower bound.
func BenchmarkF13_LenASCII(b *testing.B) {
	var w int
	for i := 0; i < b.N; i++ {
		w = len(bench13ASCII)
	}
	_ = w
}

// BenchmarkF13_StringWidth_Wide is the unavoidable slow path (CJK).
func BenchmarkF13_StringWidth_Wide(b *testing.B) {
	var w int
	for i := 0; i < b.N; i++ {
		w = ansi.StringWidth(bench13Wide)
	}
	_ = w
}

// BenchmarkF13_StringWidth_WithSGR measures content with embedded SGR
// (the fast-path can't apply).
func BenchmarkF13_StringWidth_WithSGR(b *testing.B) {
	var w int
	for i := 0; i < b.N; i++ {
		w = ansi.StringWidth(bench13WithSGR)
	}
	_ = w
}

// BenchmarkF13_FastPath_ASCII proposes the fast-path: scan for ESC and
// non-ASCII; fall back to ansi.StringWidth only if either is present.
func BenchmarkF13_FastPath_ASCII(b *testing.B) {
	var w int
	for i := 0; i < b.N; i++ {
		w = fastWidth(bench13ASCII)
	}
	_ = w
}

func fastWidth(s string) int {
	for j := 0; j < len(s); j++ {
		c := s[j]
		if c >= 0x80 || c == 0x1b {
			return ansi.StringWidth(s)
		}
	}
	return len(s)
}

// ── End-to-end context: render with multi-line content ──

// BenchmarkF7e2e_RenderMultiline measures full RenderTo cost for content
// with many newlines so the line walk + offset post-pass dominate.
func BenchmarkF7e2e_RenderMultiline(b *testing.B) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	var out Block
	content := strings.Repeat("hello world\n", 50) + "tail"
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, content)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, content)
	}
}

// BenchmarkF10e2e_RenderWideFill measures full RenderTo cost for a wide,
// padded, single-line render where the per-byte fill loops dominate.
func BenchmarkF10e2e_RenderWideFill(b *testing.B) {
	s := Compile(
		lipgloss.NewStyle().Padding(1, 2).Width(80).Align(lipgloss.Center),
		TrueColor,
	)
	var out Block
	for i := 0; i < 5; i++ {
		s.RenderTo(&out, "hi")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.RenderTo(&out, "hi")
	}
}

// ── Finding #25: clampOutput slow path allocates and defeats buffer reuse ──

// BenchmarkF25_ClampWidth measures the slow path of clampOutput where MaxWidth
// forces per-line ansi.Truncate. Multi-line content; every line needs trimming.
func BenchmarkF25_ClampWidth(b *testing.B) {
	s := Compile(
		lipgloss.NewStyle().MaxWidth(20),
		TrueColor,
	)
	content := strings.Repeat("this is a moderately long line of plain text\n", 30) + "tail line"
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

// BenchmarkF25_ClampWidth_Fits measures the slow path when each line happens
// to already fit (no truncation done by ansi.Truncate, just the per-line scan).
func BenchmarkF25_ClampWidth_Fits(b *testing.B) {
	s := Compile(
		lipgloss.NewStyle().MaxWidth(80).MaxHeight(5),
		TrueColor,
	)
	content := strings.Repeat("short line\n", 30) + "tail"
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
