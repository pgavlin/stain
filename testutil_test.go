package stain

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/parser"
)

// ansiColor represents a standard ANSI color (0-15) for comparison purposes.
type ansiColor struct {
	index uint8
}

func (c ansiColor) RGBA() (r, g, b, a uint32) {
	return uint32(c.index), 0, 0, 0xffff
}

// indexed256Color represents a 256-color palette index for comparison purposes.
type indexed256Color struct {
	index uint8
}

func (c indexed256Color) RGBA() (r, g, b, a uint32) {
	return uint32(c.index), 1, 0, 0xffff
}

// cell represents a single terminal cell with its grapheme and style attributes.
type cell struct {
	grapheme      string
	width         int
	fg            color.Color // nil = default
	bg            color.Color // nil = default
	bold          bool
	faint         bool
	italic        bool
	underline     bool
	reverse       bool
	strikethrough bool
	blink         bool
	link          string // OSC 8 hyperlink URI, "" if none
}

// cellStyle holds the mutable style state while parsing.
type cellStyle struct {
	fg            color.Color
	bg            color.Color
	bold          bool
	faint         bool
	italic        bool
	underline     bool
	reverse       bool
	strikethrough bool
	blink         bool
	link          string
}

// renderToGrid parses an ANSI-styled string into a grid of cells.
// Each row corresponds to a line (separated by '\n'), and each column
// corresponds to a visible grapheme cluster.
func renderToGrid(s string) [][]cell {
	var grid [][]cell
	var row []cell
	var style cellStyle

	p := ansi.NewParser()
	var state ansi.State
	input := []byte(s)

	for len(input) > 0 {
		seq, width, n, newState := ansi.DecodeSequence(input, state, p)
		state = newState

		switch {
		case width > 0:
			// Printable grapheme
			row = append(row, cell{
				grapheme:      string(seq),
				width:         width,
				fg:            style.fg,
				bg:            style.bg,
				bold:          style.bold,
				faint:         style.faint,
				italic:        style.italic,
				underline:     style.underline,
				reverse:       style.reverse,
				strikethrough: style.strikethrough,
				blink:         style.blink,
				link:          style.link,
			})

		case ansi.HasCsiPrefix(seq) && ansi.Cmd(p.Command()).Final() == 'm':
			// SGR sequence — update style
			params := p.Params()
			applySGR(&style, params)

		case len(seq) > 0 && seq[0] == '\n':
			// Newline — start a new row
			grid = append(grid, row)
			row = nil

		case ansi.HasOscPrefix(seq):
			// OSC sequence — check for hyperlink (OSC 8)
			cmd := p.Command()
			if cmd == 8 {
				data := p.Data()
				// Data format: "8;params;uri" — cmd digits already consumed by parser,
				// but the data buffer contains everything after the OSC prefix.
				// We need to find the URI after the second semicolon.
				uri := extractOSC8URI(data)
				style.link = uri
			}

		default:
			// Skip other control characters and escape sequences
		}

		input = input[n:]
	}

	// Append the last row (there may be content after the last newline, or no newlines at all)
	grid = append(grid, row)

	return grid
}

// extractOSC8URI extracts the URI from OSC 8 data.
// The data buffer format is: "8;params;uri" (the "8;" part may or may not
// be fully present depending on parser state). We look for the pattern
// after the command number.
func extractOSC8URI(data []byte) string {
	// The data contains everything collected: "8;params;uri"
	// Find first semicolon (after the "8")
	idx := bytes.IndexByte(data, ';')
	if idx < 0 {
		return ""
	}
	rest := data[idx+1:]
	// Find second semicolon (after params)
	idx2 := bytes.IndexByte(rest, ';')
	if idx2 < 0 {
		return ""
	}
	return string(rest[idx2+1:])
}

