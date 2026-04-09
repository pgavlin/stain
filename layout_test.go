package stain

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestJoinHorizontal_Basic(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("AA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("BB")
	out := JoinHorizontal(lipgloss.Top, a, b)
	if out.String() != "AABB" {
		t.Errorf("JoinHorizontal = %q, want %q", out.String(), "AABB")
	}
	if out.Width() != 4 {
		t.Errorf("Width = %d, want 4", out.Width())
	}
	if out.Height() != 1 {
		t.Errorf("Height = %d, want 1", out.Height())
	}
}

func TestJoinHorizontal_DifferentHeights(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("A\nA\nA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("B")
	out := JoinHorizontal(lipgloss.Top, a, b)
	want := "AB\nA \nA "
	if out.String() != want {
		t.Errorf("JoinHorizontal = %q, want %q", out.String(), want)
	}
}

func TestJoinHorizontal_AlignBottom(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("A\nA\nA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("B")
	out := JoinHorizontal(lipgloss.Bottom, a, b)
	want := "A \nA \nAB"
	if out.String() != want {
		t.Errorf("JoinHorizontal bottom = %q, want %q", out.String(), want)
	}
}

func TestJoinVertical_Basic(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("AA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("BB")
	out := JoinVertical(lipgloss.Left, a, b)
	want := "AA\nBB"
	if out.String() != want {
		t.Errorf("JoinVertical = %q, want %q", out.String(), want)
	}
	if out.Width() != 2 {
		t.Errorf("Width = %d, want 2", out.Width())
	}
	if out.Height() != 2 {
		t.Errorf("Height = %d, want 2", out.Height())
	}
}

func TestJoinVertical_DifferentWidths(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("AAAA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("BB")
	out := JoinVertical(lipgloss.Left, a, b)
	want := "AAAA\nBB  "
	if out.String() != want {
		t.Errorf("JoinVertical = %q, want %q", out.String(), want)
	}
}

func TestJoinVertical_AlignRight(t *testing.T) {
	a := Compile(lipgloss.NewStyle(), TrueColor).Render("AAAA")
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("BB")
	out := JoinVertical(lipgloss.Right, a, b)
	want := "AAAA\n  BB"
	if out.String() != want {
		t.Errorf("JoinVertical right = %q, want %q", out.String(), want)
	}
}

func TestPlace_Center(t *testing.T) {
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("hi")
	out := Place(6, 3, lipgloss.Center, lipgloss.Center, b)
	want := "      \n  hi  \n      "
	if out.String() != want {
		t.Errorf("Place = %q, want %q", out.String(), want)
	}
	if out.Width() != 6 || out.Height() != 3 {
		t.Errorf("dims = (%d,%d), want (6,3)", out.Width(), out.Height())
	}
}

func TestPlace_TopLeft(t *testing.T) {
	b := Compile(lipgloss.NewStyle(), TrueColor).Render("hi")
	out := Place(4, 2, lipgloss.Left, lipgloss.Top, b)
	want := "hi  \n    "
	if out.String() != want {
		t.Errorf("Place top-left = %q, want %q", out.String(), want)
	}
}
