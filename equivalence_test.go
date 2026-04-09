package stain

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestEquivalence_Render(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// Plain.
		{"plain", lipgloss.NewStyle(), "hello"},
		{"plain-multiline", lipgloss.NewStyle(), "hi\nworld"},

		// Text attributes.
		{"bold", lipgloss.NewStyle().Bold(true), "hi"},
		{"italic", lipgloss.NewStyle().Italic(true), "hi"},
		{"underline", lipgloss.NewStyle().Underline(true), "hi"},
		{"strikethrough", lipgloss.NewStyle().Strikethrough(true), "hi"},
		{"reverse", lipgloss.NewStyle().Reverse(true), "hi"},
		{"faint", lipgloss.NewStyle().Faint(true), "hi"},
		{"bold-italic", lipgloss.NewStyle().Bold(true).Italic(true), "hi"},

		// Colors.
		{"fg-red", lipgloss.NewStyle().Foreground(red), "hi"},
		{"bg-blue", lipgloss.NewStyle().Background(blue), "hi"},
		{"fg-bg", lipgloss.NewStyle().Foreground(red).Background(blue), "hi"},
		{"bold-fg-bg", lipgloss.NewStyle().Bold(true).Foreground(red).Background(blue), "hi"},

		// Padding.
		{"pad-h", lipgloss.NewStyle().PaddingLeft(2).PaddingRight(3), "hi"},
		{"pad-v", lipgloss.NewStyle().PaddingTop(1).PaddingBottom(2), "hi"},
		{"pad-all", lipgloss.NewStyle().Padding(1, 2), "hi"},

		// Width and alignment.
		{"width-left", lipgloss.NewStyle().Width(10), "hi"},
		{"width-right", lipgloss.NewStyle().Width(10).Align(lipgloss.Right), "hi"},
		{"width-center", lipgloss.NewStyle().Width(10).Align(lipgloss.Center), "hi"},
		{"width-pad", lipgloss.NewStyle().Width(10).Padding(0, 2), "hi"},

		// Height and vertical alignment.
		{"height-top", lipgloss.NewStyle().Height(4), "hi"},
		{"height-bot", lipgloss.NewStyle().Height(4).AlignVertical(lipgloss.Bottom), "hi"},
		{"height-cen", lipgloss.NewStyle().Height(5).AlignVertical(lipgloss.Center), "hi"},

		// Borders.
		{"border-normal", lipgloss.NewStyle().Border(lipgloss.NormalBorder()), "hi"},
		{"border-rounded", lipgloss.NewStyle().Border(lipgloss.RoundedBorder()), "hi"},
		{"border-thick", lipgloss.NewStyle().Border(lipgloss.ThickBorder()), "hi"},
		{"border-double", lipgloss.NewStyle().Border(lipgloss.DoubleBorder()), "hi"},
		{"border-lr-only", lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).BorderLeft(true).BorderRight(true), "hi"},
		{"border-fg", lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(red), "hi"},
		{"border-fg-bg", lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(red).BorderBackground(blue), "hi"},
		{"border-multi", lipgloss.NewStyle().Border(lipgloss.NormalBorder()).
			BorderTopForeground(red).BorderRightForeground(green).
			BorderBottomForeground(blue).BorderLeftForeground(white), "hi"},

		// Margin.
		{"margin-h", lipgloss.NewStyle().MarginLeft(2).MarginRight(3), "hi"},
		{"margin-v", lipgloss.NewStyle().MarginTop(1).MarginBottom(1), "hi"},

		// Tab and CRLF.
		{"tab-default", lipgloss.NewStyle(), "a\tb"},
		{"tab-2", lipgloss.NewStyle().TabWidth(2), "a\tb"},
		{"crlf", lipgloss.NewStyle(), "hi\r\nworld"},

		// Wrap.
		{"wrap", lipgloss.NewStyle().Width(5), "hello world"},

		// MaxWidth and MaxHeight.
		{"maxwidth", lipgloss.NewStyle().MaxWidth(3), "hello"},
		{"maxheight", lipgloss.NewStyle().MaxHeight(2), "a\nb\nc\nd"},

		// Hyperlink.
		{"hyperlink", lipgloss.NewStyle().Hyperlink("https://example.com"), "click"},

		// Border blend.
		{"border-blend", lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForegroundBlend(red, blue), "hi"},

		// Combined frames.
		{"full-frame",
			lipgloss.NewStyle().
				Bold(true).
				Foreground(red).
				Background(blue).
				Padding(1, 2).
				Border(lipgloss.NormalBorder()).
				BorderForeground(green).
				Margin(1, 2).
				Width(20).
				Align(lipgloss.Center),
			"hello world",
		},
		{"full-frame-multiline",
			lipgloss.NewStyle().
				Bold(true).
				Padding(1).
				Border(lipgloss.NormalBorder()).
				Width(15),
			"line one\nline two\nline three",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

// TestRenderBlock_MaxWidth_HeightClamp verifies that RenderBlock honors
// the outer style's MaxWidth and MaxHeight clamps.
func TestRenderBlock_MaxWidth_HeightClamp(t *testing.T) {
	t.Run("max-width", func(t *testing.T) {
		inner := Compile(lipgloss.NewStyle(), TrueColor).Render("hello world")
		outer := Compile(lipgloss.NewStyle().MaxWidth(5), TrueColor)
		out := outer.RenderBlock(inner)
		if out.Width() != 5 {
			t.Errorf("Width() = %d, want 5 (MaxWidth=5)", out.Width())
		}
	})
	t.Run("max-height", func(t *testing.T) {
		inner := Compile(lipgloss.NewStyle(), TrueColor).Render("a\nb\nc\nd\ne")
		outer := Compile(lipgloss.NewStyle().MaxHeight(2), TrueColor)
		out := outer.RenderBlock(inner)
		if out.Height() != 2 {
			t.Errorf("Height() = %d, want 2 (MaxHeight=2)", out.Height())
		}
	})
}

func TestEquivalence_RenderBlock(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}

	innerLipgloss := lipgloss.NewStyle().Bold(true).Foreground(red)
	outerLipgloss := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(1)

	innerStain := Compile(innerLipgloss, TrueColor)
	outerStain := Compile(outerLipgloss, TrueColor)

	for _, content := range []string{"hi", "hello\nworld", "a\nb\nc"} {
		t.Run(content, func(t *testing.T) {
			want := outerLipgloss.Render(innerLipgloss.Render(content))

			innerBlock := innerStain.Render(content)
			gotBlock := outerStain.RenderBlock(innerBlock)
			got := gotBlock.String()

			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, content, gotGrid, wantGrid)
		})
	}
}

