package stain

import (
	"bytes"
	"image/color"
	"strings"
	"unicode"
	"unicode/utf8"
	"unsafe"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/pgavlin/stain/internal/encode"
)

// Style is the runtime form of a lipgloss.Style. It is profile-pinned
// and immutable after construction; safe for concurrent use.
//
// Build a Style with Compile. The hot path is Render, which writes
// precomputed bytes into a Block.
type Style struct {
	// ── Text styling ────────────────────────────────────────────────
	textOpen  string // SGR sequence applied around content
	textClose string // SGR reset (or "" if textOpen is empty)

	// Per-rune rendering (for underline/strikethrough space control).
	perRuneText bool   // true → render each rune individually
	spaceOpen   string // SGR sequence for space chars (may be empty)
	spaceClose  string // SGR reset for space styling

	// ── Whitespace styling ─────────────────────────────────────────
	wsOpen  string // SGR sequence for whitespace fill (padding, alignment gaps)
	wsClose string // SGR reset for whitespace fill

	// ── Padding ────────────────────────────────────────────────────
	padTop, padBot          int
	padLeft, padRight       int
	padLeftStr, padRightStr string

	// ── Width / alignment ──────────────────────────────────────────
	width  int
	hAlign lipgloss.Position
	height int
	vAlign lipgloss.Position

	// ── Border ─────────────────────────────────────────────────────
	// styledLeft/Right are pre-SGR-wrapped per-rune cells for the non-blend
	// path. borderLeftRune/RightRune are raw runes for the blend path (which
	// wraps its own per-row gradient SGR). Same split applies to top/bottom
	// edges (borderTopOpen vs edgePattern).
	hasBorder                                                    bool
	borderLeftW                                                  int
	borderRightW                                                 int
	styledLeft                                                   []string // SGR-wrapped (non-blend)
	styledRight                                                  []string // SGR-wrapped (non-blend)
	hasTopBorder, hasRightBorder, hasBottomBorder, hasLeftBorder bool

	borderTopRune         string
	borderBottomRune      string
	borderTopLeftRune     string
	borderTopRightRune    string
	borderBottomLeftRune  string
	borderBottomRightRune string

	// Precomputed rune cycle for the top/bottom edge mid pattern. Used by
	// appendHorizontalEdge to repeat-and-truncate without re-decoding the
	// pattern string on every render.
	borderTopEdgePattern edgePattern
	borderBotEdgePattern edgePattern

	borderTopOpen     string
	borderTopClose    string
	borderBottomOpen  string
	borderBottomClose string

	// Border blend (nil if not set).
	borderBlendFg     []color.Color
	borderBlendOffset int
	borderLeftRune    string  // raw unstyled left border char (blend path)
	borderRightRune   string  // raw unstyled right border char (blend path)
	profile           Profile // needed by blend renderer at runtime

	// ── Margin ─────────────────────────────────────────────────────
	marginTop, marginBot, marginLeft, marginRight int
	marginLeftStr, marginRightStr                 string

	// ── Content normalization ───────────────────────────────────────
	tabWidth int
	wrapAt   int
	// Lipgloss skips CRLF normalization when its style has no properties set.
	crlfNormalize bool

	// ── Hyperlink ──────────────────────────────────────────────────────
	link      string // OSC 8 open sequence (precomputed)
	linkClose string // OSC 8 close sequence

	// ── Output clamping ────────────────────────────────────────────
	maxWidth  int
	maxHeight int
}

