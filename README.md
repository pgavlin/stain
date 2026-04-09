# stain

[![CI](https://github.com/pgavlin/stain/actions/workflows/ci.yml/badge.svg)](https://github.com/pgavlin/stain/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/pgavlin/stain.svg)](https://pkg.go.dev/github.com/pgavlin/stain)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A high-performance terminal styling library that renders
[`lipgloss`](https://charm.land/lipgloss) styles **13–51× faster** with
**zero allocations** in steady state.

Stain is a drop-in rendering layer for `charm.land/lipgloss/v2`. Build your
styles with lipgloss as you always have. Compile each style once. Render
thousands of times per frame with no garbage collector pressure.

```go
import (
    "fmt"

    "charm.land/lipgloss/v2"
    "github.com/pgavlin/stain"
)

// Build with lipgloss.
spec := lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("#F25D94")).
    Padding(1, 2).
    Border(lipgloss.NormalBorder())

// Compile once at startup.
style := stain.Compile(spec, stain.TrueColor)

// Render thousands of times — zero allocations after warmup.
var b stain.Block
for _, msg := range messages {
    style.RenderTo(&b, msg)
    fmt.Println(b.String())
}
```

## Why stain?

Lipgloss is great for getting started, but its rendering pipeline allocates
heavily and re-derives layout decisions on every call. For TUIs that render
hundreds or thousands of styled cells per frame (grids, lists, dashboards),
that overhead becomes the bottleneck.

Stain takes a different approach:

- **Compile once** -- all ANSI sequences, padding strings, and border
  edges are pre-computed. The hot path makes no color decisions and builds
  no escape sequences at runtime.
- **Measured-content `Block`s** -- renders return a `Block` carrying width,
  height, and per-line offsets alongside the bytes. Layout primitives
  compose `Block`s without re-measuring.
- **Caller-owned buffers** -- `RenderTo(&block, content)` writes into a
  Block you supply. Reuse it across renders to amortize allocation to zero.

## Performance

Side-by-side benchmarks against stock `lipgloss` v2.0.2 on an Apple M4 Max
(Go 1.25.1):

| Benchmark    | lipgloss            | stain                | Speedup |
|--------------|---------------------|----------------------|---------|
| Noop         | 785 ns / 0 alloc    | **35 ns / 0 alloc**  | **23×** |
| Bold         | 1.22 µs / 3 alloc   | **39 ns / 0 alloc**  | **31×** |
| FgBg         | 1.71 µs / 13 alloc  | **39 ns / 0 alloc**  | **45×** |
| Padding      | 1.50 µs / 12 alloc  | **70 ns / 0 alloc**  | **21×** |
| Border       | 3.81 µs / 44 alloc  | **94 ns / 0 alloc**  | **40×** |
| BorderColor  | 4.58 µs / 60 alloc  | **93 ns / 0 alloc**  | **49×** |
| FullBox      | 7.46 µs / 123 alloc | **155 ns / 0 alloc** | **48×** |
| WidthAlign   | 1.72 µs / 29 alloc  | **65 ns / 0 alloc**  | **26×** |
| Multiline    | 1.89 µs / 18 alloc  | **141 ns / 0 alloc** | **13×** |
| FullFrame    | 9.92 µs / 178 alloc | **195 ns / 0 alloc** | **51×** |

Reproduce with:

```bash
go test -run='^$' -bench=BenchmarkCompare -benchmem -count=6 .
benchstat -col /impl compare.txt
```

The expanded benchmark suite (`bench_*_test.go`) covers content shapes,
layout primitives, full grid frames, and API overhead.

## Lifecycle

```
lipgloss.Style ── stain.Compile(profile) ──> *stain.Style ── Render ──> Block
   (config)                                    (frozen)              (measured)
```

- **Configuration / inheritance / fluent builder:** lipgloss owns it. Use
  any lipgloss feature stain supports (see gaps below).
- **Compile:** one-time per `(style, profile)` pair. Reads via lipgloss
  getters and pre-computes the full ANSI cache.
- **Render:** stitches precomputed pieces into a `Block`. No color
  decisions, no SGR construction, no per-line measurement.
- **Compose:** layout primitives operate on `Block`s. Dimensions are
  known, so no re-measurement.
- **Output:** `Block.WriteTo(io.Writer)` for streaming, `Block.String()`
  for log/print, or feed it to another `Style.RenderBlock` for nesting.

## Installation

```bash
go get github.com/pgavlin/stain
```

Requires Go 1.25+. Depends on `charm.land/lipgloss/v2` and
`github.com/charmbracelet/x/ansi`.

## Quick start

### Basic render

```go
package main

import (
    "fmt"
    "image/color"

    "charm.land/lipgloss/v2"
    "github.com/pgavlin/stain"
)

func main() {
    spec := lipgloss.NewStyle().
        Bold(true).
        Foreground(color.RGBA{R: 255, A: 255}).
        Border(lipgloss.RoundedBorder()).
        Padding(1, 2)

    style := stain.Compile(spec, stain.TrueColor)
    fmt.Println(style.Render("Hello, stain!").String())
}
```

### Hot loop (zero allocation)

```go
style := stain.Compile(spec, stain.TrueColor)
var b stain.Block

for i := 0; i < 1000; i++ {
    style.RenderTo(&b, fmt.Sprintf("row %d", i))
    // b.String() / b.Bytes() / b.WriteTo(w)
}
```

### Layout

```go
left := leftStyle.Render("sidebar")
right := rightStyle.Render("main panel\ncontent\nhere")

// Side-by-side layout.
both := stain.JoinHorizontal(lipgloss.Top, left, right)

// Stack vertically.
page := stain.JoinVertical(lipgloss.Left, headerBlock, both, footerBlock)

// Center inside a fixed region.
centered := stain.Place(80, 24, lipgloss.Center, lipgloss.Center, page)
```

### Nested rendering

`RenderBlock` wraps a pre-measured `Block` in another style's frame:

```go
inner := innerStyle.Render("important message")
outer := outerStyle.RenderBlock(inner) // outer frame around inner block
```

## API

```go
// Profile selects color encoding.
type Profile int
const (
    NoColor Profile = iota
    ANSI16
    ANSI256
    TrueColor
)

// Compile reads a lipgloss.Style and produces a frozen, profile-pinned Style.
func Compile(s lipgloss.Style, profile Profile) *Style

// Render returns a new Block. RenderTo writes into a caller-owned Block.
func (s *Style) Render(content string) Block
func (s *Style) RenderTo(out *Block, content string)
func (s *Style) String(content string) string

// RenderBlock wraps a pre-measured Block in s's frame.
func (s *Style) RenderBlock(b Block) Block
func (s *Style) RenderBlockTo(out *Block, b Block)

// Block carries rendered bytes plus dimensions and line offsets.
type Block struct { /* ... */ }
func (b Block) Width() int
func (b Block) Height() int
func (b Block) Bytes() []byte
func (b Block) String() string
func (b Block) WriteTo(w io.Writer) (int64, error)
func (b *Block) Reset()

// Layout primitives.
func JoinHorizontal(pos lipgloss.Position, blocks ...Block) Block
func JoinVertical(pos lipgloss.Position, blocks ...Block) Block
func Place(w, h int, hPos, vPos lipgloss.Position, b Block) Block
// ... plus *To variants and JoinString* string overloads.
```

## Examples

The [`examples/`](examples) directory contains runnable programs:

- [`basic`](examples/basic) — minimal Compile + Render
- [`grid`](examples/grid) — table rendering with `JoinHorizontal` /
  `JoinVertical`
- [`dashboard`](examples/dashboard) — multi-component TUI layout
- [`layout`](examples/layout) — port of the lipgloss "kitchen sink" layout
  demo (tabs, dialogs, lists, color grids, status bar, compositing)
- [`color`](examples/color) — colored frame with bordered dialog
- [`brightness`](examples/brightness) — `Lighten`/`Darken` color variations
- [`blending/linear-1d`](examples/blending/linear-1d) — 1D color gradients
- [`blending/linear-2d`](examples/blending/linear-2d) — 2D color gradients

Run with:

```bash
go run ./examples/basic
go run ./examples/grid
go run ./examples/layout
```

## Gaps from lipgloss

Stain intentionally does not support a few lipgloss features:

- **`Style.Transform`** — call your transform on the input string yourself
  before passing it to `Render`.
- **`Style.SetString`** — `Render` always takes content as an argument;
  there's no default content carried on the Style.
- **`StyleRanges`** — substring styling is out of scope for v1.
- **Tables, lists, trees** — those live in lipgloss subpackages and
  continue to consume `lipgloss.Style` directly. They're not rendered
  through stain (yet).

## Profile pinning

A `*stain.Style` is pinned to the `Profile` you pass to `Compile`. To
target multiple profiles (e.g., the user toggles a setting), compile
each style once per profile and look up the right one at render time.
There's no built-in cache yet; callers manage their own
`map[string]*stain.Style` for now.

For most apps: detect the terminal profile once at startup, compile every
style with that profile, and you're done.

## Equivalence with lipgloss

Stain's output is **visually equivalent** to lipgloss's. The equivalence
test suite (`equivalence_test.go`) cross-validates 60+ style configurations
against lipgloss by parsing both outputs into `(rune, fg, bg, attrs,
hyperlink)` cell grids and comparing cell-by-cell. Byte sequences may
differ in SGR segmentation, but every cell gets the same attributes.

## Acknowledgements

Stain builds on [Charmbracelet](https://charm.sh)'s lipgloss for
the configuration API, color types, and underlying ANSI utilities
(via `github.com/charmbracelet/x/ansi`).

## License

[MIT](LICENSE) — see the LICENSE file.