// TestEquivalence_Hyperlink cross-validates OSC 8 hyperlink placement
// against lipgloss across single-line, multi-line, padded, bordered,
// and width-aligned configurations.
func TestEquivalence_Hyperlink(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		{"single-line",
			lipgloss.NewStyle().Hyperlink("https://example.com"),
			"click"},
		{"multi-line-plain",
			lipgloss.NewStyle().Hyperlink("https://example.com"),
			"line1\nline2\nline3"},
		{"padded-single",
			lipgloss.NewStyle().Hyperlink("https://example.com").Padding(1, 2),
			"hi"},
		{"padded-multi",
			lipgloss.NewStyle().Hyperlink("https://example.com").Padding(1, 2),
			"hi\nbye"},
		{"full-frame",
			lipgloss.NewStyle().
				Hyperlink("https://example.com").
				Padding(1).
				Border(lipgloss.NormalBorder()).
				Margin(1),
			"hello\nworld"},
		{"width-right",
			lipgloss.NewStyle().
				Hyperlink("https://example.com").
				Width(10).
				Align(lipgloss.Right),
			"hi"},
		{"width-center",
			lipgloss.NewStyle().
				Hyperlink("https://example.com").
				Width(10).
				Align(lipgloss.Center),
			"hi"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gridsEqual(t, tc.name, renderToGrid(got), renderToGrid(want))
		})
	}
}