// Compile reads properties from s and produces a frozen, profile-pinned
// Style. Compile is one-shot per (style, profile); the returned *Style
// is reusable across many Render calls.
func Compile(s lipgloss.Style, profile Profile) *Style {
	out := &Style{}
	out.profile = profile

	p := encode.Profile(profile)

	// Extract attributes.
	bold := s.GetBold()
	italic := s.GetItalic()
	underline := s.GetUnderline()
	strikethrough := s.GetStrikethrough()
	reverse := s.GetReverse()
	blink := s.GetBlink()
	faint := s.GetFaint()
	fg := colorOrNil(s.GetForeground())
	bg := colorOrNil(s.GetBackground())

	// Match lipgloss's space-styler logic.
	// In lipgloss, useSpaceStyler is true whenever underline or strikethrough is set,
	// regardless of the underlineSpaces/strikethroughSpaces settings. This is because
	// lipgloss uses getAsBool with default=true for those settings when the attribute
	// is active, meaning the useSpaceStyler formula always evaluates to true.
	useSpaceStyler := underline || strikethrough

	// underlineSpaces: lipgloss defaults to true when underline is active and not explicitly set.
	// Since we can't distinguish "not set" from "set to false" via the public API, we use
	// the render-path default: true when the underline attribute is active.
	underlineSpaces := underline
	strikethroughSpaces := strikethrough
	// If explicitly set to false (GetUnderlineSpaces returns false when set), override.
	// But we can't distinguish "not set" from "set to false" - use the safe default.

	// colorWhitespace defaults to true in lipgloss's render path.
	// GetColorWhitespace() uses a different (false) default, so we hardcode true here.
	colorWhitespace := true
	styleWhitespace := reverse

	// Build the text-styling SGR sequence from the lipgloss style.
	// Order matches lipgloss: bold, italic, underline, reverse, blink, faint, fg, bg, underlineStyle, strikethrough.
	var b encode.Builder
	if bold {
		b.Bold()
	}
	if italic {
		b.Italic()
	}
	if underline {
		b.Underline()
	}
	if reverse {
		b.Reverse()
	}
	if blink {
		b.Blink()
	}
	if faint {
		b.Faint()
	}
	b.Foreground(fg, p)
	b.Background(bg, p)
	if underline {
		b.UnderlineStyle(int(s.GetUnderlineStyle()))
	}
	if strikethrough {
		b.Strikethrough()
	}

	out.textOpen = b.String()
	if out.textOpen != "" {
		out.textClose = encode.Reset
	}

	// Per-rune rendering for underline/strikethrough space control.
	out.perRuneText = useSpaceStyler
	if useSpaceStyler {
		// Build space SGR: includes fg (if useSpaceStyler), bg (if useSpaceStyler),
		// underlineSpaces, strikethroughSpaces.
		var sb encode.Builder
		if fg != nil {
			sb.Foreground(fg, p)
		}
		if bg != nil {
			sb.Background(bg, p)
		}
		if underlineSpaces {
			sb.Underline()
		}
		if strikethroughSpaces {
			sb.Strikethrough()
		}
		out.spaceOpen = sb.String()
		if out.spaceOpen != "" {
			out.spaceClose = encode.Reset
		}
	}

	// Build whitespace fill styling (for padding and alignment gaps).
	// Lipgloss applies teWhitespace when colorWhitespace || styleWhitespace.
	if colorWhitespace || styleWhitespace {
		var wb encode.Builder
		if styleWhitespace { // reverse
			wb.Reverse()
		}
		if styleWhitespace && fg != nil {
			wb.Foreground(fg, p)
		}
		if colorWhitespace && bg != nil {
			wb.Background(bg, p)
		}
		out.wsOpen = wb.String()
		if out.wsOpen != "" {
			out.wsClose = encode.Reset
		}
	}

	// Padding.
	out.padTop = s.GetPaddingTop()
	out.padBot = s.GetPaddingBottom()
	out.padLeft = s.GetPaddingLeft()
	out.padRight = s.GetPaddingRight()
	if out.padLeft > 0 {
		raw := strings.Repeat(" ", out.padLeft)
		if out.wsOpen != "" {
			out.padLeftStr = out.wsOpen + raw + out.wsClose
		} else {
			out.padLeftStr = raw
		}
	}
	if out.padRight > 0 {
		raw := strings.Repeat(" ", out.padRight)
		if out.wsOpen != "" {
			out.padRightStr = out.wsOpen + raw + out.wsClose
		} else {
			out.padRightStr = raw
		}
	}

	// Width and horizontal alignment.
	out.width = s.GetWidth()
	out.hAlign = s.GetAlignHorizontal()
	out.height = s.GetHeight()
	out.vAlign = s.GetAlignVertical()

	tw := s.GetTabWidth()
	tabExplicit := tw != 0
	if tw == 0 {
		tw = 4 // lipgloss default
	}
	out.tabWidth = tw

	out.maxWidth = s.GetMaxWidth()
	out.maxHeight = s.GetMaxHeight()

	// Border.
	border := s.GetBorderStyle()
	out.hasTopBorder = s.GetBorderTop()
	out.hasRightBorder = s.GetBorderRight()
	out.hasBottomBorder = s.GetBorderBottom()
	out.hasLeftBorder = s.GetBorderLeft()
	hasAnySide := out.hasTopBorder || out.hasRightBorder || out.hasBottomBorder || out.hasLeftBorder
	noBorderSet := border.Top == "" && border.Bottom == "" &&
		border.Left == "" && border.Right == "" &&
		border.TopLeft == "" && border.TopRight == "" &&
		border.BottomLeft == "" && border.BottomRight == ""
	out.hasBorder = hasAnySide && !noBorderSet

	if out.hasBorder {
		buildSide := func(side string) []string {
			if side == "" {
				return nil
			}
			runes := []rune(side)
			out := make([]string, len(runes))
			for i, r := range runes {
				out[i] = string(r)
			}
			return out
		}

		if out.hasLeftBorder {
			left := border.Left
			if left == "" {
				left = " "
			}
			out.styledLeft = buildSide(left)
			out.borderLeftW = ansi.StringWidth(left)
			out.borderLeftRune = left
		}
		if out.hasRightBorder {
			right := border.Right
			if right == "" {
				right = " "
			}
			out.styledRight = buildSide(right)
			out.borderRightW = ansi.StringWidth(right)
			out.borderRightRune = right
		}

		out.borderTopRune = border.Top
		out.borderBottomRune = border.Bottom
		out.borderTopLeftRune = border.TopLeft
		out.borderTopRightRune = border.TopRight
		out.borderBottomLeftRune = border.BottomLeft
		out.borderBottomRightRune = border.BottomRight

		out.borderTopEdgePattern = makeEdgePattern(border.Top)
		out.borderBotEdgePattern = makeEdgePattern(border.Bottom)

		// Helper that wraps each rune in (fg, bg) SGR for the per-side border.
		wrapBorderColor := func(runes []string, fg, bg color.Color) []string {
			var bb encode.Builder
			bb.Foreground(colorOrNil(fg), p)
			bb.Background(colorOrNil(bg), p)
			openSGR := bb.String()
			if openSGR == "" {
				return runes
			}
			wrapped := make([]string, len(runes))
			for i, r := range runes {
				wrapped[i] = openSGR + r + encode.Reset
			}
			return wrapped
		}

		topFg := s.GetBorderTopForeground()
		rightFg := s.GetBorderRightForeground()
		botFg := s.GetBorderBottomForeground()
		leftFg := s.GetBorderLeftForeground()
		topBg := s.GetBorderTopBackground()
		rightBg := s.GetBorderRightBackground()
		botBg := s.GetBorderBottomBackground()
		leftBg := s.GetBorderLeftBackground()

		if out.hasLeftBorder {
			out.styledLeft = wrapBorderColor(out.styledLeft, leftFg, leftBg)
		}
		if out.hasRightBorder {
			out.styledRight = wrapBorderColor(out.styledRight, rightFg, rightBg)
		}

		// Build the top/bottom edge SGR open/close strings.
		var topB encode.Builder
		topB.Foreground(colorOrNil(topFg), p)
		topB.Background(colorOrNil(topBg), p)
		out.borderTopOpen = topB.String()
		if out.borderTopOpen != "" {
			out.borderTopClose = encode.Reset
		}

		var botB encode.Builder
		botB.Foreground(colorOrNil(botFg), p)
		botB.Background(colorOrNil(botBg), p)
		out.borderBottomOpen = botB.String()
		if out.borderBottomOpen != "" {
			out.borderBottomClose = encode.Reset
		}

		blend := s.GetBorderForegroundBlend()
		if len(blend) > 0 {
			// Defensive copy -- lipgloss returns an aliased slice.
			out.borderBlendFg = append(out.borderBlendFg[:0], blend...)
			out.borderBlendOffset = s.GetBorderForegroundBlendOffset()
		}
	}

	out.marginTop = s.GetMarginTop()
	out.marginRight = s.GetMarginRight()
	out.marginBot = s.GetMarginBottom()
	out.marginLeft = s.GetMarginLeft()
	if out.marginLeft > 0 {
		out.marginLeftStr = strings.Repeat(" ", out.marginLeft)
	}
	if out.marginRight > 0 {
		out.marginRightStr = strings.Repeat(" ", out.marginRight)
	}

	if out.width > 0 {
		w := out.width - out.padLeft - out.padRight
		if out.hasBorder {
			if out.hasLeftBorder {
				w -= out.borderLeftW
			}
			if out.hasRightBorder {
				w -= out.borderRightW
			}
		}
		if w > 0 {
			out.wrapAt = w
		}
	}

	link, linkParams := s.GetHyperlink()
	if link != "" {
		// BEL terminator matches lipgloss. Don't change to ST (\x1b\\)
		// without updating the equivalence tests.
		out.link = "\x1b]8;" + linkParams + ";" + link + "\a"
		out.linkClose = "\x1b]8;;\a"
	}

	// CRLF normalization in RenderTo only fires when the underlying lipgloss
	// style had at least one property set. Lipgloss's Render early-returns
	// for the all-zero case without normalizing, so we match by gating on
	// the same condition here.
	out.crlfNormalize = out.textOpen != "" ||
		out.padTop > 0 || out.padBot > 0 || out.padLeft > 0 || out.padRight > 0 ||
		out.width > 0 || out.height > 0 || out.hasBorder ||
		out.marginTop > 0 || out.marginBot > 0 || out.marginLeft > 0 || out.marginRight > 0 ||
		tabExplicit || out.maxWidth > 0 || out.maxHeight > 0 ||
		out.link != "" || out.wrapAt > 0

	return out
}

