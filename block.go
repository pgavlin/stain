package stain

import (
	"image/color"
	"io"
)

// lineInfo holds the text and display width of a single content line.
// Kept as a package-level type so Block.lineCache can reuse it without
// per-call slice header allocations.
type lineInfo struct {
	text  string
	width int
}

// blendGradients holds per-side color gradients for BorderForegroundBlend.
// Lives on Block (not Style) so concurrent renders use independent storage.
// Cached by (style, totalW, innerHeight) -- a mismatch triggers recomputation.
type blendGradients struct {
	style       *Style // identity key — invalidate if a different Style renders
	totalW      int
	innerHeight int
	top         []color.Color
	right       []color.Color
	bottom      []color.Color
	left        []color.Color
}

// Block is rendered, measured terminal content. The zero value is a
// valid empty block (width 0, height 0, no bytes).
//
// Block carries the rendered bytes alongside its measured dimensions
// and per-line byte offsets, so layout primitives can compose multiple
// Blocks without re-measuring.
//
// A Block's underlying buffer is owned by the Block; callers must not
// retain slices returned by Bytes across mutations.
type Block struct {
	buf          []byte         // owned; the rendered bytes (may include ANSI escapes)
	lineOffsets  []int          // start byte of each line; len == height + 1 when populated
	lineCache    []lineInfo     // scratch slice reused by RenderTo to avoid per-call alloc
	normScratch  []byte         // scratch buffer for tab/CRLF normalization
	blendScratch blendGradients // scratch space for border-blend gradients (only touched when blend is active)
	width        int            // max display width across all lines
	height       int            // line count
}

// Width returns the maximum display width across all lines of b.
func (b Block) Width() int { return b.width }

// Height returns the number of lines in b.
func (b Block) Height() int { return b.height }

// Bytes returns the rendered bytes. The returned slice aliases the
// Block's internal buffer; callers must not modify it and must not
// retain it past the next Reset or render into the same Block.
func (b Block) Bytes() []byte { return b.buf }

// String returns the rendered bytes as a string. This copies the bytes.
func (b Block) String() string { return string(b.buf) }

// WriteTo writes the rendered bytes to w. Implements io.WriterTo.
func (b Block) WriteTo(w io.Writer) (int64, error) {
	if len(b.buf) == 0 {
		return 0, nil
	}
	n, err := w.Write(b.buf)
	return int64(n), err
}

// Reset clears b but retains its underlying buffer capacity for reuse.
// Use Reset between renders in a hot loop to avoid allocation.
func (b *Block) Reset() {
	b.buf = b.buf[:0]
	b.lineOffsets = b.lineOffsets[:0]
	b.lineCache = b.lineCache[:0]
	b.width = 0
	b.height = 0
}
