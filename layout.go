package stain

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// JoinHorizontal places blocks side by side, aligning rows according to
// pos (Top, Center, or Bottom). Shorter blocks are padded with spaces.
func JoinHorizontal(pos lipgloss.Position, blocks ...Block) Block {
	var out Block
	JoinHorizontalTo(&out, pos, blocks...)
	return out
}

// JoinHorizontalTo is the output-parameter form of JoinHorizontal.
// It resets out before writing, reusing its buffer capacity.
func JoinHorizontalTo(out *Block, pos lipgloss.Position, blocks ...Block) {
	out.Reset()
	if len(blocks) == 0 {
		return
	}

	totalW := 0
	maxH := 0
	for _, b := range blocks {
		totalW += b.width
		if b.height > maxH {
			maxH = b.height
		}
	}

	// posMul encodes alignment as a half-step multiplier so we can compute
	// each block's row offset inline: offset = (maxH - b.height) * posMul / 2.
	// Top=0 → offset 0, Center=1 → gap/2, Bottom=2 → gap.
	var posMul int
	switch pos {
	case lipgloss.Bottom:
		posMul = 2
	case lipgloss.Center:
		posMul = 1
	}

	getLine := func(b *Block, i int) []byte {
		if i < 0 || i >= b.height {
			return nil
		}
		start := b.lineOffsets[i]
		end := b.lineOffsets[i+1]
		if end > start && b.buf[end-1] == '\n' {
			end--
		}
		return b.buf[start:end]
	}

	for row := 0; row < maxH; row++ {
		if row > 0 {
			out.buf = append(out.buf, '\n')
		}
		for i := range blocks {
			b := &blocks[i]
			offset := (maxH - b.height) * posMul / 2
			localRow := row - offset
			line := getLine(b, localRow)
			if line != nil {
				out.buf = append(out.buf, line...)
				// Pad short lines to the block's measured width so
				// columns stay aligned when lines vary in display width.
				if lw := ansi.StringWidth(string(line)); lw < b.width {
					out.buf = appendSpaces(out.buf, b.width-lw)
				}
			} else {
				out.buf = appendSpaces(out.buf, b.width)
			}
		}
	}

	out.width = totalW
	out.height = maxH
	populateLineOffsets(out)
}

// JoinVertical stacks blocks top-to-bottom, aligning columns according
// to pos (Left, Center, or Right). Narrower blocks are padded with spaces.
func JoinVertical(pos lipgloss.Position, blocks ...Block) Block {
	var out Block
	JoinVerticalTo(&out, pos, blocks...)
	return out
}

// JoinVerticalTo is the output-parameter form of JoinVertical.
// It resets out before writing, reusing its buffer capacity.
func JoinVerticalTo(out *Block, pos lipgloss.Position, blocks ...Block) {
	out.Reset()
	if len(blocks) == 0 {
		return
	}

	maxW := 0
	totalH := 0
	for _, b := range blocks {
		if b.width > maxW {
			maxW = b.width
		}
		totalH += b.height
	}

	getLine := func(b Block, i int) []byte {
		if i < 0 || i >= b.height {
			return nil
		}
		start := b.lineOffsets[i]
		end := b.lineOffsets[i+1]
		if end > start && b.buf[end-1] == '\n' {
			end--
		}
		return b.buf[start:end]
	}

	first := true
	for _, b := range blocks {
		for i := 0; i < b.height; i++ {
			if !first {
				out.buf = append(out.buf, '\n')
			}
			first = false
			line := getLine(b, i)
			gap := maxW - b.width
			var padL, padR int
			switch pos {
			case lipgloss.Right:
				padL = gap
			case lipgloss.Center:
				padL = gap / 2
				padR = gap - padL
			default:
				padR = gap
			}
			out.buf = appendSpaces(out.buf, padL)
			out.buf = append(out.buf, line...)
			// Pad short lines within the block to b.width before
			// adding the inter-block alignment gap.
			if lw := ansi.StringWidth(string(line)); lw < b.width {
				out.buf = appendSpaces(out.buf, b.width-lw)
			}
			out.buf = appendSpaces(out.buf, padR)
		}
	}

	out.width = maxW
	out.height = totalH
	populateLineOffsets(out)
}

// Place centers b inside a w-by-h cell, using hPos and vPos to control
// horizontal and vertical alignment respectively.
func Place(w, h int, hPos, vPos lipgloss.Position, b Block) Block {
	var out Block
	PlaceTo(&out, w, h, hPos, vPos, b)
	return out
}

// PlaceTo is the output-parameter form of Place.
// It resets out before writing, reusing its buffer capacity.
func PlaceTo(out *Block, w, h int, hPos, vPos lipgloss.Position, b Block) {
	out.Reset()

	hGap := w - b.width
	vGap := h - b.height

	var padL, padR int
	if hGap > 0 {
		switch hPos {
		case lipgloss.Right:
			padL = hGap
		case lipgloss.Center:
			padL = hGap / 2
			padR = hGap - padL
		default:
			padR = hGap
		}
	}

	var padT, padB int
	if vGap > 0 {
		switch vPos {
		case lipgloss.Bottom:
			padT = vGap
		case lipgloss.Center:
			padT = vGap / 2
			padB = vGap - padT
		default:
			padB = vGap
		}
	}

	getLine := func(b Block, i int) []byte {
		if i < 0 || i >= b.height {
			return nil
		}
		start := b.lineOffsets[i]
		end := b.lineOffsets[i+1]
		if end > start && b.buf[end-1] == '\n' {
			end--
		}
		return b.buf[start:end]
	}

	first := true
	emitNL := func() {
		if first {
			first = false
			return
		}
		out.buf = append(out.buf, '\n')
	}

	fillRow := func() {
		emitNL()
		out.buf = appendSpaces(out.buf, w)
	}

	for i := 0; i < padT; i++ {
		fillRow()
	}

	rows := b.height
	if rows > h {
		rows = h
	}
	for i := 0; i < rows; i++ {
		emitNL()
		line := getLine(b, i)
		out.buf = appendSpaces(out.buf, padL)
		out.buf = append(out.buf, line...)
		// Pad short lines to b.width before the inter-block gap.
		if lw := ansi.StringWidth(string(line)); lw < b.width {
			out.buf = appendSpaces(out.buf, b.width-lw)
		}
		out.buf = appendSpaces(out.buf, padR)
	}

	for i := 0; i < padB; i++ {
		fillRow()
	}

	out.width = w
	out.height = h
	populateLineOffsets(out)
}

func populateLineOffsets(out *Block) {
	out.lineOffsets = out.lineOffsets[:0]
	out.lineOffsets = append(out.lineOffsets, 0)
	for i := range out.buf {
		if out.buf[i] == '\n' {
			out.lineOffsets = append(out.lineOffsets, i+1)
		}
	}
	out.lineOffsets = append(out.lineOffsets, len(out.buf))
}