// Render encodes content using s and returns a Block describing the
// result. content may contain ANSI escape sequences; their display
// width is computed via ansi.StringWidth.
func (s *Style) Render(content string) Block {
	var b Block
	s.RenderTo(&b, content)
	return b
}

// renderCtx holds mutable state during a single Render pass.
// Allocated on the stack in RenderTo — never escapes.
type renderCtx struct {
	out      *Block
	s        *Style
	blend    *blendGradients // nil unless border blend is active
	first    bool
	leftIdx  int
	rightIdx int
	innerIdx int
	innerW   int
	fullW    int
}

// blanks is a precomputed run of space bytes used by appendSpaces. 256
// covers the vast majority of single-row fills in one append.
var blanks = func() []byte {
	b := make([]byte, 256)
	for i := range b {
		b[i] = ' '
	}
	return b
}()

// appendSpaces appends n space bytes to dst, returning the extended slice.
// Uses a single bulk append from a precomputed blank slice when possible,
// falling back to a loop for n > len(blanks).
func appendSpaces(dst []byte, n int) []byte {
	for n > len(blanks) {
		dst = append(dst, blanks...)
		n -= len(blanks)
	}
	if n > 0 {
		dst = append(dst, blanks[:n]...)
	}
	return dst
}

func (rc *renderCtx) writeFill(n int) {
	if n <= 0 {
		return
	}
	rc.out.buf = append(rc.out.buf, rc.s.wsOpen...)
	rc.out.buf = appendSpaces(rc.out.buf, n)
	rc.out.buf = append(rc.out.buf, rc.s.wsClose...)
}