// TestEquivalence_UnicodeWhitespaceUnderline cross-validates per-rune
// underline/strikethrough rendering with non-ASCII whitespace (NBSP, em-space,
// VT, FF, etc.) against lipgloss.
func TestEquivalence_UnicodeWhitespaceUnderline(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		{"underline-nbsp", lipgloss.NewStyle().Underline(true), "a\u00a0b"},
		{"underline-em-space", lipgloss.NewStyle().Underline(true), "a\u2003b"},
		{"underline-thin-space", lipgloss.NewStyle().Underline(true), "a\u2009b"},
		{"underline-ideographic", lipgloss.NewStyle().Underline(true), "a\u3000b"},
		{"underline-vt", lipgloss.NewStyle().Underline(true), "a\vb"},
		{"underline-ff", lipgloss.NewStyle().Underline(true), "a\fb"},
		{"strike-nbsp", lipgloss.NewStyle().Strikethrough(true), "a\u00a0b"},
		{"underline-mixed", lipgloss.NewStyle().Underline(true), "a b\u00a0c"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gridsEqual(t, tc.name, renderToGrid(got), renderToGrid(want))
		})
	}
}

// TestEquivalence_MultiCharBorderTop cross-validates multi-character border
// patterns ("==", "XY") at widths that aren't multiples of the pattern length.
func TestEquivalence_MultiCharBorderTop(t *testing.T) {
	twoChar := lipgloss.Border{
		Top:         "==",
		Bottom:      "==",
		Left:        "|",
		Right:       "|",
		TopLeft:     "+",
		TopRight:    "+",
		BottomLeft:  "+",
		BottomRight: "+",
	}
	xyChar := lipgloss.Border{
		Top:         "XY",
		Bottom:      "XY",
		Left:        "|",
		Right:       "|",
		TopLeft:     "+",
		TopRight:    "+",
		BottomLeft:  "+",
		BottomRight: "+",
	}

	cases := []struct {
		name   string
		border lipgloss.Border
		width  int
	}{
		{"two-char-w4", twoChar, 4}, // inner=2, even multiple
		{"two-char-w5", twoChar, 5}, // inner=3, odd
		{"two-char-w6", twoChar, 6}, // inner=4
		{"two-char-w7", twoChar, 7}, // inner=5, odd
		{"xy-w5", xyChar, 5},
		{"xy-w6", xyChar, 6},
		{"xy-w7", xyChar, 7},
		{"xy-w8", xyChar, 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lglStyle := lipgloss.NewStyle().Border(tc.border).Width(tc.width)
			stnStyle := Compile(lglStyle, TrueColor)
			want := lglStyle.Render("x")
			got := stnStyle.Render("x").String()
			gridsEqual(t, tc.name, renderToGrid(got), renderToGrid(want))
		})
	}
}

// TestEquivalence_LayoutBackgroundFill cross-validates that joining/placing
// backgrounded blocks of different sizes matches lipgloss.
func TestEquivalence_LayoutBackgroundFill(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}

	// Explicit width/height + bg produce a filled rectangle.
	bgWideShort := lipgloss.NewStyle().Background(red).Width(4).Height(1)
	bgTallNarrow := lipgloss.NewStyle().Background(blue).Width(2).Height(2)

	t.Run("join-horizontal-different-heights", func(t *testing.T) {
		lglA := bgWideShort.Render("A")
		lglB := lipgloss.NewStyle().Render("B\nB\nB")

		stainA := Compile(bgWideShort, TrueColor).Render("A")
		stainB := Compile(lipgloss.NewStyle(), TrueColor).Render("B\nB\nB")

		want := lipgloss.JoinHorizontal(lipgloss.Top, lglA, lglB)
		got := JoinHorizontal(lipgloss.Top, stainA, stainB).String()
		gridsEqual(t, "join-horizontal-bg-fill", renderToGrid(got), renderToGrid(want))
	})

	t.Run("join-vertical-different-widths", func(t *testing.T) {
		lglA := bgTallNarrow.Render("A")
		lglB := lipgloss.NewStyle().Render("BBBB")

		stainA := Compile(bgTallNarrow, TrueColor).Render("A")
		stainB := Compile(lipgloss.NewStyle(), TrueColor).Render("BBBB")

		want := lipgloss.JoinVertical(lipgloss.Left, lglA, lglB)
		got := JoinVertical(lipgloss.Left, stainA, stainB).String()
		gridsEqual(t, "join-vertical-bg-fill", renderToGrid(got), renderToGrid(want))
	})

	t.Run("place-pads-around-bg", func(t *testing.T) {
		bgInner := lipgloss.NewStyle().Background(red).Width(2).Height(1)
		lglInner := bgInner.Render("X")
		stainInner := Compile(bgInner, TrueColor).Render("X")

		want := lipgloss.Place(6, 3, lipgloss.Center, lipgloss.Center, lglInner)
		got := Place(6, 3, lipgloss.Center, lipgloss.Center, stainInner).String()
		gridsEqual(t, "place-bg-fill", renderToGrid(got), renderToGrid(want))
	})
}

