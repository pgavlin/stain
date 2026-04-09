package stain

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// wrap word-wraps content to fit within limit display columns.
//
// It breaks on whitespace boundaries when possible, hard-breaks words
// longer than the limit, preserves existing newlines, and skips ANSI
// escape sequences (which do not count toward display width).
func wrap(content string, limit int) string {
	if limit <= 0 {
		return content
	}

	// Fast path: if no line exceeds the limit, return as-is without
	// allocating a Builder. This is the common case for grid cells with
	// short content.
	if !needsWrap(content, limit) {
		return content
	}

	var out strings.Builder
	out.Grow(len(content))

	// processLine wraps a single logical line (no embedded newlines).
	processLine := func(line string) {
		// Fast path: line fits without wrapping.
		if ansi.StringWidth(line) <= limit {
			out.WriteString(line)
			return
		}

		// We scan the line, collecting words (non-whitespace runs separated by
		// whitespace).  We also need to skip ANSI escape sequences so they are
		// not counted toward display width.

		lineW := 0        // display width of the current output line so far
		firstWord := true // first word emitted on the current output line

		// skipEscape advances i past the escape sequence starting at line[i]
		// (which must be '\x1b') and returns the new i.
		skipEscape := func(i int) int {
			i++ // skip \x1b
			if i < len(line) && line[i] == '[' {
				i++ // skip [
				for i < len(line) && (line[i] < 0x40 || line[i] > 0x7e) {
					i++
				}
				if i < len(line) {
					i++ // consume final byte
				}
			} else if i < len(line) {
				i++ // two-byte escape
			}
			return i
		}

		// visWidth returns the visible display width of a string segment,
		// skipping ANSI escapes.
		visWidth := func(s string) int {
			w := 0
			for j := 0; j < len(s); {
				if s[j] == '\x1b' {
					j = skipEscape(j)
					continue
				}
				r, size := utf8.DecodeRuneInString(s[j:])
				w += ansi.StringWidth(string(r))
				j += size
			}
			return w
		}

		// Tokenize into words. A "word" here is any maximal non-whitespace run
		// (including any ANSI escape sequences adjacent to it).
		// We reconstruct words by scanning byte-by-byte.

		i := 0
		for i < len(line) {
			// Skip leading whitespace on the current scan position.
			for i < len(line) {
				if line[i] == '\x1b' {
					// Escape inside whitespace gap — keep as part of next word.
					break
				}
				r, size := utf8.DecodeRuneInString(line[i:])
				if r != ' ' && r != '\t' {
					break
				}
				i += size
			}
			if i >= len(line) {
				break
			}

			// Collect a word: non-whitespace (and ANSI sequences).
			wordStart := i
			for i < len(line) {
				if line[i] == '\x1b' {
					i = skipEscape(i)
					continue
				}
				r, size := utf8.DecodeRuneInString(line[i:])
				if r == ' ' || r == '\t' {
					break
				}
				i += size
			}
			word := line[wordStart:i]
			ww := visWidth(word)

			// If the word is wider than the limit, hard-break it.
			if ww > limit {
				// Flush current line first if it has content.
				if !firstWord {
					out.WriteByte('\n')
					lineW = 0
					firstWord = true
				}
				// Emit word character by character, breaking at limit.
				j := 0
				curW := 0
				segStart := 0
				for j < len(word) {
					if word[j] == '\x1b' {
						newJ := skipEscape(j)
						j = newJ
						continue
					}
					r, size := utf8.DecodeRuneInString(word[j:])
					rw := ansi.StringWidth(string(r))
					if curW+rw > limit && curW > 0 {
						if !firstWord {
							out.WriteByte('\n')
						}
						out.WriteString(word[segStart:j])
						firstWord = false
						lineW = curW
						out.WriteByte('\n')
						lineW = 0
						firstWord = true
						segStart = j
						curW = 0
					}
					curW += rw
					j += size
				}
				// Emit remaining segment.
				if segStart < len(word) {
					if !firstWord {
						out.WriteByte('\n')
						lineW = 0
					}
					out.WriteString(word[segStart:])
					firstWord = false
					lineW = curW
				}
				continue
			}

			// Normal word: fits within limit.
			if firstWord {
				// First word on the output line.
				out.WriteString(word)
				lineW = ww
				firstWord = false
			} else if lineW+1+ww <= limit {
				// Append to current line with a space separator.
				out.WriteByte(' ')
				out.WriteString(word)
				lineW += 1 + ww
			} else {
				// Start a new output line.
				out.WriteByte('\n')
				out.WriteString(word)
				lineW = ww
				// firstWord stays false — we're on a new line but it's populated
			}
		}
	}

	// Split on existing newlines and process each logical line.
	firstLine := true
	for {
		nl := strings.IndexByte(content, '\n')
		var line string
		if nl < 0 {
			line = content
		} else {
			line = content[:nl]
		}
		if !firstLine {
			out.WriteByte('\n')
		}
		firstLine = false
		processLine(line)
		if nl < 0 {
			break
		}
		content = content[nl+1:]
	}

	return out.String()
}

// needsWrap returns true if any line in content exceeds limit display columns.
func needsWrap(content string, limit int) bool {
	for {
		nl := strings.IndexByte(content, '\n')
		var line string
		if nl < 0 {
			line = content
		} else {
			line = content[:nl]
		}
		if ansi.StringWidth(line) > limit {
			return true
		}
		if nl < 0 {
			return false
		}
		content = content[nl+1:]
	}
}