func (rc *renderCtx) emitNL() {
	if rc.first {
		rc.first = false
		// Record offset 0 for the first line so consumers can rely on
		// lineOffsets[0] == 0 without a separate setup step.
		rc.out.lineOffsets = append(rc.out.lineOffsets, 0)
		return
	}
	rc.out.buf = append(rc.out.buf, '\n')
	rc.out.lineOffsets = append(rc.out.lineOffsets, len(rc.out.buf))
}

func (rc *renderCtx) writeMarginL() {
	rc.out.buf = append(rc.out.buf, rc.s.marginLeftStr...)
}

func (rc *renderCtx) writeMarginR() {
	rc.out.buf = append(rc.out.buf, rc.s.marginRightStr...)
}

func (rc *renderCtx) writeMarginLine() {
	rc.out.buf = appendSpaces(rc.out.buf, rc.fullW)
}

func (rc *renderCtx) writeLeftBorder() {
	if !rc.s.hasBorder || !rc.s.hasLeftBorder {
		return
	}
	if len(rc.s.borderBlendFg) > 0 {
		rc.s.writeBlendBorder(rc.out, rc.s.borderLeftRune, rc.blend.left[rc.innerIdx])
	} else {
		rc.out.buf = append(rc.out.buf, rc.s.styledLeft[rc.leftIdx]...)
		rc.leftIdx = (rc.leftIdx + 1) % len(rc.s.styledLeft)
	}
}

func (rc *renderCtx) writeRightBorder() {
	if !rc.s.hasBorder || !rc.s.hasRightBorder {
		return
	}
	if len(rc.s.borderBlendFg) > 0 {
		rc.s.writeBlendBorder(rc.out, rc.s.borderRightRune, rc.blend.right[rc.innerIdx])
	} else {
		rc.out.buf = append(rc.out.buf, rc.s.styledRight[rc.rightIdx]...)
		rc.rightIdx = (rc.rightIdx + 1) % len(rc.s.styledRight)
	}
}

func (rc *renderCtx) writeTopEdge() {
	if !rc.s.hasBorder || !rc.s.hasTopBorder {
		return
	}
	rc.emitNL()
	rc.writeMarginL()
	if len(rc.s.borderBlendFg) > 0 {
		rc.s.writeBlendHorizontalEdge(rc.out, rc.s.borderTopLeftRune, rc.s.borderTopEdgePattern, rc.s.borderTopRightRune, rc.innerW, rc.s.hasLeftBorder, rc.s.hasRightBorder, rc.blend.top)
	} else {
		rc.out.buf = append(rc.out.buf, rc.s.borderTopOpen...)
		rc.out.buf = appendHorizontalEdge(rc.out.buf, rc.s.borderTopLeftRune, rc.s.borderTopEdgePattern, rc.s.borderTopRightRune, rc.innerW, rc.s.hasLeftBorder, rc.s.hasRightBorder)
		rc.out.buf = append(rc.out.buf, rc.s.borderTopClose...)
	}
	rc.writeMarginR()
}

func (rc *renderCtx) writeBottomEdge() {
	if !rc.s.hasBorder || !rc.s.hasBottomBorder {
		return
	}
	rc.emitNL()
	rc.writeMarginL()
	if len(rc.s.borderBlendFg) > 0 {
		rc.s.writeBlendHorizontalEdge(rc.out, rc.s.borderBottomLeftRune, rc.s.borderBotEdgePattern, rc.s.borderBottomRightRune, rc.innerW, rc.s.hasLeftBorder, rc.s.hasRightBorder, rc.blend.bottom)
	} else {
		rc.out.buf = append(rc.out.buf, rc.s.borderBottomOpen...)
		rc.out.buf = appendHorizontalEdge(rc.out.buf, rc.s.borderBottomLeftRune, rc.s.borderBotEdgePattern, rc.s.borderBottomRightRune, rc.innerW, rc.s.hasLeftBorder, rc.s.hasRightBorder)
		rc.out.buf = append(rc.out.buf, rc.s.borderBottomClose...)
	}
	rc.writeMarginR()
}

