package stain

import "testing"

func TestProfile_ZeroValue(t *testing.T) {
	var p Profile
	if p != NoColor {
		t.Errorf("zero value of Profile should be NoColor, got %v", p)
	}
}

func TestProfile_Constants(t *testing.T) {
	if NoColor != 0 {
		t.Errorf("NoColor should be 0, got %d", NoColor)
	}
	if ANSI16 != 1 {
		t.Errorf("ANSI16 should be 1, got %d", ANSI16)
	}
	if ANSI256 != 2 {
		t.Errorf("ANSI256 should be 2, got %d", ANSI256)
	}
	if TrueColor != 3 {
		t.Errorf("TrueColor should be 3, got %d", TrueColor)
	}
}
