package stain

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestCompile_Empty(t *testing.T) {
	s := Compile(lipgloss.NewStyle(), TrueColor)
	if s == nil {
		t.Fatal("Compile returned nil")
	}
	if s.textOpen != "" {
		t.Errorf("empty style textOpen = %q, want %q", s.textOpen, "")
	}
	if s.textClose != "" {
		t.Errorf("empty style textClose = %q, want %q", s.textClose, "")
	}
}

func TestCompile_Bold(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	if s.textOpen != "\x1b[1m" {
		t.Errorf("bold textOpen = %q, want %q", s.textOpen, "\x1b[1m")
	}
	if s.textClose != "\x1b[m" {
		t.Errorf("bold textClose = %q, want %q", s.textClose, "\x1b[m")
	}
}

func TestCompile_FgBg(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(lipgloss.NewStyle().Foreground(red).Background(blue), TrueColor)
	want := "\x1b[38;2;255;0;0;48;2;0;0;255m"
	if s.textOpen != want {
		t.Errorf("fg+bg textOpen = %q, want %q", s.textOpen, want)
	}
}

func TestCompile_NoColorProfile(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	s := Compile(lipgloss.NewStyle().Bold(true).Foreground(red), NoColor)
	if s.textOpen != "\x1b[1m" {
		t.Errorf("nocolor+bold textOpen = %q, want %q", s.textOpen, "\x1b[1m")
	}
}

func TestRender_Plain(t *testing.T) {
	s := Compile(lipgloss.NewStyle(), TrueColor)
	b := s.Render("hello")
	if b.String() != "hello" {
		t.Errorf("plain Render = %q, want %q", b.String(), "hello")
	}
	if b.Width() != 5 {
		t.Errorf("plain Render Width = %d, want 5", b.Width())
	}
	if b.Height() != 1 {
		t.Errorf("plain Render Height = %d, want 1", b.Height())
	}
}

func TestRender_Bold(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	b := s.Render("hi")
	want := "\x1b[1mhi\x1b[m"
	if b.String() != want {
		t.Errorf("bold Render = %q, want %q", b.String(), want)
	}
	if b.Width() != 2 {
		t.Errorf("bold Render Width = %d, want 2", b.Width())
	}
}

func TestRender_MultiLine(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	b := s.Render("hi\nworld")
	want := "\x1b[1mhi\x1b[m\n\x1b[1mworld\x1b[m"
	if b.String() != want {
		t.Errorf("multi-line Render = %q, want %q", b.String(), want)
	}
	if b.Width() != 5 {
		t.Errorf("multi-line Width = %d, want 5", b.Width())
	}
	if b.Height() != 2 {
		t.Errorf("multi-line Height = %d, want 2", b.Height())
	}
}

func TestStyle_String(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	got := s.String("hi")
	want := "\x1b[1mhi\x1b[m"
	if got != want {
		t.Errorf("String = %q, want %q", got, want)
	}
}

func TestRender_PaddingHorizontal(t *testing.T) {
	s := Compile(lipgloss.NewStyle().PaddingLeft(2).PaddingRight(3), TrueColor)
	b := s.Render("hi")
	want := "  hi   "
	if b.String() != want {
		t.Errorf("padding Render = %q, want %q", b.String(), want)
	}
	if b.Width() != 7 {
		t.Errorf("padding Width = %d, want 7", b.Width())
	}
	if b.Height() != 1 {
		t.Errorf("padding Height = %d, want 1", b.Height())
	}
}

func TestRender_PaddingVertical(t *testing.T) {
	s := Compile(lipgloss.NewStyle().PaddingTop(1).PaddingBottom(2), TrueColor)
	b := s.Render("hi")
	want := "  \nhi\n  \n  "
	if b.String() != want {
		t.Errorf("padding Render = %q, want %q", b.String(), want)
	}
	if b.Height() != 4 {
		t.Errorf("padding Height = %d, want 4", b.Height())
	}
}

func TestRender_PaddingAllSides(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Padding(1), TrueColor)
	b := s.Render("hi")
	// Top pad = 1 line of width 4, content with horiz pad (1+2+1=4),
	// bottom pad = 1 line of width 4.
	want := "    \n hi \n    "
	if b.String() != want {
		t.Errorf("all-sides padding = %q, want %q", b.String(), want)
	}
	if b.Width() != 4 {
		t.Errorf("padding Width = %d, want 4", b.Width())
	}
	if b.Height() != 3 {
		t.Errorf("padding Height = %d, want 3", b.Height())
	}
}

func TestRender_WidthLeft(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(10), TrueColor)
	b := s.Render("hi")
	if b.String() != "hi        " {
		t.Errorf("width-left Render = %q, want %q", b.String(), "hi        ")
	}
	if b.Width() != 10 {
		t.Errorf("width-left Width = %d, want 10", b.Width())
	}
}

