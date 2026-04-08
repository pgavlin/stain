// Package stain is a high-performance terminal styling library that
// consumes lipgloss.Style configurations and renders them to bytes.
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
package stain