func (rc *renderCtx) emitFillRow() {
	rc.emitNL()
	rc.writeMarginL()
	rc.writeLeftBorder()
	rc.writeFill(rc.innerW)
	rc.writeRightBorder()
	rc.writeMarginR()
	rc.innerIdx++
}

// frameGeometry holds the computed dimensions for a single render pass.
// Filled in by computeFrameGeometry; consumed by the rest of the RenderTo
// / RenderBlockTo emission pipeline.
type frameGeometry struct {
	innerW      int // inner width (content + padding, no border/margin)
	totalW      int // innerW + border widths
	fullW       int // totalW + margins (final out.width)
	innerHeight int // padTop + content lines + padBot + vTop + vBot
	height      int // innerHeight + borders + margins (final out.height)
	vTop        int // vertical alignment fill rows above content+padding
	vBot        int // vertical alignment fill rows below content+padding
}

// computeFrameGeometry derives all the dimension values for a render pass
// from the style's compile-time fields plus the content's measured size.
// lineCount is the number of content lines; maxW is their max display width.
func computeFrameGeometry(s *Style, lineCount, maxW int) frameGeometry {
	var g frameGeometry

	effectiveW := s.width
	if effectiveW > 0 && s.hasBorder {
		if s.hasLeftBorder {
			effectiveW -= s.borderLeftW
		}
		if s.hasRightBorder {
			effectiveW -= s.borderRightW
		}
		if effectiveW < 0 {
			effectiveW = 0
		}
	}
	contentInnerW := s.padLeft + maxW + s.padRight
	g.innerW = contentInnerW
	if effectiveW > 0 && effectiveW > g.innerW {
		g.innerW = effectiveW
	}

	g.totalW = g.innerW
	if s.hasBorder {
		if s.hasLeftBorder {
			g.totalW += s.borderLeftW
		}
		if s.hasRightBorder {
			g.totalW += s.borderRightW
		}
	}
	g.fullW = s.marginLeft + g.totalW + s.marginRight

	effectiveH := s.height
	if effectiveH > 0 && s.hasBorder {
		if s.hasTopBorder {
			effectiveH--
		}
		if s.hasBottomBorder {
			effectiveH--
		}
		if effectiveH < 0 {
			effectiveH = 0
		}
	}

	g.innerHeight = s.padTop + lineCount + s.padBot
	if effectiveH > 0 && effectiveH > g.innerHeight {
		gap := effectiveH - g.innerHeight
		switch s.vAlign {
		case lipgloss.Bottom:
			g.vTop = gap
		case lipgloss.Center:
			g.vTop = gap / 2
			g.vBot = gap - g.vTop
		default: // Top
			g.vBot = gap
		}
		g.innerHeight = effectiveH
	}

	g.height = g.innerHeight
	if s.hasBorder && s.hasTopBorder {
		g.height++
	}
	if s.hasBorder && s.hasBottomBorder {
		g.height++
	}
	g.height += s.marginTop + s.marginBot

	return g
}

// presizeFrameBuffer estimates the final output size and grows out.buf and
// out.lineOffsets if the current cap can't accommodate it. Overestimates
// are harmless; underestimates only cost the first render's growth allocs.
func presizeFrameBuffer(out *Block, s *Style, geom frameGeometry, contentBytes int) {
	borderSideBytes := 0
	if s.hasBorder && s.hasLeftBorder && len(s.styledLeft) > 0 {
		borderSideBytes += len(s.styledLeft[0])
	}
	if s.hasBorder && s.hasRightBorder && len(s.styledRight) > 0 {
		borderSideBytes += len(s.styledRight[0])
	}
	perLine := len(s.marginLeftStr) + borderSideBytes + geom.innerW +
		len(s.wsOpen) + len(s.wsClose) +
		len(s.textOpen) + len(s.textClose) +
		len(s.padLeftStr) + len(s.padRightStr) +
		len(s.marginRightStr) + 1
	estimate := geom.height*perLine + contentBytes
	if s.hasBorder && s.hasTopBorder {
		estimate += geom.totalW * 4 // UTF-8 border runes
	}
	if s.hasBorder && s.hasBottomBorder {
		estimate += geom.totalW * 4
	}
	if estimate > cap(out.buf) {
		out.buf = make([]byte, 0, estimate)
	}
	if cap(out.lineOffsets) < geom.height+1 {
		out.lineOffsets = make([]int, 0, geom.height+1)
	}
}

// emitFrameTop emits top margin, top border edge, vTop fill, then top
// padding. vTop sits between border and padding so that padding+content
// is treated as a unit for vertical alignment.
func (rc *renderCtx) emitFrameTop(geom frameGeometry) {
	s := rc.s
	for i := 0; i < s.marginTop; i++ {
		rc.emitNL()
		rc.writeMarginLine()
	}
	rc.writeTopEdge()
	for i := 0; i < geom.vTop; i++ {
		rc.emitFillRow()
	}
	for i := 0; i < s.padTop; i++ {
		rc.emitFillRow()
	}
}