func TestRender_WidthRight(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(10).Align(lipgloss.Right), TrueColor)
	b := s.Render("hi")
	if b.String() != "        hi" {
		t.Errorf("width-right Render = %q, want %q", b.String(), "        hi")
	}
}

func TestRender_WidthCenter(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(10).Align(lipgloss.Center), TrueColor)
	b := s.Render("hi")
	if b.String() != "    hi    " {
		t.Errorf("width-center Render = %q, want %q", b.String(), "    hi    ")
	}
}

func TestRender_WidthWithPadding(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(10).PaddingLeft(2), TrueColor)
	b := s.Render("hi")
	if b.String() != "  hi      " {
		t.Errorf("width+padding Render = %q, want %q", b.String(), "  hi      ")
	}
}

func TestCompile_Width(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(20), TrueColor)
	if s.width != 20 {
		t.Errorf("width = %d, want 20", s.width)
	}
}

func TestCompile_AlignCenter(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(20).Align(lipgloss.Center), TrueColor)
	if s.hAlign != lipgloss.Center {
		t.Errorf("hAlign = %v, want Center", s.hAlign)
	}
}

func TestCompile_Padding(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Padding(1, 2, 3, 4), TrueColor)
	if s.padTop != 1 {
		t.Errorf("padTop = %d, want 1", s.padTop)
	}
	if s.padRight != 2 {
		t.Errorf("padRight = %d, want 2", s.padRight)
	}
	if s.padBot != 3 {
		t.Errorf("padBot = %d, want 3", s.padBot)
	}
	if s.padLeft != 4 {
		t.Errorf("padLeft = %d, want 4", s.padLeft)
	}
	if s.padLeftStr != "    " {
		t.Errorf("padLeftStr = %q, want %q", s.padLeftStr, "    ")
	}
	if s.padRightStr != "  " {
		t.Errorf("padRightStr = %q, want %q", s.padRightStr, "  ")
	}
}

func TestCompile_Margin(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Margin(1, 2, 3, 4), TrueColor)
	if s.marginTop != 1 || s.marginRight != 2 || s.marginBot != 3 || s.marginLeft != 4 {
		t.Errorf("margin = (%d,%d,%d,%d), want (1,2,3,4)",
			s.marginTop, s.marginRight, s.marginBot, s.marginLeft)
	}
	if s.marginLeftStr != "    " {
		t.Errorf("marginLeftStr = %q, want %q", s.marginLeftStr, "    ")
	}
	if s.marginRightStr != "  " {
		t.Errorf("marginRightStr = %q, want %q", s.marginRightStr, "  ")
	}
}

func TestRender_Margin(t *testing.T) {
	s := Compile(lipgloss.NewStyle().MarginLeft(2).MarginRight(3), TrueColor)
	b := s.Render("hi")
	want := "  hi   "
	if b.String() != want {
		t.Errorf("margin Render = %q, want %q", b.String(), want)
	}
}

func TestRender_MarginVertical(t *testing.T) {
	s := Compile(lipgloss.NewStyle().MarginTop(1).MarginBottom(1), TrueColor)
	b := s.Render("hi")
	want := "  \nhi\n  "
	if b.String() != want {
		t.Errorf("margin-vert Render = %q, want %q", b.String(), want)
	}
	if b.Height() != 3 {
		t.Errorf("margin-vert Height = %d, want 3", b.Height())
	}
}

func TestCompile_Height(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Height(10), TrueColor)
	if s.height != 10 {
		t.Errorf("height = %d, want 10", s.height)
	}
}

func TestCompile_VAlignBottom(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Height(10).AlignVertical(lipgloss.Bottom), TrueColor)
	if s.vAlign != lipgloss.Bottom {
		t.Errorf("vAlign = %v, want Bottom", s.vAlign)
	}
}

func TestRender_HeightTop(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Height(4), TrueColor)
	b := s.Render("hi")
	want := "hi\n  \n  \n  "
	if b.String() != want {
		t.Errorf("height-top Render = %q, want %q", b.String(), want)
	}
	if b.Height() != 4 {
		t.Errorf("height-top Height = %d, want 4", b.Height())
	}
}

func TestRender_HeightBottom(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Height(4).AlignVertical(lipgloss.Bottom), TrueColor)
	b := s.Render("hi")
	want := "  \n  \n  \nhi"
	if b.String() != want {
		t.Errorf("height-bottom Render = %q, want %q", b.String(), want)
	}
}

func TestRender_HeightCenter(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Height(5).AlignVertical(lipgloss.Center), TrueColor)
	b := s.Render("hi")
	want := "  \n  \nhi\n  \n  "
	if b.String() != want {
		t.Errorf("height-center Render = %q, want %q", b.String(), want)
	}
}

