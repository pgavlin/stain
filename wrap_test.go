package stain

import "testing"

func TestWrap_NoWrapNeeded(t *testing.T) {
	got := wrap("hello", 10)
	if got != "hello" {
		t.Errorf("wrap(%q, 10) = %q, want %q", "hello", got, "hello")
	}
}

func TestWrap_WordBoundary(t *testing.T) {
	got := wrap("hello world", 5)
	want := "hello\nworld"
	if got != want {
		t.Errorf("wrap = %q, want %q", got, want)
	}
}

func TestWrap_LongWord(t *testing.T) {
	got := wrap("antidisestablishmentarianism", 5)
	if got == "antidisestablishmentarianism" {
		t.Error("long word was not broken")
	}
}
