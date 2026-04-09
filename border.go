package stain

import (
	"image/color"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/pgavlin/stain/internal/encode"
)

// edgePattern is the precomputed rune cycle for a top/bottom border mid
// pattern. Single 1-cell runes get a bulk-appendable `repeated` buffer;
// multi-rune patterns fall through to the per-rune walk in appendHorizontalEdge.
type edgePattern struct {
	runes     []rune
	widths    []int // display width per rune; same length as runes
	repeated  []byte
	fastBytes int // bytes per cell when repeated is non-nil; 0 otherwise
}

// edgeFastRepeat is the maximum width covered by edgePattern.repeated. Wider
// edges fall back to a chunked append (still much faster than per-cell).
const edgeFastRepeat = 256

// makeEdgePattern decodes a border mid string into its rune cycle. An empty
// pattern is treated as " " (matches the original appendHorizontalEdge default).
func makeEdgePattern(s string) edgePattern {
	if s == "" {
		s = " "
	}
	runes := []rune(s)
	widths := make([]int, len(runes))
	for i, r := range runes {
		rw := ansi.StringWidth(string(r))
		if rw == 0 {
			rw = 1
		}
		widths[i] = rw
	}
	e := edgePattern{runes: runes, widths: widths}
	// Fast path: single 1-cell rune. Pre-render edgeFastRepeat copies of its
	// UTF-8 bytes so renders can bulk-append instead of looping.
	if len(runes) == 1 && widths[0] == 1 {
		var buf [utf8.UTFMax]byte
		n := utf8.EncodeRune(buf[:], runes[0])
		e.fastBytes = n
		e.repeated = make([]byte, 0, n*edgeFastRepeat)
		for i := 0; i < edgeFastRepeat; i++ {
			e.repeated = append(e.repeated, buf[:n]...)
		}
	}
	return e
}

// appendHorizontalEdge appends a top or bottom border edge to dst and returns
// the extended slice. width is the inner width (excluding corner runes).
// hasLeft/hasRight controls whether the corners appear.
func appendHorizontalEdge(dst []byte, left string, edge edgePattern, right string, width int, hasLeft, hasRight bool) []byte {
	if hasLeft && left != "" {
		dst = append(dst, left...)
	}
	if width > 0 && len(edge.runes) > 0 {
		// Fast path: single 1-cell rune. Bulk-copy from precomputed bytes.
		// Covers every concrete lipgloss border style.
		if edge.fastBytes > 0 {
			remaining := width
			for remaining > edgeFastRepeat {
				dst = append(dst, edge.repeated...)
				remaining -= edgeFastRepeat
			}
			dst = append(dst, edge.repeated[:remaining*edge.fastBytes]...)
		} else {
			// Slow path: multi-rune cycle, possibly with wide cells.
			emitted := 0
			i := 0
			for emitted < width {
				rw := edge.widths[i]
				if emitted+rw > width {
					// A wide rune doesn't fit in the remaining cells; pad with a
					// space to land exactly on width.
					dst = append(dst, ' ')
					emitted++
					continue
				}
				dst = appendRune(dst, edge.runes[i])
				emitted += rw
				i++
				if i >= len(edge.runes) {
					i = 0
				}
			}
		}
	}
	if hasRight && right != "" {
		dst = append(dst, right...)
	}
	return dst
}