// applySGR updates the cell style based on SGR parameters.
func applySGR(style *cellStyle, params ansi.Params) {
	if len(params) == 0 {
		// CSI m with no params is equivalent to CSI 0 m (reset)
		*style = cellStyle{link: style.link}
		return
	}

	for i := 0; i < len(params); i++ {
		p := int(params[i]) & parser.ParamMask
		if p == parser.MissingParam {
			p = 0 // treat missing as 0 (reset)
		}
		switch {
		case p == 0:
			link := style.link
			*style = cellStyle{link: link}
		case p == 1:
			style.bold = true
		case p == 2:
			style.faint = true
		case p == 3:
			style.italic = true
		case p == 4:
			style.underline = true
		case p == 5:
			style.blink = true
		case p == 7:
			style.reverse = true
		case p == 9:
			style.strikethrough = true
		case p == 22:
			style.bold = false
			style.faint = false
		case p == 23:
			style.italic = false
		case p == 24:
			style.underline = false
		case p == 25:
			style.blink = false
		case p == 27:
			style.reverse = false
		case p == 29:
			style.strikethrough = false
		case p >= 30 && p <= 37:
			style.fg = ansiColor{uint8(p - 30)}
		case p == 38:
			// Extended foreground: 5;N or 2;R;G;B
			if i+1 < len(params) {
				next := int(params[i+1]) & parser.ParamMask
				if next == 5 && i+2 < len(params) {
					idx := int(params[i+2]) & parser.ParamMask
					style.fg = indexed256Color{uint8(idx)}
					i += 2
				} else if next == 2 && i+4 < len(params) {
					r := int(params[i+2]) & parser.ParamMask
					g := int(params[i+3]) & parser.ParamMask
					b := int(params[i+4]) & parser.ParamMask
					style.fg = color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
					i += 4
				}
			}
		case p == 39:
			style.fg = nil
		case p >= 40 && p <= 47:
			style.bg = ansiColor{uint8(p - 40)}
		case p == 48:
			// Extended background: 5;N or 2;R;G;B
			if i+1 < len(params) {
				next := int(params[i+1]) & parser.ParamMask
				if next == 5 && i+2 < len(params) {
					idx := int(params[i+2]) & parser.ParamMask
					style.bg = indexed256Color{uint8(idx)}
					i += 2
				} else if next == 2 && i+4 < len(params) {
					r := int(params[i+2]) & parser.ParamMask
					g := int(params[i+3]) & parser.ParamMask
					b := int(params[i+4]) & parser.ParamMask
					style.bg = color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
					i += 4
				}
			}
		case p == 49:
			style.bg = nil
		case p >= 90 && p <= 97:
			style.fg = ansiColor{uint8(p - 90 + 8)}
		case p >= 100 && p <= 107:
			style.bg = ansiColor{uint8(p - 100 + 8)}
		}
	}
}

// cellsEqual compares two cells for equality.
// We need a custom comparison because color.Color is an interface.
func cellsEqual(a, b cell) bool {
	if a.grapheme != b.grapheme || a.width != b.width {
		return false
	}
	if a.bold != b.bold || a.faint != b.faint || a.italic != b.italic ||
		a.underline != b.underline || a.reverse != b.reverse ||
		a.strikethrough != b.strikethrough || a.blink != b.blink {
		return false
	}
	if a.link != b.link {
		return false
	}
	if !colorsEqual(a.fg, b.fg) || !colorsEqual(a.bg, b.bg) {
		return false
	}
	return true
}

// colorsEqual compares two color.Color values for equality.
func colorsEqual(a, b color.Color) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

// gridsEqual compares two cell grids and reports any differences to the test.
func gridsEqual(t *testing.T, label string, got, want [][]cell) {
	t.Helper()

	// Trim trailing empty rows from both grids for comparison
	got = trimTrailingEmptyRows(got)
	want = trimTrailingEmptyRows(want)

	if len(got) != len(want) {
		t.Errorf("%s: row count mismatch: got %d, want %d", label, len(got), len(want))
		dumpGrids(t, label, got, want)
		return
	}

	mismatch := false
	for row := range got {
		if len(got[row]) != len(want[row]) {
			t.Errorf("%s: row %d width mismatch: got %d cells, want %d cells",
				label, row, len(got[row]), len(want[row]))
			mismatch = true
			continue
		}
		for col := range got[row] {
			g, w := got[row][col], want[row][col]
			if !cellsEqual(g, w) {
				t.Errorf("%s: cell [%d][%d] mismatch:\n  got:  %s\n  want: %s",
					label, row, col, formatCell(g), formatCell(w))
				mismatch = true
			}
		}
	}

	if mismatch {
		dumpGrids(t, label, got, want)
	}
}