func TestRender_BorderColor(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(red),
		TrueColor,
	)
	b := s.Render("hi")
	out := b.String()
	if !contains(out, "\x1b[38;2;255;0;0m") {
		t.Errorf("border-color Render did not contain red SGR; got %q", out)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestRender_BorderAllSides(t *testing.T) {
	s := Compile(
		lipgloss.NewStyle().Border(lipgloss.NormalBorder()),
		TrueColor,
	)
	b := s.Render("hi")
	want := "┌──┐\n│hi│\n└──┘"
	if b.String() != want {
		t.Errorf("border-all Render = %q, want %q", b.String(), want)
	}
	if b.Width() != 4 {
		t.Errorf("border-all Width = %d, want 4", b.Width())
	}
	if b.Height() != 3 {
		t.Errorf("border-all Height = %d, want 3", b.Height())
	}
}

func TestRender_BorderLeftRight(t *testing.T) {
	s := Compile(
		lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).BorderLeft(true).BorderRight(true),
		TrueColor,
	)
	b := s.Render("hi")
	want := "│hi│"
	if b.String() != want {
		t.Errorf("border-LR Render = %q, want %q", b.String(), want)
	}
	if b.Width() != 4 {
		t.Errorf("border-LR Width = %d, want 4", b.Width())
	}
}

func TestRender_MaxWidth(t *testing.T) {
	s := Compile(lipgloss.NewStyle().MaxWidth(3), TrueColor)
	b := s.Render("hello")
	if b.String() != "hel" {
		t.Errorf("maxwidth Render = %q, want %q", b.String(), "hel")
	}
}

func TestRender_MaxHeight(t *testing.T) {
	s := Compile(lipgloss.NewStyle().MaxHeight(2), TrueColor)
	b := s.Render("a\nb\nc\nd")
	want := "a\nb"
	if b.String() != want {
		t.Errorf("maxheight Render = %q, want %q", b.String(), want)
	}
}

func TestRender_Wrap(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Width(5), TrueColor)
	b := s.Render("hello world")
	want := "hello\nworld"
	if b.String() != want {
		t.Errorf("wrap Render = %q, want %q", b.String(), want)
	}
}

func TestRender_TabExpand(t *testing.T) {
	s := Compile(lipgloss.NewStyle(), TrueColor)
	b := s.Render("a\tb")
	want := "a    b"
	if b.String() != want {
		t.Errorf("tab Render = %q, want %q", b.String(), want)
	}
}

func TestRender_CRLF(t *testing.T) {
	// With no properties set, lipgloss preserves CRLF (early return path).
	s := Compile(lipgloss.NewStyle(), TrueColor)
	b := s.Render("hi\r\nworld")
	if b.String() != "hi\r\nworld" {
		t.Errorf("CRLF Render (no props) = %q, want %q", b.String(), "hi\r\nworld")
	}

	// With properties set, lipgloss normalizes CRLF to LF.
	s2 := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	b2 := s2.Render("hi\r\nworld")
	got := b2.String()
	if contains(got, "\r") {
		t.Errorf("CRLF Render (with props) should not contain CR; got %q", got)
	}
}

func TestRender_BorderBlend(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForegroundBlend(red, blue),
		TrueColor,
	)
	b := s.Render("hi")
	out := b.String()
	if !contains(out, "38;2;255;0;0") {
		t.Errorf("blend Render missing red endpoint; got %q", out)
	}
	if !contains(out, "38;2;0;0;255") {
		t.Errorf("blend Render missing blue endpoint; got %q", out)
	}
}

func TestRender_Hyperlink(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Hyperlink("https://example.com"), TrueColor)
	b := s.Render("click")
	out := b.String()
	if !contains(out, "\x1b]8;;https://example.com\a") {
		t.Errorf("hyperlink Render did not contain OSC 8; got %q", out)
	}
	if !contains(out, "\x1b]8;;\a") {
		t.Errorf("hyperlink Render did not contain OSC 8 close; got %q", out)
	}
}

func TestRenderBlock_BasicNesting(t *testing.T) {
	inner := Compile(lipgloss.NewStyle().Bold(true), TrueColor)
	innerBlock := inner.Render("hi")

	outer := Compile(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), TrueColor)
	out := outer.RenderBlock(innerBlock)

	got := out.String()
	if !contains(got, "\x1b[1mhi\x1b[m") {
		t.Errorf("RenderBlock did not preserve inner styling; got %q", got)
	}
	if !contains(got, "│") {
		t.Errorf("RenderBlock did not emit outer border; got %q", got)
	}
}

func TestCompile_NormalBorder(t *testing.T) {
	s := Compile(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), TrueColor)
	if !s.hasBorder {
		t.Error("hasBorder = false, want true")
	}
	if s.borderLeftW != 1 {
		t.Errorf("borderLeftW = %d, want 1", s.borderLeftW)
	}
	if s.borderRightW != 1 {
		t.Errorf("borderRightW = %d, want 1", s.borderRightW)
	}
	if len(s.styledLeft) != 1 {
		t.Errorf("len(styledLeft) = %d, want 1", len(s.styledLeft))
	}
	if s.styledLeft[0] != "│" {
		t.Errorf("styledLeft[0] = %q, want %q", s.styledLeft[0], "│")
	}
}