// emitFrameBottom is the mirror of emitFrameTop: bottom padding, vBot fill,
// bottom border edge, bottom margin.
func (rc *renderCtx) emitFrameBottom(geom frameGeometry) {
	s := rc.s
	for i := 0; i < s.padBot; i++ {
		rc.emitFillRow()
	}
	for i := 0; i < geom.vBot; i++ {
		rc.emitFillRow()
	}
	rc.writeBottomEdge()
	for i := 0; i < s.marginBot; i++ {
		rc.emitNL()
		rc.writeMarginLine()
	}
}

// finalizeFrame sets output dimensions, applies maxWidth/maxHeight clamp,
// and appends the trailing lineOffsets sentinel.
func finalizeFrame(out *Block, s *Style, geom frameGeometry) {
	out.width = geom.fullW
	out.height = geom.height
	if s.maxWidth > 0 || s.maxHeight > 0 {
		clampOutput(out, s.maxWidth, s.maxHeight)
	}
	out.lineOffsets = append(out.lineOffsets, len(out.buf)) // sentinel
}

// RenderTo writes the rendered output into out, resetting it first.
// Reuses out's underlying buffer when possible — use this in hot loops
// to avoid allocation.
func (s *Style) RenderTo(out *Block, content string) {
	out.Reset()

	// Normalize tabs (always) and CRLF (only when the style has properties).
	// Lipgloss early-returns without CRLF normalization when props == 0.
	if strings.Contains(content, "\t") {
		content, out.normScratch = normalizeContent(out.normScratch, content, s.tabWidth)
	} else if s.crlfNormalize && strings.Contains(content, "\r") {
		content, out.normScratch = normalizeContent(out.normScratch, content, s.tabWidth)
	}

	if s.wrapAt > 0 {
		content = wrap(content, s.wrapAt)
	}

	// Walk content once: split into lines and measure each.
	// Reuse out.lineCache to avoid a per-call heap allocation.
	out.lineCache = out.lineCache[:0]
	maxW := 0
	contentBytes := 0
	for {
		nl := strings.IndexByte(content, '\n')
		var line string
		if nl < 0 {
			line = content
		} else {
			line = content[:nl]
		}
		w := lineDisplayWidth(line)
		if w > maxW {
			maxW = w
		}
		out.lineCache = append(out.lineCache, lineInfo{text: line, width: w})
		contentBytes += len(line)
		if nl < 0 {
			break
		}
		content = content[nl+1:]
	}
	lines := out.lineCache

	geom := computeFrameGeometry(s, len(lines), maxW)

	// Compute blend gradients if needed (depends on content dimensions).
	var blend *blendGradients
	if s.hasBorder && len(s.borderBlendFg) > 0 {
		s.computeBlendGradients(&out.blendScratch, geom.totalW, geom.innerHeight)
		blend = &out.blendScratch
	}

	presizeFrameBuffer(out, s, geom, contentBytes)

	rc := renderCtx{
		out:    out,
		s:      s,
		blend:  blend,
		first:  true,
		innerW: geom.innerW,
		fullW:  geom.fullW,
	}

	rc.emitFrameTop(geom)

	hasFill := s.width > 0 || s.padLeft > 0 || s.padRight > 0
	// Hyperlink placement matches lipgloss: open before the first content
	// line's text, close after the last. The no-link branch elides the
	// per-iteration link checks entirely.
	if s.link == "" {
		for _, line := range lines {
			rc.emitNL()
			rc.writeMarginL()
			rc.writeLeftBorder()
			var alignL, alignR int
			if hasFill {
				fill := geom.innerW - s.padLeft - line.width - s.padRight
				if fill < 0 {
					fill = 0
				}
				switch s.hAlign {
				case lipgloss.Right:
					alignL = fill
				case lipgloss.Center:
					alignL = fill / 2
					alignR = fill - alignL
				default:
					alignR = fill
				}
			}
			rc.writeFill(alignL)
			out.buf = append(out.buf, s.padLeftStr...)
			if s.perRuneText {
				for _, r := range line.text {
					if unicode.IsSpace(r) {
						if s.spaceOpen != "" {
							out.buf = append(out.buf, s.spaceOpen...)
							out.buf = appendRune(out.buf, r)
							out.buf = append(out.buf, s.spaceClose...)
						} else {
							out.buf = appendRune(out.buf, r)
						}
					} else {
						if s.textOpen != "" {
							out.buf = append(out.buf, s.textOpen...)
							out.buf = appendRune(out.buf, r)
							out.buf = append(out.buf, s.textClose...)
						} else {
							out.buf = appendRune(out.buf, r)
						}
					}
				}
			} else {
				out.buf = append(out.buf, s.textOpen...)
				out.buf = append(out.buf, line.text...)
				out.buf = append(out.buf, s.textClose...)
			}
			out.buf = append(out.buf, s.padRightStr...)
			rc.writeFill(alignR)
			rc.writeRightBorder()
			rc.writeMarginR()
			rc.innerIdx++
		}
	} else {
		linkOpened := false
		lastLineIdx := len(lines) - 1
		for i, line := range lines {
			rc.emitNL()
			rc.writeMarginL()
			rc.writeLeftBorder()
			var alignL, alignR int
			if hasFill {
				fill := geom.innerW - s.padLeft - line.width - s.padRight
				if fill < 0 {
					fill = 0
				}
				switch s.hAlign {
				case lipgloss.Right:
					alignL = fill
				case lipgloss.Center:
					alignL = fill / 2
					alignR = fill - alignL
				default:
					alignR = fill
				}
			}
			rc.writeFill(alignL)
			out.buf = append(out.buf, s.padLeftStr...)
			if !linkOpened {
				out.buf = append(out.buf, s.link...)
				linkOpened = true
			}
			if s.perRuneText {
				for _, r := range line.text {
					if unicode.IsSpace(r) {
						if s.spaceOpen != "" {
							out.buf = append(out.buf, s.spaceOpen...)
							out.buf = appendRune(out.buf, r)
							out.buf = append(out.buf, s.spaceClose...)
						} else {
							out.buf = appendRune(out.buf, r)
						}
					} else {
						if s.textOpen != "" {
							out.buf = append(out.buf, s.textOpen...)
							out.buf = appendRune(out.buf, r)
							out.buf = append(out.buf, s.textClose...)
						} else {
							out.buf = appendRune(out.buf, r)
						}
					}
				}
			} else {
				out.buf = append(out.buf, s.textOpen...)
				out.buf = append(out.buf, line.text...)
				out.buf = append(out.buf, s.textClose...)
			}
			if i == lastLineIdx {
				out.buf = append(out.buf, s.linkClose...)
			}
			out.buf = append(out.buf, s.padRightStr...)
			rc.writeFill(alignR)
			rc.writeRightBorder()
			rc.writeMarginR()
			rc.innerIdx++
		}
	}

	rc.emitFrameBottom(geom)
	finalizeFrame(out, s, geom)
}