// trimTrailingEmptyRows removes trailing rows that contain no cells.
func trimTrailingEmptyRows(grid [][]cell) [][]cell {
	for len(grid) > 0 && len(grid[len(grid)-1]) == 0 {
		grid = grid[:len(grid)-1]
	}
	return grid
}

// formatCell returns a human-readable representation of a cell.
func formatCell(c cell) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("grapheme=%q width=%d", c.grapheme, c.width))
	if c.fg != nil {
		parts = append(parts, fmt.Sprintf("fg=%v", c.fg))
	}
	if c.bg != nil {
		parts = append(parts, fmt.Sprintf("bg=%v", c.bg))
	}
	var attrs []string
	if c.bold {
		attrs = append(attrs, "bold")
	}
	if c.faint {
		attrs = append(attrs, "faint")
	}
	if c.italic {
		attrs = append(attrs, "italic")
	}
	if c.underline {
		attrs = append(attrs, "underline")
	}
	if c.reverse {
		attrs = append(attrs, "reverse")
	}
	if c.strikethrough {
		attrs = append(attrs, "strikethrough")
	}
	if c.blink {
		attrs = append(attrs, "blink")
	}
	if len(attrs) > 0 {
		parts = append(parts, strings.Join(attrs, ","))
	}
	if c.link != "" {
		parts = append(parts, fmt.Sprintf("link=%q", c.link))
	}
	return "{" + strings.Join(parts, " ") + "}"
}

// dumpGrids logs both grids for debugging.
func dumpGrids(t *testing.T, label string, got, want [][]cell) {
	t.Helper()
	t.Logf("%s: got grid (%d rows):", label, len(got))
	for i, row := range got {
		t.Logf("  row %d (%d cells): %s", i, len(row), formatRow(row))
	}
	t.Logf("%s: want grid (%d rows):", label, len(want))
	for i, row := range want {
		t.Logf("  row %d (%d cells): %s", i, len(row), formatRow(row))
	}
}

// formatRow returns a compact representation of a row of cells.
func formatRow(row []cell) string {
	var buf strings.Builder
	for _, c := range row {
		buf.WriteString(c.grapheme)
	}
	return fmt.Sprintf("%q", buf.String())
}

// --- Unit tests for renderToGrid ---

func TestRenderToGrid_Plain(t *testing.T) {
	grid := renderToGrid("hello")
	if len(grid) != 1 {
		t.Fatalf("expected 1 row, got %d", len(grid))
	}
	if len(grid[0]) != 5 {
		t.Fatalf("expected 5 cells, got %d", len(grid[0]))
	}
	for i, ch := range "hello" {
		if grid[0][i].grapheme != string(ch) {
			t.Errorf("cell %d: got %q, want %q", i, grid[0][i].grapheme, string(ch))
		}
		if grid[0][i].width != 1 {
			t.Errorf("cell %d: got width %d, want 1", i, grid[0][i].width)
		}
	}
}

func TestRenderToGrid_Multiline(t *testing.T) {
	grid := renderToGrid("ab\ncd")
	if len(grid) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(grid))
	}
	if len(grid[0]) != 2 || len(grid[1]) != 2 {
		t.Fatalf("expected 2 cells per row, got %d and %d", len(grid[0]), len(grid[1]))
	}
	if grid[0][0].grapheme != "a" || grid[0][1].grapheme != "b" {
		t.Errorf("row 0: got %q %q", grid[0][0].grapheme, grid[0][1].grapheme)
	}
	if grid[1][0].grapheme != "c" || grid[1][1].grapheme != "d" {
		t.Errorf("row 1: got %q %q", grid[1][0].grapheme, grid[1][1].grapheme)
	}
}

