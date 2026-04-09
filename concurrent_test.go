package stain

import (
	"image/color"
	"sync"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestCompile_BlendDefensiveCopy verifies that Compile copies the blend
// slice rather than aliasing lipgloss's internal storage.
func TestCompile_BlendDefensiveCopy(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}

	spec := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForegroundBlend(red, blue)

	compiled := Compile(spec, TrueColor)

	// Render once to capture baseline output.
	baseline := compiled.Render("hi").String()

	// Mutate lipgloss's internal blend slice via the aliased return value.
	if blend := spec.GetBorderForegroundBlend(); len(blend) > 0 {
		blend[0] = green
	}

	// Render again — should match baseline byte-for-byte.
	after := compiled.Render("hi").String()
	if baseline != after {
		t.Errorf("compiled style was affected by external mutation of lipgloss blend slice\nbaseline: %q\nafter:    %q",
			baseline, after)
	}
}

// TestConcurrentBlendRenders renders a blend-bordered Style from many
// goroutines at varying content sizes. Must pass under -race.
func TestConcurrentBlendRenders(t *testing.T) {
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}

	s := Compile(
		lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForegroundBlend(red, green, blue),
		TrueColor,
	)

	// Vary the content height so totalW + innerHeight differ across goroutines.
	contents := []string{
		"a",
		"a\nb",
		"a\nb\nc",
		"a\nb\nc\nd",
		"hello\nworld",
		"one\ntwo\nthree\nfour\nfive",
	}

	const goroutines = 32
	const iters = 200

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()
			var b Block
			for i := 0; i < iters; i++ {
				s.RenderTo(&b, contents[(g+i)%len(contents)])
				// Touch the result so the compiler can't elide the call.
				if b.Width() == 0 {
					t.Errorf("unexpected zero width")
					return
				}
			}
		}(g)
	}
	wg.Wait()
}
