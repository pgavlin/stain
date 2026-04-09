package stain

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestJoinStringHorizontal_Basic(t *testing.T) {
	out := JoinStringHorizontal(lipgloss.Top, "AA", "BB")
	if out.String() != "AABB" {
		t.Errorf("JoinStringHorizontal = %q, want %q", out.String(), "AABB")
	}
}

func TestJoinStringVertical_Basic(t *testing.T) {
	out := JoinStringVertical(lipgloss.Left, "AA", "BBBB")
	want := "AA  \nBBBB"
	if out.String() != want {
		t.Errorf("JoinStringVertical = %q, want %q", out.String(), want)
	}
}

// TestStringToBlock_Edges locks in stringToBlock's contract for edge inputs.
// In particular: trailing newlines, leading newlines, "newline only", and
// the empty string. The lineOffsets layout must be consumable by the same
// getLine helper that JoinHorizontal / JoinVertical / Place use.
func TestStringToBlock_Edges(t *testing.T) {
	// getLineFromBlock mirrors the closure used inside JoinHorizontalTo/etc.
	getLine := func(b Block, i int) string {
		if i < 0 || i >= b.height {
			return "<oob>"
		}
		start := b.lineOffsets[i]
		end := b.lineOffsets[i+1]
		if end > start && b.buf[end-1] == '\n' {
			end--
		}
		return string(b.buf[start:end])
	}

	cases := []struct {
		name      string
		input     string
		wantW     int
		wantH     int
		wantLines []string // expected line-by-line content via getLine
	}{
		{"empty", "", 0, 0, nil},
		{"single", "a", 1, 1, []string{"a"}},
		{"two-lines", "a\nb", 1, 2, []string{"a", "b"}},
		{"trailing-newline", "a\n", 1, 2, []string{"a", ""}},
		{"leading-newline", "\nb", 1, 2, []string{"", "b"}},
		{"only-newline", "\n", 0, 2, []string{"", ""}},
		{"two-newlines", "\n\n", 0, 3, []string{"", "", ""}},
		{"wider-second", "a\nbcd", 3, 2, []string{"a", "bcd"}},
		{"wider-first", "abcd\ne", 4, 2, []string{"abcd", "e"}},
		{"trailing-then-empty", "ab\n\n", 2, 3, []string{"ab", "", ""}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := stringToBlock(tc.input)
			if b.Width() != tc.wantW {
				t.Errorf("Width = %d, want %d", b.Width(), tc.wantW)
			}
			if b.Height() != tc.wantH {
				t.Errorf("Height = %d, want %d", b.Height(), tc.wantH)
			}
			for i, want := range tc.wantLines {
				got := getLine(b, i)
				if got != want {
					t.Errorf("line %d = %q, want %q", i, got, want)
				}
			}
			// Out-of-range read must not panic — same contract as the
			// real getLine consumers rely on.
			if oob := getLine(b, b.Height()); oob != "<oob>" {
				t.Errorf("getLine(height) should be OOB, got %q", oob)
			}
		})
	}
}
