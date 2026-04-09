// Package stain is a high-performance terminal styling library that
// consumes lipgloss.Style configurations and renders them to bytes.
//
// # Overview
//
// Stain compiles a lipgloss.Style into a *stain.Style for a given color
// profile, precomputing every ANSI sequence and static layout string.
// Subsequent calls to Render write the precomputed pieces into a Block,
// the measured-content type that carries width, height, and line offsets
// alongside the rendered bytes. Layout primitives (JoinHorizontal,
// JoinVertical, Place) operate on Blocks without re-measuring.
//
// The hot path of stain.Style.Render makes no color decisions, builds no
// SGR sequences at runtime, and emits all bytes via direct []byte append.
// In steady-state hot loops with reused Blocks, Render is allocation-free.
//
// # Lifecycle
//
//	lipgloss.Style ── Compile(profile) ──> *stain.Style ── Render ──> Block
//
// Configuration, inheritance, and the fluent builder all live in lipgloss.
// Stain is purely the rendering layer.
//
// # Gaps from lipgloss
//
// The following lipgloss features are intentionally NOT supported:
//
//   - lipgloss.Style.Transform — call your transform on the input string
//     before passing it to Render.
//   - lipgloss.Style.SetString — Render always takes content as an
//     argument; there's no default content carried on the Style.
//   - StyleRanges — out of scope for v1.
//
// # Profile pinning
//
// A *stain.Style is pinned to the Profile passed to Compile. To target
// multiple profiles (e.g., user toggles a setting), Compile each style
// once per profile and look up the right one at render time. A built-in
// cache is deferred to a future version; callers manage their own
// map[string]*stain.Style for now.
package stain
