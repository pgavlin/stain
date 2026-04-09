package stain

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestZeroAllocAfterWarmup(t *testing.T) {
	s := Compile(
		lipgloss.NewStyle().Bold(true).Padding(1).Border(lipgloss.NormalBorder()),
		TrueColor,
	)
	var b Block

	// Warm up Block buffer + lineOffsets capacity.
	for i := 0; i < 5; i++ {
		s.RenderTo(&b, "hello world")
	}

	allocs := testing.AllocsPerRun(100, func() {
		s.RenderTo(&b, "hello world")
	})

	if allocs > 0 {
		t.Errorf("RenderTo allocates %.1f per call after warmup, want 0", allocs)
	}
}
