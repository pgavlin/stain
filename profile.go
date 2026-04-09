package stain

// Profile selects the color encoding used when compiling a Style.
// The zero value is NoColor.
type Profile int

const (
	// NoColor strips all SGR sequences. Compiled styles produce
	// unstyled output.
	NoColor Profile = iota

	// ANSI16 uses 4-bit color codes (8 base + 8 bright).
	ANSI16

	// ANSI256 uses 8-bit color codes (256 indexed colors).
	ANSI256

	// TrueColor uses 24-bit RGB color codes.
	TrueColor
)