// computeBlendGradients fills out with per-side gradient arrays from
// lipgloss.Blend1D. Writes into out (not s) so concurrent renders use
// independent storage. Cached by (s, borderTotalW, innerHeight).
func (s *Style) computeBlendGradients(out *blendGradients, borderTotalW, innerHeight int) {
	if out.style == s && out.totalW == borderTotalW && out.innerHeight == innerHeight && out.top != nil {
		return // cache hit — gradient slices still valid
	}
	gradient := lipgloss.Blend1D(
		(innerHeight+borderTotalW+2)*2,
		s.borderBlendFg...,
	)

	// Rotate array if offset is provided.
	if r := -s.borderBlendOffset; r != 0 {
		n := len(gradient)
		r %= n
		if r < 0 {
			r += n
		}
		reverseColors(gradient[:r])
		reverseColors(gradient[r:])
		reverseColors(gradient)
	}

	// Carve the single backing array into four per-side slices. Manual
	// arithmetic instead of a closure so the offset stays on the stack.
	cornerOff := borderTotalW + 2
	out.top = gradient[0:cornerOff]
	out.right = gradient[cornerOff : cornerOff+innerHeight]
	out.bottom = gradient[cornerOff+innerHeight : 2*cornerOff+innerHeight]
	out.left = gradient[2*cornerOff+innerHeight:]

	// Bottom and left are reversed because they are drawn in reverse order.
	reverseColors(out.bottom)
	reverseColors(out.left)

	out.style = s
	out.totalW = borderTotalW
	out.innerHeight = innerHeight
}

// reverseColors reverses a slice of colors in place.
func reverseColors(s []color.Color) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// appendBlendSGR appends a foreground SGR open (`\x1b[<params>m`) for c,
// or returns dst unchanged if c produces no color. Used by blend renderers
// to switch colors per cell without intervening resets.
func appendBlendSGR(dst []byte, c color.Color, p encode.Profile) []byte {
	startLen := len(dst)
	dst = append(dst, "\x1b["...)
	var added bool
	dst, added = encode.AppendForeground(dst, c, p)
	if added {
		return append(dst, 'm')
	}
	return dst[:startLen]
}

// writeBlendBorder writes a single border rune colored with the given gradient color.
func (s *Style) writeBlendBorder(out *Block, runeStr string, c color.Color) {
	startLen := len(out.buf)
	out.buf = appendBlendSGR(out.buf, c, encode.Profile(s.profile))
	sgrEmitted := len(out.buf) > startLen
	out.buf = append(out.buf, runeStr...)
	if sgrEmitted {
		out.buf = append(out.buf, encode.Reset...)
	}
}

// writeBlendHorizontalEdge writes a horizontal border edge with the blend
// gradient applied per grapheme. Walks the edge geometry directly instead
// of materializing an intermediate string.
func (s *Style) writeBlendHorizontalEdge(
	out *Block,
	leftCorner string,
	edge edgePattern,
	rightCorner string,
	width int,
	hasLeft, hasRight bool,
	gradient []color.Color,
) {
	p := encode.Profile(s.profile)
	gradIdx := 0

	// Left corner (one grapheme).
	if hasLeft && leftCorner != "" {
		if gradIdx < len(gradient) {
			out.buf = appendBlendSGR(out.buf, gradient[gradIdx], p)
		}
		out.buf = append(out.buf, leftCorner...)
		gradIdx++
	}

	// Edge cycle: walk runes covering exactly `width` cells, padding with
	// a space when a wide rune doesn't fit (matches appendHorizontalEdge).
	if width > 0 && len(edge.runes) > 0 {
		emitted := 0
		i := 0
		for emitted < width {
			rw := edge.widths[i]
			if emitted+rw > width {
				if gradIdx < len(gradient) {
					out.buf = appendBlendSGR(out.buf, gradient[gradIdx], p)
				}
				out.buf = append(out.buf, ' ')
				gradIdx++
				emitted++
				continue
			}
			if gradIdx < len(gradient) {
				out.buf = appendBlendSGR(out.buf, gradient[gradIdx], p)
			}
			out.buf = appendRune(out.buf, edge.runes[i])
			gradIdx++
			emitted += rw
			i++
			if i >= len(edge.runes) {
				i = 0
			}
		}
	}

	// Right corner.
	if hasRight && rightCorner != "" {
		if gradIdx < len(gradient) {
			out.buf = appendBlendSGR(out.buf, gradient[gradIdx], p)
		}
		out.buf = append(out.buf, rightCorner...)
		gradIdx++
	}

	out.buf = append(out.buf, encode.Reset...)
}
