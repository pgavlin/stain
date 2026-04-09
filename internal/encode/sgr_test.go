package encode

import (
	"image/color"
	"testing"
)

func TestSGR_Empty(t *testing.T) {
	var b Builder
	got := b.String()
	if got != "" {
		t.Errorf("empty SGR = %q, want %q", got, "")
	}
}

func TestSGR_Bold(t *testing.T) {
	var b Builder
	b.Bold()
	got := b.String()
	want := "\x1b[1m"
	if got != want {
		t.Errorf("bold SGR = %q, want %q", got, want)
	}
}

func TestSGR_BoldItalic(t *testing.T) {
	var b Builder
	b.Bold()
	b.Italic()
	got := b.String()
	want := "\x1b[1;3m"
	if got != want {
		t.Errorf("bold+italic SGR = %q, want %q", got, want)
	}
}

func TestSGR_FgTrueColor(t *testing.T) {
	var b Builder
	b.Foreground(color.RGBA{R: 255, A: 255}, ProfileTrueColor)
	got := b.String()
	want := "\x1b[38;2;255;0;0m"
	if got != want {
		t.Errorf("fg SGR = %q, want %q", got, want)
	}
}

func TestSGR_BoldFgBg(t *testing.T) {
	var b Builder
	b.Bold()
	b.Foreground(color.RGBA{R: 255, A: 255}, ProfileTrueColor)
	b.Background(color.RGBA{B: 255, A: 255}, ProfileTrueColor)
	got := b.String()
	want := "\x1b[1;38;2;255;0;0;48;2;0;0;255m"
	if got != want {
		t.Errorf("combined SGR = %q, want %q", got, want)
	}
}

func TestSGR_NoColorFg(t *testing.T) {
	var b Builder
	b.Bold()
	b.Foreground(color.RGBA{R: 255, A: 255}, ProfileNoColor)
	got := b.String()
	want := "\x1b[1m"
	if got != want {
		t.Errorf("no-color SGR = %q, want %q", got, want)
	}
}