func TestEquivalence_JoinHorizontal(t *testing.T) {
	cases := []struct {
		name   string
		pos    lipgloss.Position
		inputs []struct {
			style   lipgloss.Style
			content string
		}
	}{
		{"two-equal-height", lipgloss.Top, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "AA"}, {lipgloss.NewStyle(), "BB"}}},
		{"different-heights-top", lipgloss.Top, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "A\nA\nA"}, {lipgloss.NewStyle(), "B"}}},
		{"different-heights-bottom", lipgloss.Bottom, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "A\nA\nA"}, {lipgloss.NewStyle(), "B"}}},
		{"different-heights-center", lipgloss.Center, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "A\nA\nA\nA\nA"}, {lipgloss.NewStyle(), "B"}}},
		{"styled-blocks", lipgloss.Top, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle().Bold(true), "AAA"}, {lipgloss.NewStyle().Border(lipgloss.NormalBorder()), "B"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lglStrs := make([]string, len(tc.inputs))
			stnBlocks := make([]Block, len(tc.inputs))
			for i, in := range tc.inputs {
				lglStrs[i] = in.style.Render(in.content)
				stnBlocks[i] = Compile(in.style, TrueColor).Render(in.content)
			}
			want := lipgloss.JoinHorizontal(tc.pos, lglStrs...)
			got := JoinHorizontal(tc.pos, stnBlocks...).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_JoinVertical(t *testing.T) {
	cases := []struct {
		name   string
		pos    lipgloss.Position
		inputs []struct {
			style   lipgloss.Style
			content string
		}
	}{
		{"two-equal-width", lipgloss.Left, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "AA"}, {lipgloss.NewStyle(), "BB"}}},
		{"different-widths-left", lipgloss.Left, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "AAAA"}, {lipgloss.NewStyle(), "BB"}}},
		{"different-widths-right", lipgloss.Right, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "AAAA"}, {lipgloss.NewStyle(), "BB"}}},
		{"different-widths-center", lipgloss.Center, []struct {
			style   lipgloss.Style
			content string
		}{{lipgloss.NewStyle(), "AAAAAA"}, {lipgloss.NewStyle(), "BB"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lglStrs := make([]string, len(tc.inputs))
			stnBlocks := make([]Block, len(tc.inputs))
			for i, in := range tc.inputs {
				lglStrs[i] = in.style.Render(in.content)
				stnBlocks[i] = Compile(in.style, TrueColor).Render(in.content)
			}
			want := lipgloss.JoinVertical(tc.pos, lglStrs...)
			got := JoinVertical(tc.pos, stnBlocks...).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_Place(t *testing.T) {
	cases := []struct {
		name       string
		w, h       int
		hPos, vPos lipgloss.Position
		style      lipgloss.Style
		content    string
	}{
		{"center-center", 8, 4, lipgloss.Center, lipgloss.Center, lipgloss.NewStyle(), "hi"},
		{"top-left", 6, 3, lipgloss.Left, lipgloss.Top, lipgloss.NewStyle(), "hi"},
		{"bottom-right", 6, 3, lipgloss.Right, lipgloss.Bottom, lipgloss.NewStyle(), "hi"},
		{"styled", 8, 3, lipgloss.Center, lipgloss.Center, lipgloss.NewStyle().Bold(true), "hi"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lglStr := tc.style.Render(tc.content)
			stnBlock := Compile(tc.style, TrueColor).Render(tc.content)

			want := lipgloss.Place(tc.w, tc.h, tc.hPos, tc.vPos, lglStr)
			got := Place(tc.w, tc.h, tc.hPos, tc.vPos, stnBlock).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

// ── Group F: equivalence tests for new content shapes ────────────────────────

func TestEquivalence_WideCharacters(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// CJK double-width characters.
		{"cjk-plain", lipgloss.NewStyle(), "こんにちは世界"},
		{"cjk-width", lipgloss.NewStyle().Width(20), "こんにちは世界"},
		{"cjk-bold", lipgloss.NewStyle().Bold(true), "こんにちは"},
		{"cjk-border", lipgloss.NewStyle().Border(lipgloss.NormalBorder()), "世界"},
		{"cjk-pad", lipgloss.NewStyle().Padding(0, 1), "こんにちは"},
		{"cjk-multiline", lipgloss.NewStyle(), "こんにちは\n世界"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_Emoji(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// Emoji with display-width considerations.
		{"emoji-plain", lipgloss.NewStyle(), "Hello 👋 World"},
		{"emoji-width", lipgloss.NewStyle().Width(20), "Hi 🌍"},
		{"emoji-bold", lipgloss.NewStyle().Bold(true), "Launch 🚀"},
		{"emoji-multiline", lipgloss.NewStyle(), "Hello 👋\nWorld 🌍"},
		{"emoji-border", lipgloss.NewStyle().Border(lipgloss.NormalBorder()), "🎉 done"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_PreStyledANSI(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// Content that already contains ANSI escape sequences.
		{"prestyle-plain", lipgloss.NewStyle(), "\x1b[1mHello\x1b[m world"},
		{"prestyle-width", lipgloss.NewStyle().Width(30), "\x1b[1mHello\x1b[m world"},
		{"prestyle-fg", lipgloss.NewStyle().Width(20), "\x1b[32mgreen\x1b[m text"},
		{"prestyle-multiline", lipgloss.NewStyle(), "\x1b[1mline one\x1b[m\n\x1b[4mline two\x1b[m"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_TabContent(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// Tab expansion through normalizeContent.
		{"tab-columns", lipgloss.NewStyle(), "col1\tcol2\tcol3"},
		{"tab-multiline", lipgloss.NewStyle(), "a\tb\nc\td"},
		{"tab-width2", lipgloss.NewStyle().TabWidth(2), "a\tb\tc"},
		{"tab-width8", lipgloss.NewStyle().TabWidth(8), "x\ty"},
		{"tab-border", lipgloss.NewStyle().Border(lipgloss.NormalBorder()), "name\tvalue"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_MaxWidthTruncation(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// MaxWidth triggers actual truncation.
		{"maxwidth-truncate-ascii", lipgloss.NewStyle().MaxWidth(5), "hello world"},
		{"maxwidth-truncate-longer", lipgloss.NewStyle().MaxWidth(10), "this is a very long line of text"},
		{"maxwidth-truncate-multiline", lipgloss.NewStyle().MaxWidth(5), "hello world\nfoo bar baz"},
		{"maxwidth-truncate-with-border", lipgloss.NewStyle().MaxWidth(10).Border(lipgloss.NormalBorder()), "hello world"},
		{"maxwidth-exact", lipgloss.NewStyle().MaxWidth(5), "hello"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}

func TestEquivalence_MaxHeightDrop(t *testing.T) {
	cases := []struct {
		name    string
		style   lipgloss.Style
		content string
	}{
		// MaxHeight triggers actual line dropping.
		{"maxheight-drop-some", lipgloss.NewStyle().MaxHeight(2), "a\nb\nc\nd"},
		{"maxheight-drop-many", lipgloss.NewStyle().MaxHeight(3), "aa\nbb\ncc\ndd\nee\nff\ngg\nhh\nii\njj"},
		{"maxheight-with-border", lipgloss.NewStyle().MaxHeight(4).Border(lipgloss.NormalBorder()), "a\nb\nc\nd\ne"},
		{"maxheight-exact", lipgloss.NewStyle().MaxHeight(3), "a\nb\nc"},
		{"maxheight-drop-with-padding", lipgloss.NewStyle().MaxHeight(3).Padding(1, 0), "a\nb\nc\nd\ne"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stainStyle := Compile(tc.style, TrueColor)
			want := tc.style.Render(tc.content)
			got := stainStyle.Render(tc.content).String()
			gotGrid := renderToGrid(got)
			wantGrid := renderToGrid(want)
			gridsEqual(t, tc.name, gotGrid, wantGrid)
		})
	}
}
