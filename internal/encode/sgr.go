package encode

import (
	"fmt"
	"image/color"
	"strings"
)

// Builder accumulates SGR parameter strings and produces a final
// "\x1b[...m" sequence. The zero value is ready to use.
//
// Builder is meant to be used during stain.Compile only. Each call
// appends one parameter group; String() returns the assembled escape
// sequence (or "" if no parameters were added).
type Builder struct {
	params []string
}

// Bold adds the SGR bold attribute (1).
func (b *Builder) Bold() {
	b.params = append(b.params, "1")
}

// Faint adds the SGR faint attribute (2).
func (b *Builder) Faint() {
	b.params = append(b.params, "2")
}

// Italic adds the SGR italic attribute (3).
func (b *Builder) Italic() {
	b.params = append(b.params, "3")
}

// Underline adds the SGR underline attribute (4).
func (b *Builder) Underline() {
	b.params = append(b.params, "4")
}

// UnderlineStyle adds the SGR underline style parameter.
// style 1 (single) = "4", style 2 (double) = "4:2", etc.
func (b *Builder) UnderlineStyle(style int) {
	switch style {
	case 0: // none
		return
	case 1: // single
		b.params = append(b.params, "4")
	default:
		b.params = append(b.params, fmt.Sprintf("4:%d", style))
	}
}

// Blink adds the SGR blink attribute (5).
func (b *Builder) Blink() {
	b.params = append(b.params, "5")
}

// Reverse adds the SGR reverse attribute (7).
func (b *Builder) Reverse() {
	b.params = append(b.params, "7")
}

// Strikethrough adds the SGR strikethrough attribute (9).
func (b *Builder) Strikethrough() {
	b.params = append(b.params, "9")
}

// Foreground appends a foreground color group for the given profile.
// If the resulting string is empty (NoColor or nil color), nothing is appended.
func (b *Builder) Foreground(c color.Color, p Profile) {
	if s := Foreground(c, p); s != "" {
		b.params = append(b.params, s)
	}
}

// Background appends a background color group for the given profile.
func (b *Builder) Background(c color.Color, p Profile) {
	if s := Background(c, p); s != "" {
		b.params = append(b.params, s)
	}
}

// String returns the assembled escape sequence, or "" if no parameters
// were added.
func (b *Builder) String() string {
	if len(b.params) == 0 {
		return ""
	}
	return "\x1b[" + strings.Join(b.params, ";") + "m"
}

// Reset is the SGR reset escape sequence used to terminate any styled
// text. It is exported as a constant so the public stain package can
// reference it without re-encoding.
//
// Uses the parameter-less form ("\x1b[m" == "\x1b[0m" per ECMA-48) to
// save two bytes per reset. Lipgloss does the same.
const Reset = "\x1b[m"