func TestRenderToGrid_BoldRed(t *testing.T) {
	// ESC[1;38;2;255;0;0m hi ESC[0m
	s := "\x1b[1;38;2;255;0;0mhi\x1b[0m"
	grid := renderToGrid(s)
	if len(grid) != 1 {
		t.Fatalf("expected 1 row, got %d", len(grid))
	}
	if len(grid[0]) != 2 {
		t.Fatalf("expected 2 cells, got %d", len(grid[0]))
	}
	for _, c := range grid[0] {
		if !c.bold {
			t.Errorf("expected bold, got not bold for %q", c.grapheme)
		}
		wantFg := color.RGBA{R: 255, G: 0, B: 0, A: 255}
		if !colorsEqual(c.fg, wantFg) {
			t.Errorf("expected fg %v, got %v for %q", wantFg, c.fg, c.grapheme)
		}
	}
}

func TestRenderToGrid_SGRReset(t *testing.T) {
	// Bold "A", then reset, then "B"
	s := "\x1b[1mA\x1b[0mB"
	grid := renderToGrid(s)
	if len(grid) != 1 || len(grid[0]) != 2 {
		t.Fatalf("expected 1 row with 2 cells, got %d rows", len(grid))
	}
	if !grid[0][0].bold {
		t.Error("expected cell 0 to be bold")
	}
	if grid[0][1].bold {
		t.Error("expected cell 1 to not be bold")
	}
}

func TestRenderToGrid_Background(t *testing.T) {
	// Set bg to blue (48;2;0;0;255)
	s := "\x1b[48;2;0;0;255mX\x1b[0m"
	grid := renderToGrid(s)
	if len(grid) != 1 || len(grid[0]) != 1 {
		t.Fatalf("unexpected grid shape")
	}
	wantBg := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	if !colorsEqual(grid[0][0].bg, wantBg) {
		t.Errorf("expected bg %v, got %v", wantBg, grid[0][0].bg)
	}
}

func TestRenderToGrid_Hyperlink(t *testing.T) {
	// OSC 8 ; ; https://example.com BEL ... OSC 8 ; ; BEL
	s := "\x1b]8;;https://example.com\x07click\x1b]8;;\x07"
	grid := renderToGrid(s)
	if len(grid) != 1 {
		t.Fatalf("expected 1 row, got %d", len(grid))
	}
	if len(grid[0]) != 5 {
		t.Fatalf("expected 5 cells, got %d", len(grid[0]))
	}
	for i, c := range grid[0] {
		if c.link != "https://example.com" {
			t.Errorf("cell %d: expected link %q, got %q", i, "https://example.com", c.link)
		}
	}
}

func TestRenderToGrid_ANSI16Color(t *testing.T) {
	// ESC[31m (red fg) A ESC[0m
	s := "\x1b[31mA\x1b[0m"
	grid := renderToGrid(s)
	if len(grid) != 1 || len(grid[0]) != 1 {
		t.Fatalf("unexpected grid shape")
	}
	c := grid[0][0]
	ac, ok := c.fg.(ansiColor)
	if !ok {
		t.Fatalf("expected ansiColor, got %T", c.fg)
	}
	if ac.index != 1 { // 31 - 30 = 1
		t.Errorf("expected ansi color index 1, got %d", ac.index)
	}
}

func TestRenderToGrid_256Color(t *testing.T) {
	// ESC[38;5;200m A ESC[0m
	s := "\x1b[38;5;200mA\x1b[0m"
	grid := renderToGrid(s)
	if len(grid) != 1 || len(grid[0]) != 1 {
		t.Fatalf("unexpected grid shape")
	}
	c := grid[0][0]
	ic, ok := c.fg.(indexed256Color)
	if !ok {
		t.Fatalf("expected indexed256Color, got %T", c.fg)
	}
	if ic.index != 200 {
		t.Errorf("expected index 200, got %d", ic.index)
	}
}

func TestRenderToGrid_MultipleAttributes(t *testing.T) {
	// Bold + italic + underline
	s := "\x1b[1;3;4mX\x1b[0m"
	grid := renderToGrid(s)
	if len(grid) != 1 || len(grid[0]) != 1 {
		t.Fatalf("unexpected grid shape")
	}
	c := grid[0][0]
	if !c.bold || !c.italic || !c.underline {
		t.Errorf("expected bold+italic+underline, got bold=%v italic=%v underline=%v",
			c.bold, c.italic, c.underline)
	}
}