// RenderBlock wraps a pre-measured Block inside the frame described by s
// and returns the resulting Block. The input Block must have lineOffsets
// populated (i.e. it must have been produced by Render or RenderTo).
func (s *Style) RenderBlock(b Block) Block {
	var out Block
	s.RenderBlockTo(&out, b)
	return out
}

// RenderBlockTo writes the frame-wrapped output into out, resetting it first.
// It skips text normalization, word-wrap, and per-line measurement — the input
// Block's dimensions are taken as ground truth.
func (s *Style) RenderBlockTo(out *Block, b Block) {
	out.Reset()

	geom := computeFrameGeometry(s, b.height, b.width)

	// Compute blend gradients if needed.
	var blend *blendGradients
	if s.hasBorder && len(s.borderBlendFg) > 0 {
		s.computeBlendGradients(&out.blendScratch, geom.totalW, geom.innerHeight)
		blend = &out.blendScratch
	}

	presizeFrameBuffer(out, s, geom, len(b.buf))

	rc := renderCtx{
		out:    out,
		s:      s,
		blend:  blend,
		first:  true,
		innerW: geom.innerW,
		fullW:  geom.fullW,
	}

	rc.emitFrameTop(geom)

	// Content rows — emit verbatim from input Block.
	for i := 0; i < b.height; i++ {
		rc.emitNL()
		rc.writeMarginL()
		rc.writeLeftBorder()

		fill := geom.innerW - s.padLeft - b.width - s.padRight
		if fill < 0 {
			fill = 0
		}
		var alignL, alignR int
		switch s.hAlign {
		case lipgloss.Right:
			alignL = fill
		case lipgloss.Center:
			alignL = fill / 2
			alignR = fill - alignL
		default:
			alignR = fill
		}
		rc.writeFill(alignL)
		out.buf = append(out.buf, s.padLeftStr...)

		// Emit input line verbatim.
		start := b.lineOffsets[i]
		end := b.lineOffsets[i+1]
		if end > start && b.buf[end-1] == '\n' {
			end--
		}
		out.buf = append(out.buf, b.buf[start:end]...)

		out.buf = append(out.buf, s.padRightStr...)
		rc.writeFill(alignR)
		rc.writeRightBorder()
		rc.writeMarginR()
		rc.innerIdx++
	}

	rc.emitFrameBottom(geom)
	finalizeFrame(out, s, geom)
}

// String renders content and returns the resulting bytes as a string.
// Equivalent to s.Render(content).String() but allocates only one Block.
func (s *Style) String(content string) string {
	var b Block
	s.RenderTo(&b, content)
	return string(b.buf)
}

