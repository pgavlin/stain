// Package encode produces ANSI byte sequences for color and SGR
// attributes. It exists so the public stain package can build a Style's
// precomputed cache without exposing encoding details.
package encode

import (
	"fmt"
	"image/color"
	"strconv"
)

// Profile mirrors stain.Profile inside this internal package to avoid
// an import cycle. Keep the values identical.
type Profile int

const (
	ProfileNoColor   Profile = 0
	ProfileANSI16    Profile = 1
	ProfileANSI256   Profile = 2
	ProfileTrueColor Profile = 3
)

// Foreground returns the SGR parameter sub-string (without leading
// ESC[ or trailing m) that sets the foreground to c for the given
// profile. Returns "" if c is nil or the profile is NoColor.
func Foreground(c color.Color, p Profile) string {
	if c == nil || p == ProfileNoColor {
		return ""
	}
	r, g, b, _ := c.RGBA()
	r8, g8, b8 := byte(r>>8), byte(g>>8), byte(b>>8)
	switch p {
	case ProfileTrueColor:
		return fmt.Sprintf("38;2;%d;%d;%d", r8, g8, b8)
	case ProfileANSI256:
		return fmt.Sprintf("38;5;%d", rgbToANSI256(r8, g8, b8))
	case ProfileANSI16:
		idx := rgbToANSI16(r8, g8, b8)
		return fmt.Sprintf("%d", ansi16FG(idx))
	}
	return ""
}

// AppendForeground appends the SGR parameter substring for setting the
// foreground color (without the leading "\x1b[" or trailing 'm') to dst.
// The returned bool is true if anything was appended; false if c is nil
// or p is ProfileNoColor. This is the zero-allocation analog of Foreground —
// use it on the render hot path.
func AppendForeground(dst []byte, c color.Color, p Profile) ([]byte, bool) {
	if c == nil || p == ProfileNoColor {
		return dst, false
	}
	r, g, b, _ := c.RGBA()
	r8, g8, b8 := byte(r>>8), byte(g>>8), byte(b>>8)
	switch p {
	case ProfileTrueColor:
		dst = append(dst, "38;2;"...)
		dst = strconv.AppendUint(dst, uint64(r8), 10)
		dst = append(dst, ';')
		dst = strconv.AppendUint(dst, uint64(g8), 10)
		dst = append(dst, ';')
		dst = strconv.AppendUint(dst, uint64(b8), 10)
		return dst, true
	case ProfileANSI256:
		dst = append(dst, "38;5;"...)
		dst = strconv.AppendUint(dst, uint64(rgbToANSI256(r8, g8, b8)), 10)
		return dst, true
	case ProfileANSI16:
		idx := rgbToANSI16(r8, g8, b8)
		dst = strconv.AppendUint(dst, uint64(ansi16FG(idx)), 10)
		return dst, true
	}
	return dst, false
}

// Background returns the SGR parameter sub-string for setting the
// background. Same semantics as Foreground.
func Background(c color.Color, p Profile) string {
	if c == nil || p == ProfileNoColor {
		return ""
	}
	r, g, b, _ := c.RGBA()
	r8, g8, b8 := byte(r>>8), byte(g>>8), byte(b>>8)
	switch p {
	case ProfileTrueColor:
		return fmt.Sprintf("48;2;%d;%d;%d", r8, g8, b8)
	case ProfileANSI256:
		return fmt.Sprintf("48;5;%d", rgbToANSI256(r8, g8, b8))
	case ProfileANSI16:
		idx := rgbToANSI16(r8, g8, b8)
		return fmt.Sprintf("%d", ansi16BG(idx))
	}
	return ""
}

// rgbToANSI16 returns 0..15: 0..7 are non-bright, 8..15 are bright.
//
// We use a simple "is the channel above the bright threshold (192)?"
// classifier; this matches the xterm convention and is good enough for
// the use cases stain targets.
func rgbToANSI16(r, g, b byte) byte {
	const bright = 192
	idx := byte(0)
	if r >= 128 {
		idx |= 1
	}
	if g >= 128 {
		idx |= 2
	}
	if b >= 128 {
		idx |= 4
	}
	if r >= bright || g >= bright || b >= bright {
		idx |= 8
	}
	return idx
}

// ansi16FG converts a 0..15 palette index to the SGR foreground code.
// 0..7 → 30..37, 8..15 → 90..97.
func ansi16FG(i byte) int {
	if i < 8 {
		return 30 + int(i)
	}
	return 90 + int(i-8)
}

// ansi16BG converts a 0..15 palette index to the SGR background code.
// 0..7 → 40..47, 8..15 → 100..107.
func ansi16BG(i byte) int {
	if i < 8 {
		return 40 + int(i)
	}
	return 100 + int(i-8)
}

// rgbToANSI256 converts an 8-bit RGB triple to the closest xterm-256
// palette index using the well-known 6×6×6 cube + 24-step grayscale ramp.
//
// The 16 base colors (0..15) are skipped because they vary by terminal
// theme; we always quantize into the cube or grayscale region.
func rgbToANSI256(r, g, b byte) byte {
	// Detect grayscale: if r == g == b, use the grayscale ramp.
	if r == g && g == b {
		// 24 steps from index 232..255 plus black at 16 and white at 231.
		if r < 8 {
			return 16
		}
		if r > 248 {
			return 231
		}
		// Map 8..248 → 232..255 (24 steps).
		return 232 + byte(((uint16(r)-8)*24)/240)
	}
	// 6×6×6 color cube. Each axis is quantized to 6 levels.
	rc := quantize6(r)
	gc := quantize6(g)
	bc := quantize6(b)
	return byte(16 + 36*rc + 6*gc + bc)
}

// quantize6 returns 0..5 for the closest xterm cube level for v.
func quantize6(v byte) int {
	switch {
	case v < 48:
		return 0
	case v < 115:
		return 1
	case v < 155:
		return 2
	case v < 195:
		return 3
	case v < 235:
		return 4
	}
	return 5
}
