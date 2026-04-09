package encode

import (
	"image/color"
	"testing"
)

func TestForegroundNoColor(t *testing.T) {
	got := Foreground(color.RGBA{R: 255, G: 0, B: 0, A: 255}, ProfileNoColor)
	if got != "" {
		t.Errorf("Foreground(red, NoColor) = %q, want %q", got, "")
	}
}

func TestForegroundTrueColor(t *testing.T) {
	got := Foreground(color.RGBA{R: 255, G: 0, B: 0, A: 255}, ProfileTrueColor)
	want := "38;2;255;0;0"
	if got != want {
		t.Errorf("Foreground(red, TrueColor) = %q, want %q", got, want)
	}
}

func TestBackgroundTrueColor(t *testing.T) {
	got := Background(color.RGBA{R: 0, G: 128, B: 255, A: 255}, ProfileTrueColor)
	want := "48;2;0;128;255"
	if got != want {
		t.Errorf("Background(blue, TrueColor) = %q, want %q", got, want)
	}
}

func TestForegroundNilNoOp(t *testing.T) {
	got := Foreground(nil, ProfileTrueColor)
	if got != "" {
		t.Errorf("Foreground(nil, TrueColor) = %q, want %q", got, "")
	}
}

func TestForegroundANSI256_Red(t *testing.T) {
	// (255, 0, 0) → palette index 196 (the bright red in xterm 256)
	got := Foreground(color.RGBA{R: 255, G: 0, B: 0, A: 255}, ProfileANSI256)
	want := "38;5;196"
	if got != want {
		t.Errorf("Foreground(red, ANSI256) = %q, want %q", got, want)
	}
}

func TestForegroundANSI256_Black(t *testing.T) {
	got := Foreground(color.RGBA{A: 255}, ProfileANSI256)
	want := "38;5;16"
	if got != want {
		t.Errorf("Foreground(black, ANSI256) = %q, want %q", got, want)
	}
}

func TestForegroundANSI256_Grey(t *testing.T) {
	got := Foreground(color.RGBA{R: 128, G: 128, B: 128, A: 255}, ProfileANSI256)
	if got == "" {
		t.Errorf("Foreground(grey, ANSI256) = %q, want non-empty", got)
	}
}

func TestForegroundANSI16_Red(t *testing.T) {
	got := Foreground(color.RGBA{R: 255, G: 0, B: 0, A: 255}, ProfileANSI16)
	want := "91"
	if got != want {
		t.Errorf("Foreground(red, ANSI16) = %q, want %q", got, want)
	}
}

func TestForegroundANSI16_DarkRed(t *testing.T) {
	got := Foreground(color.RGBA{R: 128, G: 0, B: 0, A: 255}, ProfileANSI16)
	want := "31"
	if got != want {
		t.Errorf("Foreground(darkred, ANSI16) = %q, want %q", got, want)
	}
}

func TestBackgroundANSI16_BrightWhite(t *testing.T) {
	got := Background(color.RGBA{R: 255, G: 255, B: 255, A: 255}, ProfileANSI16)
	want := "107"
	if got != want {
		t.Errorf("Background(white, ANSI16) = %q, want %q", got, want)
	}
}
