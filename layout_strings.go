package stain

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// JoinStringHorizontal is a convenience wrapper around JoinHorizontal
// that accepts raw strings instead of pre-measured Blocks.
func JoinStringHorizontal(pos lipgloss.Position, lines ...string) Block {
	var out Block
	JoinStringHorizontalTo(&out, pos, lines...)
	return out
}

// JoinStringHorizontalTo is the output-parameter form of JoinStringHorizontal.
func JoinStringHorizontalTo(out *Block, pos lipgloss.Position, lines ...string) {
	blocks := make([]Block, len(lines))
	for i, s := range lines {
		blocks[i] = stringToBlock(s)
	}
	JoinHorizontalTo(out, pos, blocks...)
}

// JoinStringVertical is a convenience wrapper around JoinVertical
// that accepts raw strings instead of pre-measured Blocks.
func JoinStringVertical(pos lipgloss.Position, lines ...string) Block {
	var out Block
	JoinStringVerticalTo(&out, pos, lines...)
	return out
}

// JoinStringVerticalTo is the output-parameter form of JoinStringVertical.
func JoinStringVerticalTo(out *Block, pos lipgloss.Position, lines ...string) {
	blocks := make([]Block, len(lines))
	for i, s := range lines {
		blocks[i] = stringToBlock(s)
	}
	JoinVerticalTo(out, pos, blocks...)
}

// stringToBlock parses s into a Block with measured width, height, and
// per-line offsets. Layout follows the populateLineOffsets convention:
// lineOffsets[i] is the byte offset where line i starts, and the slice
// ends with a sentinel equal to len(s) so consumers can compute line i's
// extent as lineOffsets[i:i+1].
func stringToBlock(s string) Block {
	if s == "" {
		return Block{}
	}

	lineOffsets := make([]int, 0, 4)
	lineOffsets = append(lineOffsets, 0)

	maxW := 0
	measure := func(line string) {
		if w := ansi.StringWidth(line); w > maxW {
			maxW = w
		}
	}

	lineStart := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			measure(s[lineStart:i])
			lineOffsets = append(lineOffsets, i+1)
			lineStart = i + 1
		}
	}
	// Final line — the segment after the last '\n'. It is always present
	// (possibly empty, in the trailing-newline case) so the lineOffsets
	// sentinel always lands on len(s).
	measure(s[lineStart:])
	lineOffsets = append(lineOffsets, len(s))

	return Block{
		buf:         []byte(s),
		lineOffsets: lineOffsets,
		width:       maxW,
		height:      len(lineOffsets) - 1,
	}
}