// clampOutput truncates out to at most maxW columns wide and maxH lines tall.
// Pass 0 for either dimension to skip that clamp.
func clampOutput(out *Block, maxW, maxH int) {
	// Fast path: output already fits. Common for grid cells where Width
	// constrains the content and MaxWidth matches.
	widthOK := maxW <= 0 || out.width <= maxW
	heightOK := maxH <= 0 || out.height <= maxH
	if widthOK && heightOK {
		return
	}

	// Fast path: height-only clamp. No string conversion, no ansi.Truncate.
	// Just find the maxH-th newline and slice.
	if maxW <= 0 && maxH > 0 {
		count := 0
		for i, c := range out.buf {
			if c == '\n' {
				count++
				if count >= maxH {
					out.buf = out.buf[:i]
					out.height = maxH
					return
				}
			}
		}
		// Fewer than maxH lines — nothing to do.
		return
	}

	// Slow path: width clamp. Walk lines in place; only lines that exceed
	// maxW pay a string allocation for ansi.Truncate.
	writeIdx := 0
	count := 0
	lineStart := 0
	for {
		var lineEnd int
		if rel := bytes.IndexByte(out.buf[lineStart:], '\n'); rel < 0 {
			lineEnd = len(out.buf)
		} else {
			lineEnd = lineStart + rel
		}
		if maxH > 0 && count >= maxH {
			break
		}

		if count > 0 {
			out.buf[writeIdx] = '\n'
			writeIdx++
		}

		lineBytes := out.buf[lineStart:lineEnd]
		if lineDisplayWidthBytes(lineBytes) <= maxW {
			writeIdx += copy(out.buf[writeIdx:], lineBytes)
		} else {
			truncated := ansi.Truncate(string(lineBytes), maxW, "")
			writeIdx += copy(out.buf[writeIdx:], truncated)
		}
		count++

		if lineEnd == len(out.buf) {
			break
		}
		lineStart = lineEnd + 1
	}
	out.buf = out.buf[:writeIdx]
	out.height = count
	if out.width > maxW {
		out.width = maxW
	}
}

// normalizeContent expands tabs to tabWidth spaces and strips \r from \r\n
// sequences. Writes into scratch; returns a string aliasing it (caller must
// not mutate scratch while the string is alive). tabWidth -1 leaves tabs intact.
func normalizeContent(scratch []byte, content string, tabWidth int) (string, []byte) {
	if tabWidth == -1 && !strings.Contains(content, "\r") {
		return content, scratch
	}
	scratch = scratch[:0]
	if cap(scratch) < len(content) {
		scratch = make([]byte, 0, len(content))
	}
	for i := 0; i < len(content); i++ {
		c := content[i]
		switch c {
		case '\r':
			if i+1 < len(content) && content[i+1] == '\n' {
				scratch = append(scratch, '\n')
				i++
			} else {
				scratch = append(scratch, '\r')
			}
		case '\t':
			if tabWidth == -1 {
				scratch = append(scratch, '\t')
			} else if tabWidth > 0 {
				for j := 0; j < tabWidth; j++ {
					scratch = append(scratch, ' ')
				}
			}
		default:
			scratch = append(scratch, c)
		}
	}
	// Zero-copy []byte → string. Safe as long as the caller doesn't mutate
	// scratch while the returned string is alive.
	if len(scratch) == 0 {
		return "", scratch
	}
	return unsafe.String(&scratch[0], len(scratch)), scratch
}

// colorOrNil returns nil if c is lipgloss.NoColor (the "no color" sentinel),
// otherwise returns c unchanged. This lets encode.Foreground/Background treat
// an unset lipgloss color as absent.
func colorOrNil(c color.Color) color.Color {
	if _, ok := c.(lipgloss.NoColor); ok {
		return nil
	}
	return c
}

// lineDisplayWidth returns the display column width of s. Returns len(s)
// for pure ASCII with no escapes; falls back to ansi.StringWidth otherwise.
func lineDisplayWidth(s string) int {
	for j := 0; j < len(s); j++ {
		c := s[j]
		if c >= 0x80 || c == 0x1b {
			return ansi.StringWidth(s)
		}
	}
	return len(s)
}

// lineDisplayWidthBytes is the []byte equivalent of lineDisplayWidth.
// The ASCII fast path avoids a string allocation; only non-ASCII or
// embedded-escape content falls through to ansi.StringWidth.
func lineDisplayWidthBytes(b []byte) int {
	for j := 0; j < len(b); j++ {
		c := b[j]
		if c >= 0x80 || c == 0x1b {
			return ansi.StringWidth(string(b))
		}
	}
	return len(b)
}

// appendRune appends the UTF-8 encoding of r to dst.
func appendRune(dst []byte, r rune) []byte {
	if r < 0x80 {
		return append(dst, byte(r))
	}
	var buf [utf8.UTFMax]byte
	n := utf8.EncodeRune(buf[:], r)
	return append(dst, buf[:n]...)
}
